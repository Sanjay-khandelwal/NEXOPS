import type { ManagedAgent } from '../agents/api/agentsApi'

export function getContainerEntries(agents: ManagedAgent[]) {
  return agents.flatMap((agent) =>
    (agent.containers ?? []).map((container) => ({ agent, container })),
  )
}

export function getInfrastructureMetrics(agents: ManagedAgent[]) {
  const entries = getContainerEntries(agents)
  const running = entries.filter(({ container }) => container.state === 'running')
  const sampled = running.filter(({ container }) => container.metrics?.cpu?.sampled === true)
  const cpuPercent = sampled.reduce(
    (total, { container }) => total + (container.metrics?.cpu?.utilization_percent ?? 0),
    0,
  )
  const memoryUsage = sampled.reduce(
    (total, { container }) => total + (container.metrics?.memory?.usage_bytes ?? 0),
    0,
  )
  const cpuCapacity = agents.reduce((total, agent) => {
    const hostCpuCount = sampled.reduce(
      (count, entry) =>
        entry.agent.id === agent.id
          ? Math.max(count, entry.container.metrics?.cpu?.online_cores ?? 0)
          : count,
      0,
    )
    return total + hostCpuCount * 100
  }, 0)
  const connectedHosts = agents.filter(
    (agent) => agent.status === 'online' && agent.runtime_status === 'connected',
  ).length

  return {
    totalHosts: agents.length,
    connectedHosts,
    totalContainers: entries.length,
    runningContainers: running.length,
    sampledContainers: sampled.length,
    cpuPercent,
    cpuCapacity,
    memoryUsage,
  }
}

export function getAgentMetrics(agent: ManagedAgent) {
  return getInfrastructureMetrics([agent])
}

export function formatBytes(bytes: number): string {
  if (bytes < 1024) {
    return `${bytes} B`
  }
  const units = ['KB', 'MB', 'GB', 'TB']
  let value = bytes / 1024
  let index = 0
  while (value >= 1024 && index < units.length - 1) {
    value /= 1024
    index += 1
  }
  return `${value.toFixed(1)} ${units[index]}`
}
