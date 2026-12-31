import type { ManagedAgent } from '../agents/api/agentsApi'

export interface NetworkInterfaceCounters {
  name: string
  receivedBytes: number
  sentBytes: number
}

export interface HostNetworkSnapshot {
  sampledAt: number
  interfaces: NetworkInterfaceCounters[]
}

export interface NetworkRatePoint {
  sampledAt: number
  receivedBytesPerSecond: number
  sentBytesPerSecond: number
}

export interface HostNetworkHistory {
  sampledAt: number
  interfaces: NetworkInterfaceCounters[]
  rates: Record<string, NetworkRatePoint[]>
}

export type NetworkHistoryByAgent = Record<string, HostNetworkHistory>

const maxNetworkRatePoints = 120

export function getHostNetworkSnapshot(agent: ManagedAgent): HostNetworkSnapshot | null {
  const interfaces = new Map<string, NetworkInterfaceCounters>()
  let sampledAt = 0

  for (const container of agent.containers ?? []) {
    if (container.state !== 'running') {
      continue
    }
    const network = container.metrics?.network
    if (!network || network.available === false) {
      continue
    }
    const containerSampledAt = container.metrics?.sampled_at
      ? Date.parse(container.metrics.sampled_at)
      : Number.NaN
    if (Number.isFinite(containerSampledAt)) {
      sampledAt = Math.max(sampledAt, containerSampledAt)
    }
    for (const item of network.interfaces ?? []) {
      const current = interfaces.get(item.name) ?? {
        name: item.name,
        receivedBytes: 0,
        sentBytes: 0,
      }
      current.receivedBytes += item.received_bytes
      current.sentBytes += item.sent_bytes
      interfaces.set(item.name, current)
    }
  }

  if (sampledAt === 0 && agent.container_inventory_at) {
    const inventoryAt = Date.parse(agent.container_inventory_at)
    if (Number.isFinite(inventoryAt)) {
      sampledAt = inventoryAt
    }
  }
  if (sampledAt === 0 || interfaces.size === 0) {
    return null
  }

  return {
    sampledAt,
    interfaces: [...interfaces.values()].sort((left, right) => left.name.localeCompare(right.name)),
  }
}

export function recordHostNetworkSnapshot(
  history: NetworkHistoryByAgent,
  agentId: string,
  snapshot: HostNetworkSnapshot,
): NetworkHistoryByAgent {
  const previous = history[agentId]
  if (!previous) {
    return {
      ...history,
      [agentId]: {
        sampledAt: snapshot.sampledAt,
        interfaces: snapshot.interfaces,
        rates: Object.fromEntries(snapshot.interfaces.map((item) => [item.name, []])),
      },
    }
  }
  if (snapshot.sampledAt < previous.sampledAt) {
    return history
  }
  if (snapshot.sampledAt === previous.sampledAt) {
    return {
      ...history,
      [agentId]: { ...previous, interfaces: snapshot.interfaces },
    }
  }

  const elapsedSeconds = (snapshot.sampledAt - previous.sampledAt) / 1000
  if (elapsedSeconds <= 0) {
    return history
  }
  const previousInterfaces = new Map(previous.interfaces.map((item) => [item.name, item]))
  const nextRates = { ...previous.rates }
  for (const item of snapshot.interfaces) {
    const before = previousInterfaces.get(item.name)
    const point: NetworkRatePoint = {
      sampledAt: snapshot.sampledAt,
      receivedBytesPerSecond: before && item.receivedBytes >= before.receivedBytes
        ? (item.receivedBytes - before.receivedBytes) / elapsedSeconds
        : 0,
      sentBytesPerSecond: before && item.sentBytes >= before.sentBytes
        ? (item.sentBytes - before.sentBytes) / elapsedSeconds
        : 0,
    }
    nextRates[item.name] = [...(nextRates[item.name] ?? []), point].slice(-maxNetworkRatePoints)
  }

  return {
    ...history,
    [agentId]: {
      sampledAt: snapshot.sampledAt,
      interfaces: snapshot.interfaces,
      rates: nextRates,
    },
  }
}

export function formatNetworkRate(bytesPerSecond: number): string {
  const bitsPerSecond = Math.max(0, bytesPerSecond) * 8
  if (bitsPerSecond < 1000) {
    return `${bitsPerSecond.toFixed(0)} bps`
  }
  if (bitsPerSecond < 1_000_000) {
    return `${(bitsPerSecond / 1000).toFixed(1)} Kbps`
  }
  if (bitsPerSecond < 1_000_000_000) {
    return `${(bitsPerSecond / 1_000_000).toFixed(2)} Mbps`
  }
  return `${(bitsPerSecond / 1_000_000_000).toFixed(2)} Gbps`
}
