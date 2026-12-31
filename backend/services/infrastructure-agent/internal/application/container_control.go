package application

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/Sanjay-khandelwal/NEXOPS/backend/services/infrastructure-agent/internal/domain"
)

var (
	ErrInvalidContainerAction        = errors.New("container action is unsupported")
	ErrInvalidContainerCommandResult = errors.New("container command result is invalid")
	ErrContainerControlDisabled      = errors.New("container lifecycle control is disabled for this agent")
	ErrContainerAgentOffline         = errors.New("container agent is offline")
	ErrContainerNotFound             = errors.New("container is not present in the latest agent inventory")
	ErrContainerAgentNotFound        = errors.New("container agent was not found")
	ErrContainerCommandQueueFull     = errors.New("container agent command queue is full")
	ErrContainerCommandNotFound      = errors.New("container command is no longer pending")
)

const maxQueuedContainerCommands = 64
const maxContainerCommandOutputBytes = 64 * 1024

type pendingContainerCommand struct {
	agentID string
	result  chan domain.ContainerCommandResult
}

func (s *AgentService) SetContainerControlEnabled(
	ctx context.Context,
	organizationID, agentID string,
	enabled bool,
) (bool, error) {
	updated, err := s.repository.SetContainerControlEnabled(ctx, organizationID, agentID, enabled)
	if err != nil || !updated {
		return updated, err
	}
	if !enabled {
		s.cancelContainerCommands(agentID)
	}
	return true, nil
}

func (s *AgentService) ExecuteContainerAction(
	ctx context.Context,
	organizationID, agentID, containerID, action string,
) error {
	if !validContainerAction(action) {
		return ErrInvalidContainerAction
	}
	if err := s.validateContainerTarget(ctx, organizationID, agentID, containerID, true); err != nil {
		return err
	}
	result, err := s.queueContainerCommand(ctx, agentID, domain.ContainerCommand{
		ContainerID: containerID,
		Action:      action,
	})
	if err != nil {
		return err
	}
	if !result.Success {
		return containerCommandError(result.Message)
	}
	return nil
}

func (s *AgentService) FetchContainerLogs(
	ctx context.Context,
	organizationID, agentID, containerID string,
) (string, error) {
	if err := s.validateContainerTarget(ctx, organizationID, agentID, containerID, false); err != nil {
		return "", err
	}
	result, err := s.queueContainerCommand(ctx, agentID, domain.ContainerCommand{
		ContainerID: containerID,
		Action:      "logs",
		Tail:        100,
	})
	if err != nil {
		return "", err
	}
	if !result.Success {
		return "", containerCommandError(result.Message)
	}
	return result.Output, nil
}

func (s *AgentService) validateContainerTarget(
	ctx context.Context,
	organizationID, agentID, containerID string,
	requireControl bool,
) error {
	agents, err := s.List(ctx, organizationID)
	if err != nil {
		return fmt.Errorf("list agents before container command: %w", err)
	}
	var selected *domain.Agent
	for index := range agents {
		if agents[index].ID == agentID {
			selected = &agents[index]
			break
		}
	}
	if selected == nil || selected.Status == "revoked" {
		return ErrContainerAgentNotFound
	}
	if requireControl && !selected.ContainerControlEnabled {
		return ErrContainerControlDisabled
	}
	if selected.Status != "online" || selected.RuntimeStatus != "connected" {
		return ErrContainerAgentOffline
	}
	containerFound := false
	for _, container := range selected.Containers {
		if container.ID == containerID {
			containerFound = true
			break
		}
	}
	if !containerFound {
		return ErrContainerNotFound
	}
	return nil
}

func (s *AgentService) queueContainerCommand(
	ctx context.Context,
	agentID string,
	command domain.ContainerCommand,
) (domain.ContainerCommandResult, error) {
	commandID, err := randomToken()
	if err != nil {
		return domain.ContainerCommandResult{}, fmt.Errorf("generate container command ID: %w", err)
	}
	command.ID = commandID
	result := make(chan domain.ContainerCommandResult, 1)

	s.commandMu.Lock()
	if len(s.commandQueues[agentID]) >= maxQueuedContainerCommands {
		s.commandMu.Unlock()
		return domain.ContainerCommandResult{}, ErrContainerCommandQueueFull
	}
	s.pendingCommands[commandID] = pendingContainerCommand{agentID: agentID, result: result}
	s.commandQueues[agentID] = append(s.commandQueues[agentID], command)
	wakeup := s.commandWakeupLocked(agentID)
	select {
	case wakeup <- struct{}{}:
	default:
	}
	s.commandMu.Unlock()

	select {
	case response := <-result:
		return response, nil
	case <-ctx.Done():
		s.cancelContainerCommand(agentID, commandID)
		return domain.ContainerCommandResult{}, ctx.Err()
	}
}

func (s *AgentService) NextContainerCommand(
	ctx context.Context,
	credential string,
) (*domain.ContainerCommand, error) {
	credential = strings.TrimSpace(credential)
	if credential == "" {
		return nil, domain.ErrAgentCredentialRejected
	}

	for {
		agent, err := s.repository.ResolveAgentCredential(ctx, tokenHash(credential))
		if err != nil {
			return nil, err
		}
		s.commandMu.Lock()
		queue := s.commandQueues[agent.AgentID]
		commandIndex := -1
		for index, command := range queue {
			if agent.ContainerControlEnabled || command.Action == "logs" {
				commandIndex = index
				break
			}
		}
		if commandIndex >= 0 {
			command := queue[commandIndex]
			queue = append(queue[:commandIndex], queue[commandIndex+1:]...)
			if len(queue) == 0 {
				delete(s.commandQueues, agent.AgentID)
			} else {
				s.commandQueues[agent.AgentID] = queue
			}
			s.commandMu.Unlock()
			return &command, nil
		}
		wakeup := s.commandWakeupLocked(agent.AgentID)
		s.commandMu.Unlock()

		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-wakeup:
		}
	}
}

func (s *AgentService) CompleteContainerCommand(
	ctx context.Context,
	credential, commandID string,
	result domain.ContainerCommandResult,
) error {
	credential = strings.TrimSpace(credential)
	if credential == "" {
		return domain.ErrAgentCredentialRejected
	}
	if len(result.Message) > 512 || len(result.Output) > maxContainerCommandOutputBytes {
		return ErrInvalidContainerCommandResult
	}
	agent, err := s.repository.ResolveAgentCredential(ctx, tokenHash(credential))
	if err != nil {
		return err
	}

	s.commandMu.Lock()
	defer s.commandMu.Unlock()
	pending, ok := s.pendingCommands[commandID]
	if !ok {
		return ErrContainerCommandNotFound
	}
	if pending.agentID != agent.AgentID {
		return domain.ErrAgentCredentialRejected
	}
	delete(s.pendingCommands, commandID)
	pending.result <- result
	return nil
}

func (s *AgentService) cancelContainerCommands(agentID string) {
	s.commandMu.Lock()
	defer s.commandMu.Unlock()
	delete(s.commandQueues, agentID)
	for commandID, pending := range s.pendingCommands {
		if pending.agentID == agentID {
			delete(s.pendingCommands, commandID)
			pending.result <- domain.ContainerCommandResult{
				Success: false,
				Message: "Container lifecycle control was disabled for this agent.",
			}
		}
	}
	if wakeup := s.commandWakeups[agentID]; wakeup != nil {
		select {
		case wakeup <- struct{}{}:
		default:
		}
	}
}

func (s *AgentService) cancelContainerCommand(agentID, commandID string) {
	s.commandMu.Lock()
	defer s.commandMu.Unlock()
	delete(s.pendingCommands, commandID)
	queue := s.commandQueues[agentID]
	remaining := queue[:0]
	for _, command := range queue {
		if command.ID != commandID {
			remaining = append(remaining, command)
		}
	}
	if len(remaining) == 0 {
		delete(s.commandQueues, agentID)
	} else {
		s.commandQueues[agentID] = remaining
	}
}

func (s *AgentService) commandWakeupLocked(agentID string) chan struct{} {
	wakeup := s.commandWakeups[agentID]
	if wakeup == nil {
		wakeup = make(chan struct{}, 1)
		s.commandWakeups[agentID] = wakeup
	}
	return wakeup
}

func validContainerAction(action string) bool {
	switch action {
	case "start", "stop", "restart", "pause", "unpause", "kill", "remove":
		return true
	default:
		return false
	}
}

func containerCommandError(message string) error {
	if message == "" {
		return errors.New("the agent could not complete the container request")
	}
	return errors.New(message)
}
