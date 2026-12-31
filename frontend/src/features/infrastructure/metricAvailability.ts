import type { ManagedAgent, ManagedContainer } from '../agents/api/agentsApi'

export type MetricAvailabilityState = 'available' | 'waiting' | 'unavailable'

export interface MetricAvailability {
  state: MetricAvailabilityState
  reason: string
  setup: string
  action?: {
    label: string
    href: string
  }
}

export type ContainerMetricKind =
  | 'cpu'
  | 'memory'
  | 'network'
  | 'networkRates'
  | 'networkInterfaces'
  | 'networkErrors'
  | 'disk'
  | 'diskOperations'
  | 'applicationRequests'
  | 'distributedTraces'
  | 'rootCauseAnalysis'

type ApplicationMetricKind = Extract<
  ContainerMetricKind,
  'applicationRequests' | 'distributedTraces' | 'rootCauseAnalysis'
>
type AgentMetricKind = Exclude<ContainerMetricKind, ApplicationMetricKind>

export function getContainerMetricAvailability(
  kind: ContainerMetricKind,
  agent: ManagedAgent,
  container: ManagedContainer,
): MetricAvailability {
  if (isApplicationMetricKind(kind)) {
    return unavailableApplicationMetric(kind)
  }

  const hostAvailability = getHostAvailability(agent)
  if (hostAvailability) {
    return hostAvailability
  }

  const metrics = container.metrics
  const running = container.state === 'running'
  const containerLink = `/workspace/hosts/${encodeURIComponent(agent.id)}/containers`
  const waitingForSample = (): MetricAvailability => ({
    state: running ? 'waiting' : 'unavailable',
    reason: running
      ? 'The agent has not reported a sample for this metric yet.'
      : 'The container is not running, so Docker cannot collect a live resource sample.',
    setup: running
      ? 'Wait for the next agent inventory update. If this persists, check the agent version and Docker connectivity.'
      : 'Start the container to collect new resource samples.',
    action: running ? undefined : { label: 'View host containers', href: containerLink },
  })

  if (!metrics) {
    return waitingForSample()
  }

  switch (kind) {
    case 'cpu':
      if (metrics.cpu?.sampled) {
        return available()
      }
      return waitingForSample()
    case 'memory':
      return metrics.memory ? available() : waitingForSample()
    case 'network':
      if (metrics.network && metrics.network.available !== false) {
        return available()
      }
      return {
        state: 'unavailable',
        reason: 'Docker did not return network counters for this container.',
        setup: 'Check that the container is attached to a Docker network and that the Docker Engine reports network statistics.',
        action: { label: 'View host containers', href: containerLink },
      }
    case 'networkRates':
      if (!running) {
        return {
          state: 'unavailable',
          reason: 'The container is stopped; displayed counters are from its last Docker sample.',
          setup: 'Start the container to collect new traffic samples and calculate live rates.',
          action: { label: 'View host containers', href: containerLink },
        }
      }
      if (!metrics.network || metrics.network.available === false) {
        return {
          state: 'unavailable',
          reason: 'Docker has not reported usable network counters for rate calculation.',
          setup: 'Check the container network attachment and wait for the next Docker stats update.',
          action: { label: 'View host containers', href: containerLink },
        }
      }
      if (!metrics.sampled_at || Number.isNaN(Date.parse(metrics.sampled_at))) {
        return {
          state: 'waiting',
          reason: 'The metric sample is missing its timestamp, so a safe traffic rate cannot be calculated.',
          setup: 'Update the Docker agent and wait for inventory containing a valid sample timestamp.',
          action: { label: 'View host status', href: hostPath(agent) },
        }
      }
      return available()
    case 'networkInterfaces':
      if (metrics.network?.available !== false && metrics.network?.interfaces?.length) {
        return available()
      }
      return {
        state: 'unavailable',
        reason: 'Aggregate network totals may exist, but Docker did not report per-interface counters.',
        setup: 'Per-interface visibility depends on the Docker network driver and Engine stats response; this cannot be enabled by a NEXOPS UI toggle.',
        action: { label: 'View host containers', href: containerLink },
      }
    case 'networkErrors':
      if (
        metrics.network &&
        metrics.network.available !== false &&
        [
          metrics.network.received_errors,
          metrics.network.sent_errors,
          metrics.network.received_dropped,
          metrics.network.sent_dropped,
        ].some((value) => value !== undefined)
      ) {
        return available()
      }
      return {
        state: 'unavailable',
        reason: 'The current Docker stats payload does not include packet error/drop counters.',
        setup: 'Check Docker Engine and network-driver support for Rx/Tx error and dropped-packet fields.',
        action: { label: 'View host containers', href: containerLink },
      }
    case 'disk':
      if (metrics.disk_io?.available) {
        return available()
      }
      return {
        state: 'unavailable',
        reason: 'The Docker Engine did not expose block I/O counters for this container.',
        setup: 'Check host cgroup and storage-driver support, then confirm block I/O is present in the Docker stats response.',
        action: { label: 'View host settings', href: `${hostPath(agent)}/settings` },
      }
    case 'diskOperations':
      if (metrics.disk_io?.available && metrics.disk_io.operations_available) {
        return available()
      }
      return {
        state: 'unavailable',
        reason: metrics.disk_io?.available
          ? 'Disk bytes are available, but the Engine did not report operation counts.'
          : 'Disk operation counts are unavailable because block I/O counters were not reported.',
        setup: 'Operation counts depend on the host cgroup version and storage driver; verify the Docker stats block-I/O operation fields.',
        action: { label: 'View host settings', href: `${hostPath(agent)}/settings` },
      }
  }
}

export function getHostNetworkAvailability(agent: ManagedAgent, hasRateHistory = false): MetricAvailability {
  const hostAvailability = getHostAvailability(agent)
  if (hostAvailability) {
    return hostAvailability
  }

  const containers = agent.containers ?? []
  if (!containers.some((container) => container.state === 'running')) {
    return {
      state: 'waiting',
      reason: 'This host has no running containers to sample.',
      setup: 'Start a container attached to a Docker network, then wait for the next agent inventory update.',
      action: { label: 'View host containers', href: `${hostPath(agent)}/containers` },
    }
  }

  if (!containers.some((container) =>
    container.metrics?.network?.available !== false && container.metrics?.network?.interfaces?.length,
  )) {
    return {
      state: 'unavailable',
      reason: 'No per-interface counters are present in the latest Docker inventory.',
      setup: 'Check that containers are attached to a Docker network and that the Engine/network driver exposes interface statistics.',
      action: { label: 'View host containers', href: `${hostPath(agent)}/containers` },
    }
  }

  if (!hasRateHistory) {
    return {
      state: 'waiting',
      reason: 'Docker counters are available, but a second sample is needed to calculate traffic rates.',
      setup: 'Keep this page open until the agent sends the next stats sample. Rate history is kept only for this browser session.',
    }
  }

  return available()
}

export function getAgentMetricAvailability(
  kind: AgentMetricKind,
  agent: ManagedAgent,
): MetricAvailability {
  const hostAvailability = getHostAvailability(agent)
  if (hostAvailability) {
    return hostAvailability
  }

  const runningContainers = (agent.containers ?? []).filter((container) => container.state === 'running')
  if (runningContainers.length === 0) {
    return {
      state: 'waiting',
      reason: 'This host has no running containers to sample.',
      setup: 'Start a container, then wait for the next agent inventory update.',
      action: { label: 'View host containers', href: `${hostPath(agent)}/containers` },
    }
  }

  const statuses = runningContainers.map((container) =>
    getContainerMetricAvailability(kind, agent, container),
  )
  if (statuses.some((status) => status.state === 'available')) {
    return available()
  }
  if (statuses.some((status) => status.state === 'waiting')) {
    return {
      state: 'waiting',
      reason: 'No running container has reported this metric yet.',
      setup: 'Wait for the next Docker stats update. If this persists, check agent version and Docker connectivity.',
      action: { label: 'View host containers', href: `${hostPath(agent)}/containers` },
    }
  }
  return statuses[0] ?? {
    state: 'unavailable',
    reason: 'No metric status could be determined for this host.',
    setup: 'Refresh the host inventory and inspect the agent connection state.',
    action: { label: 'View host status', href: hostPath(agent) },
  }
}

function isApplicationMetricKind(kind: ContainerMetricKind): kind is ApplicationMetricKind {
  return kind === 'applicationRequests' ||
    kind === 'distributedTraces' ||
    kind === 'rootCauseAnalysis'
}

function unavailableApplicationMetric(kind: ApplicationMetricKind): MetricAvailability {
  const messages: Record<
    'applicationRequests' | 'distributedTraces' | 'rootCauseAnalysis',
    Pick<MetricAvailability, 'reason' | 'setup'>
  > = {
    applicationRequests: {
      reason: 'Docker does not know whether an application request succeeded or failed.',
      setup: 'NEXOPS does not yet ingest application metrics. This needs application instrumentation and a Manager metric-ingest/storage path before a request failure rate can appear here.',
    },
    distributedTraces: {
      reason: 'The Docker agent has no trace source, and NEXOPS has no trace ingestion/viewer wired into this workspace yet.',
      setup: 'Add application OpenTelemetry instrumentation and a trace receiver/storage/correlation path before traces can appear here.',
    },
    rootCauseAnalysis: {
      reason: 'There is no correlated application trace and metric data for root-cause analysis.',
      setup: 'This requires application traces, metrics/logs ingestion, shared service/container identity, and a correlation/analysis pipeline; those backend pieces are not implemented yet.',
    },
  }
  return { state: 'unavailable', ...messages[kind] }
}

function getHostAvailability(agent: ManagedAgent): MetricAvailability | null {
  if (agent.runtime !== 'docker') {
    return {
      state: 'unavailable',
      reason: `The ${agent.runtime} runtime does not provide this Docker-specific metric.`,
      setup: 'Connect a Docker agent for this collector. Other runtimes need their own telemetry collector.',
      action: { label: 'Open connectors', href: '/workspace/agents/install' },
    }
  }
  if (agent.status !== 'online') {
    return {
      state: agent.status === 'pending' ? 'waiting' : 'unavailable',
      reason: agent.status === 'pending' ? 'The Docker agent has not checked in yet.' : 'The Docker agent is offline.',
      setup: 'Start or reconnect the agent, then confirm it can reach the Manager and Docker Engine.',
      action: { label: 'View host status', href: hostPath(agent) },
    }
  }
  if (agent.runtime_status !== 'connected') {
    return {
      state: 'unavailable',
      reason: 'The agent is online, but it cannot reach the Docker Engine.',
      setup: 'Check the Docker socket/daemon address and the agent service account permissions.',
      action: { label: 'View host status', href: hostPath(agent) },
    }
  }
  return null
}

function available(): MetricAvailability {
  return {
    state: 'available',
    reason: 'The agent is reporting this Docker metric.',
    setup: 'No setup is needed.',
  }
}

function hostPath(agent: ManagedAgent): string {
  return `/workspace/hosts/${encodeURIComponent(agent.id)}`
}
