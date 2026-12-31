import type { ManagedAgent, ManagedContainerEvent } from '../agents/api/agentsApi'

export interface InfrastructureActivity {
  id: string
  observedAt: string
  agentId: string
  agentName: string
  containerId?: string
  containerName?: string
  category: 'host' | 'container'
  title: string
  description: string
}

let activitySequence = 0

export function detectInfrastructureActivity(
  previousAgents: ManagedAgent[],
  currentAgents: ManagedAgent[],
  includeContainerChanges = true,
): InfrastructureActivity[] {
  const observedAt = new Date().toISOString()
  const previousById = new Map(previousAgents.map((agent) => [agent.id, agent]))
  const currentById = new Map(currentAgents.map((agent) => [agent.id, agent]))
  const events: InfrastructureActivity[] = []
  const addEvent = (
    agent: ManagedAgent,
    category: InfrastructureActivity['category'],
    title: string,
    description: string,
    container?: { id: string; name: string },
  ) => {
    activitySequence += 1
    events.push({
      id: `${Date.now()}-${activitySequence}`,
      observedAt,
      agentId: agent.id,
      agentName: agent.name,
      containerId: container?.id,
      containerName: container?.name,
      category,
      title,
      description,
    })
  }

  for (const agent of currentAgents) {
    const previousAgent = previousById.get(agent.id)
    if (!previousAgent) {
      addEvent(agent, 'host', 'Host appeared', 'This Docker host became visible to the workspace.')
      continue
    }

    if (previousAgent.status !== agent.status) {
      addEvent(agent, 'host', `Agent ${agent.status}`, `Agent status changed from ${previousAgent.status} to ${agent.status}.`)
    }
    if (previousAgent.runtime_status !== agent.runtime_status) {
      addEvent(
        agent,
        'host',
        agent.runtime_status === 'connected' ? 'Docker connected' : 'Docker unreachable',
        `Docker runtime status changed from ${previousAgent.runtime_status} to ${agent.runtime_status}.`,
      )
    }

    if (!includeContainerChanges) {
      continue
    }

    if (!previousAgent.container_inventory_at || !agent.container_inventory_at) {
      continue
    }

    const previousContainers = new Map(
      (previousAgent.containers ?? []).map((container) => [container.id, container]),
    )
    const currentContainers = new Map(
      (agent.containers ?? []).map((container) => [container.id, container]),
    )

    for (const container of currentContainers.values()) {
      const previousContainer = previousContainers.get(container.id)
      if (!previousContainer) {
        addEvent(
          agent,
          'container',
          'Container discovered',
          'The container appeared in the latest Docker inventory.',
          container,
        )
        continue
      }

      if (
        previousContainer.restart_count !== undefined &&
        container.restart_count !== undefined &&
        container.restart_count > previousContainer.restart_count
      ) {
        addEvent(
          agent,
          'container',
          'Container restarted',
          `Restart count increased to ${container.restart_count}.`,
          container,
        )
      } else if (previousContainer.state !== container.state) {
        const title =
          container.state === 'running'
            ? 'Container started'
            : previousContainer.state === 'running'
              ? 'Container stopped'
              : 'Container state changed'
        addEvent(
          agent,
          'container',
          title,
          `State changed from ${previousContainer.state} to ${container.state}.`,
          container,
        )
      }

      if (previousContainer.name !== container.name) {
        addEvent(
          agent,
          'container',
          'Container renamed',
          `Name changed from ${previousContainer.name} to ${container.name}.`,
          container,
        )
      }
      if (previousContainer.image !== container.image) {
        addEvent(
          agent,
          'container',
          'Container image changed',
          `Image changed from ${previousContainer.image} to ${container.image}.`,
          container,
        )
      }
    }

    for (const container of previousContainers.values()) {
      if (!currentContainers.has(container.id)) {
        addEvent(
          agent,
          'container',
          'Container no longer listed',
          'The container is no longer present in the latest Docker inventory.',
          container,
        )
      }
    }
  }

  for (const previousAgent of previousAgents) {
    if (!currentById.has(previousAgent.id)) {
      addEvent(
        previousAgent,
        'host',
        'Host no longer listed',
        'The host is no longer present in the organization inventory.',
      )
    }
  }

  return events.reverse()
}

export function createContainerEventActivity(
  event: ManagedContainerEvent,
  agentName: string,
): InfrastructureActivity {
  activitySequence += 1
  const actionTitle: Record<string, string> = {
    create: 'Container created',
    start: 'Container started',
    stop: 'Container stopped',
    die: 'Container exited',
    destroy: 'Container removed',
    rename: 'Container renamed',
    restart: 'Container restarted',
    pause: 'Container paused',
    unpause: 'Container resumed',
    update: 'Container updated',
    kill: 'Container killed',
    oom: 'Container ran out of memory',
  }
  const title = event.action.startsWith('health_status:')
    ? 'Container health changed'
    : (actionTitle[event.action] ?? 'Container event')

  return {
    id: `${event.agent_id}-${event.container_id}-${event.occurred_at}-${activitySequence}`,
    observedAt: event.occurred_at,
    agentId: event.agent_id,
    agentName,
    containerId: event.container_id,
    containerName: event.container_name,
    category: 'container',
    title,
    description: `Docker reported the "${event.action}" action.`,
  }
}
