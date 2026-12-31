package bootstrap

import (
	"context"
	"log/slog"
	"strings"
	"time"

	"github.com/Sanjay-khandelwal/NEXOPS/backend/services/docker-agent/internal/domain"
	dockerclient "github.com/Sanjay-khandelwal/NEXOPS/backend/services/docker-agent/internal/infrastructure/docker"
	"github.com/Sanjay-khandelwal/NEXOPS/backend/services/docker-agent/internal/registration"
)

func reportContainerCommands(
	ctx context.Context,
	docker *dockerclient.Client,
	manager *registration.Client,
	credentials registration.Credentials,
) {
	for {
		pollCtx, cancelPoll := context.WithTimeout(ctx, 12*time.Second)
		command, err := manager.PollContainerCommand(pollCtx, credentials)
		cancelPoll()
		if err != nil {
			if ctx.Err() != nil {
				return
			}
			slog.Warn("poll container lifecycle commands", "error", err)
			if !waitForContainerCommand(ctx) {
				return
			}
			continue
		}
		if command == nil {
			if !waitForContainerCommand(ctx) {
				return
			}
			continue
		}

		actionCtx, cancelAction := context.WithTimeout(ctx, 20*time.Second)
		result := domain.ContainerCommandResult{}
		var actionErr error
		if command.Action == "logs" {
			result.Output, actionErr = docker.ContainerLogs(actionCtx, command.ContainerID, command.Tail)
		} else {
			actionErr = docker.ExecuteContainerAction(actionCtx, command.ContainerID, command.Action)
		}
		cancelAction()
		result.Success = actionErr == nil
		if actionErr != nil {
			result.Message = strings.ToValidUTF8(actionErr.Error(), "?")
			if len(result.Message) > 512 {
				result.Message = result.Message[:512]
			}
		}

		resultCtx, cancelResult := context.WithTimeout(ctx, 10*time.Second)
		err = manager.CompleteContainerCommand(resultCtx, credentials, command.ID, result)
		cancelResult()
		if err != nil {
			slog.Warn(
				"report container lifecycle command result",
				"command_id", command.ID,
				"action", command.Action,
				"container_id", command.ContainerID,
				"error", err,
			)
		}
	}
}

func waitForContainerCommand(ctx context.Context) bool {
	timer := time.NewTimer(5 * time.Second)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return false
	case <-timer.C:
		return true
	}
}
