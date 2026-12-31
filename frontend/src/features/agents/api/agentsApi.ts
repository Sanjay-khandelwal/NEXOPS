export interface EnrollmentToken {
  enrollment_token: string
  expires_at: string
}

export interface ManagedAgent {
  id: string
  organization_id: string
  name: string
  runtime: string
  runtime_status: string
  version: string
  status: 'pending' | 'online' | 'offline' | 'revoked' | string
  last_seen_at?: string
  created_at: string
  containers?: ManagedContainer[]
  container_inventory_at?: string
  container_control_enabled: boolean
}

export interface ManagedContainerEvent {
  agent_id: string
  action: string
  container_id: string
  container_name?: string
  occurred_at: string
}

export interface ManagedContainer {
  id: string
  name: string
  image: string
  state: string
  status: string
  health_status?: string
  ports?: ManagedContainerPort[] | null
  started_at?: string
  restart_count?: number
  metrics?: ManagedContainerMetrics | null
}

export interface ManagedContainerPort {
  ip?: string
  private_port: number
  public_port?: number
  protocol: string
}

export interface ManagedContainerMetrics {
  sampled_at?: string
  cpu?: ManagedContainerCPUMetrics | null
  memory?: {
    usage_bytes: number
    limit_bytes: number
  } | null
  network?: ManagedContainerNetworkMetrics | null
  disk_io?: {
    available: boolean
    operations_available: boolean
    read_bytes: number
    write_bytes: number
    read_operations: number
    write_operations: number
  } | null
}

export interface ManagedContainerNetworkMetrics {
  available?: boolean
  received_bytes: number
  sent_bytes: number
  received_packets?: number
  sent_packets?: number
  received_errors?: number
  sent_errors?: number
  received_dropped?: number
  sent_dropped?: number
  interfaces?: ManagedContainerNetworkInterface[]
}

export interface ManagedContainerNetworkInterface {
  name: string
  received_bytes: number
  sent_bytes: number
  received_packets: number
  sent_packets: number
  received_errors: number
  sent_errors: number
  received_dropped: number
  sent_dropped: number
}

export interface ManagedContainerCPUMetrics {
  sampled: boolean
  utilization_percent?: number
  online_cores?: number
  user_time_seconds?: number
  system_time_seconds?: number
  limit_available?: boolean
  limit_cores?: number | null
  throttling_available?: boolean
  periods?: number
  throttled_periods?: number
  throttled_time_seconds?: number
  throttled_percent?: number
}

function isRecord(value: unknown): value is Record<string, unknown> {
  return typeof value === 'object' && value !== null
}

function isManagedAgent(value: unknown): value is ManagedAgent {
  return (
    isRecord(value) &&
    typeof value.id === 'string' &&
    typeof value.organization_id === 'string' &&
    typeof value.name === 'string' &&
    typeof value.runtime === 'string' &&
    typeof value.runtime_status === 'string' &&
    typeof value.version === 'string' &&
    typeof value.status === 'string' &&
    typeof value.created_at === 'string' &&
    typeof value.container_control_enabled === 'boolean' &&
    (value.containers === undefined ||
      (Array.isArray(value.containers) && value.containers.every(isManagedContainer))) &&
    (value.container_inventory_at === undefined ||
      typeof value.container_inventory_at === 'string')
  )
}

function isManagedContainerEvent(value: unknown): value is ManagedContainerEvent {
  return (
    isRecord(value) &&
    typeof value.agent_id === 'string' &&
    typeof value.action === 'string' &&
    typeof value.container_id === 'string' &&
    (value.container_name === undefined || typeof value.container_name === 'string') &&
    typeof value.occurred_at === 'string' &&
    !Number.isNaN(Date.parse(value.occurred_at))
  )
}

function isManagedContainer(value: unknown): value is ManagedContainer {
  return (
    isRecord(value) &&
    typeof value.id === 'string' &&
    typeof value.name === 'string' &&
    typeof value.image === 'string' &&
    typeof value.state === 'string' &&
    typeof value.status === 'string' &&
    (value.health_status === undefined || typeof value.health_status === 'string') &&
    (value.ports === undefined ||
      value.ports === null ||
      (Array.isArray(value.ports) && value.ports.every(isManagedContainerPort))) &&
    (value.started_at === undefined || typeof value.started_at === 'string') &&
    (value.restart_count === undefined || isNonNegativeInteger(value.restart_count)) &&
    (value.metrics === undefined ||
      value.metrics === null ||
      isManagedContainerMetrics(value.metrics))
  )
}

function isManagedContainerMetrics(value: unknown): value is ManagedContainerMetrics {
  return (
    isRecord(value) &&
    (value.sampled_at === undefined || typeof value.sampled_at === 'string') &&
    (value.cpu === undefined || value.cpu === null || isManagedContainerCPUMetrics(value.cpu)) &&
    (value.memory === undefined ||
      value.memory === null ||
      (isRecord(value.memory) &&
        isNonNegativeNumber(value.memory.usage_bytes) &&
        isNonNegativeNumber(value.memory.limit_bytes))) &&
    (value.network === undefined ||
      value.network === null ||
      isManagedContainerNetworkMetrics(value.network)) &&
    (value.disk_io === undefined ||
      value.disk_io === null ||
      (isRecord(value.disk_io) &&
        typeof value.disk_io.available === 'boolean' &&
        typeof value.disk_io.operations_available === 'boolean' &&
        isNonNegativeNumber(value.disk_io.read_bytes) &&
        isNonNegativeNumber(value.disk_io.write_bytes) &&
        isNonNegativeNumber(value.disk_io.read_operations) &&
        isNonNegativeNumber(value.disk_io.write_operations)))
  )
}

function isManagedContainerNetworkMetrics(value: unknown): value is ManagedContainerNetworkMetrics {
  return (
    isRecord(value) &&
    (value.available === undefined || typeof value.available === 'boolean') &&
    isNonNegativeNumber(value.received_bytes) &&
    isNonNegativeNumber(value.sent_bytes) &&
    optionalNonNegativeNumber(value.received_packets) &&
    optionalNonNegativeNumber(value.sent_packets) &&
    optionalNonNegativeNumber(value.received_errors) &&
    optionalNonNegativeNumber(value.sent_errors) &&
    optionalNonNegativeNumber(value.received_dropped) &&
    optionalNonNegativeNumber(value.sent_dropped) &&
    (value.interfaces === undefined ||
      (Array.isArray(value.interfaces) && value.interfaces.every(isManagedContainerNetworkInterface)))
  )
}

function isManagedContainerNetworkInterface(value: unknown): value is ManagedContainerNetworkInterface {
  return (
    isRecord(value) &&
    typeof value.name === 'string' &&
    isNonNegativeNumber(value.received_bytes) &&
    isNonNegativeNumber(value.sent_bytes) &&
    isNonNegativeNumber(value.received_packets) &&
    isNonNegativeNumber(value.sent_packets) &&
    isNonNegativeNumber(value.received_errors) &&
    isNonNegativeNumber(value.sent_errors) &&
    isNonNegativeNumber(value.received_dropped) &&
    isNonNegativeNumber(value.sent_dropped)
  )
}

function isManagedContainerCPUMetrics(value: unknown): value is ManagedContainerCPUMetrics {
  return (
    isRecord(value) &&
    typeof value.sampled === 'boolean' &&
    optionalNonNegativeNumber(value.utilization_percent) &&
    optionalNonNegativeInteger(value.online_cores) &&
    optionalNonNegativeNumber(value.user_time_seconds) &&
    optionalNonNegativeNumber(value.system_time_seconds) &&
    (value.limit_available === undefined || typeof value.limit_available === 'boolean') &&
    (value.limit_cores === undefined ||
      value.limit_cores === null ||
      (isNonNegativeNumber(value.limit_cores) && value.limit_cores > 0)) &&
    (value.throttling_available === undefined ||
      typeof value.throttling_available === 'boolean') &&
    optionalNonNegativeInteger(value.periods) &&
    optionalNonNegativeInteger(value.throttled_periods) &&
    optionalNonNegativeNumber(value.throttled_time_seconds) &&
    (value.throttled_percent === undefined ||
      (isNonNegativeNumber(value.throttled_percent) && value.throttled_percent <= 100))
  )
}

function optionalNonNegativeInteger(value: unknown): boolean {
  return value === undefined || isNonNegativeInteger(value)
}

function optionalNonNegativeNumber(value: unknown): boolean {
  return value === undefined || isNonNegativeNumber(value)
}

function isManagedContainerPort(value: unknown): value is ManagedContainerPort {
  return (
    isRecord(value) &&
    (value.ip === undefined || typeof value.ip === 'string') &&
    isNonNegativeInteger(value.private_port) &&
    (value.public_port === undefined || isNonNegativeInteger(value.public_port)) &&
    typeof value.protocol === 'string'
  )
}

function isNonNegativeInteger(value: unknown): value is number {
  return typeof value === 'number' && Number.isSafeInteger(value) && value >= 0
}

function isNonNegativeNumber(value: unknown): value is number {
  return typeof value === 'number' && Number.isFinite(value) && value >= 0
}

async function readJson(response: Response): Promise<unknown> {
  try {
    return await response.json()
  } catch (error) {
    throw new Error('The server returned an invalid response.', { cause: error })
  }
}

function getErrorMessage(payload: unknown): string {
  if (isRecord(payload) && typeof payload.error === 'string') {
    return payload.error
  }
  if (isRecord(payload) && typeof payload.message === 'string') {
    return payload.message
  }
  return 'The request could not be completed.'
}

async function fetchWithAuth(path: string, accessToken: string, init?: RequestInit): Promise<Response> {
  try {
    const headers = new Headers(init?.headers)
    headers.set('Authorization', `Bearer ${accessToken}`)
    return await fetch(path, {
      ...init,
      headers,
    })
  } catch (error) {
    throw new Error('Unable to reach the NEXOPS API.', { cause: error })
  }
}

export async function listOrganizationIds(accessToken: string): Promise<string[]> {
  const response = await fetchWithAuth(
    '/api/v1/identity/me/organizations',
    accessToken,
  )
  const payload = await readJson(response)
  if (!response.ok || !isRecord(payload) || payload.success !== true || !isRecord(payload.data)) {
    throw new Error(getErrorMessage(payload))
  }
  const organizationIds = payload.data.organization_ids
  if (!Array.isArray(organizationIds) || !organizationIds.every((id) => typeof id === 'string')) {
    throw new Error('The identity service returned an invalid organization list.')
  }
  return organizationIds
}

export async function createEnrollmentToken(
  accessToken: string,
  organizationId: string,
  name: string,
  containerControlEnabled: boolean,
): Promise<EnrollmentToken> {
  const response = await fetchWithAuth('/api/v1/agents/enrollment-tokens', accessToken, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({
      organization_id: organizationId,
      name,
      container_control_enabled: containerControlEnabled,
    }),
  })
  const payload = await readJson(response)
  if (!response.ok) {
    throw new Error(getErrorMessage(payload))
  }
  if (
    !isRecord(payload) ||
    typeof payload.enrollment_token !== 'string' ||
    typeof payload.expires_at !== 'string'
  ) {
    throw new Error('Agent Connector returned an invalid enrollment response.')
  }
  return {
    enrollment_token: payload.enrollment_token,
    expires_at: payload.expires_at,
  }
}

export async function replaceEnrollmentToken(
  accessToken: string,
  organizationId: string,
  name: string,
  previousToken: string,
  containerControlEnabled: boolean,
): Promise<EnrollmentToken> {
  const response = await fetchWithAuth('/api/v1/agents/enrollment-tokens/reset', accessToken, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({
      organization_id: organizationId,
      name,
      token: previousToken,
      container_control_enabled: containerControlEnabled,
    }),
  })
  const payload = await readJson(response)
  if (!response.ok) {
    throw new Error(getErrorMessage(payload))
  }
  if (
    !isRecord(payload) ||
    typeof payload.enrollment_token !== 'string' ||
    typeof payload.expires_at !== 'string'
  ) {
    throw new Error('Agent Connector returned an invalid enrollment response.')
  }
  return {
    enrollment_token: payload.enrollment_token,
    expires_at: payload.expires_at,
  }
}

export async function setAgentContainerControlEnabled(
  accessToken: string,
  organizationId: string,
  agentId: string,
  enabled: boolean,
): Promise<void> {
  const response = await fetchWithAuth(
    `/api/v1/agents/${encodeURIComponent(agentId)}/container-control?organization_id=${encodeURIComponent(organizationId)}`,
    accessToken,
    {
      method: 'PATCH',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ enabled }),
    },
  )
  const payload = await readJson(response)
  if (!response.ok) {
    throw new Error(getErrorMessage(payload))
  }
  if (!isRecord(payload) || payload.enabled !== enabled) {
    throw new Error('Agent Connector returned an invalid container permission response.')
  }
}

export async function executeManagedContainerAction(
  accessToken: string,
  organizationId: string,
  agentId: string,
  containerId: string,
  action: string,
): Promise<void> {
  const response = await fetchWithAuth(
    `/api/v1/agents/${encodeURIComponent(agentId)}/containers/${encodeURIComponent(containerId)}/actions?organization_id=${encodeURIComponent(organizationId)}`,
    accessToken,
    {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ action }),
    },
  )
  const payload = await readJson(response)
  if (!response.ok) {
    throw new Error(getErrorMessage(payload))
  }
  if (!isRecord(payload) || payload.success !== true) {
    throw new Error('Agent Connector returned an invalid container action response.')
  }
}

export async function getManagedContainerLogs(
  accessToken: string,
  organizationId: string,
  agentId: string,
  containerId: string,
): Promise<string> {
  const response = await fetchWithAuth(
    `/api/v1/agents/${encodeURIComponent(agentId)}/containers/${encodeURIComponent(containerId)}/logs?organization_id=${encodeURIComponent(organizationId)}`,
    accessToken,
  )
  const payload = await readJson(response)
  if (!response.ok) {
    throw new Error(getErrorMessage(payload))
  }
  if (!isRecord(payload) || typeof payload.logs !== 'string' || payload.tail !== 100) {
    throw new Error('Agent Connector returned an invalid container logs response.')
  }
  return payload.logs
}

export async function listManagedAgents(
  accessToken: string,
  organizationId: string,
): Promise<ManagedAgent[]> {
  const response = await fetchWithAuth(
    `/api/v1/agents?organization_id=${encodeURIComponent(organizationId)}`,
    accessToken,
  )
  const payload = await readJson(response)
  if (!response.ok) {
    throw new Error(getErrorMessage(payload))
  }
  if (!Array.isArray(payload) || !payload.every(isManagedAgent)) {
    throw new Error('Agent Connector returned an invalid agent list.')
  }
  return payload
}

export async function watchManagedAgentEvents(
  accessToken: string,
  organizationId: string,
  signal: AbortSignal,
  onConnected: () => void,
  onInventoryUpdate: () => void,
  onContainerEvent: (event: ManagedContainerEvent) => void,
): Promise<void> {
  const response = await fetchWithAuth(
    `/api/v1/agents/events?organization_id=${encodeURIComponent(organizationId)}`,
    accessToken,
    {
      headers: { Accept: 'text/event-stream' },
      signal,
    },
  )
  if (!response.ok) {
    const payload = await readJson(response)
    throw new Error(getErrorMessage(payload))
  }
  if (!response.body) {
    throw new Error('Agent Connector did not provide a live event stream.')
  }

  onConnected()
  const reader = response.body.getReader()
  const decoder = new TextDecoder()
  let buffer = ''
  while (true) {
    const { done, value } = await reader.read()
    if (done) {
      return
    }
    buffer += decoder.decode(value, { stream: true })
    const events = buffer.split(/\r?\n\r?\n/)
    buffer = events.pop() ?? ''
    for (const event of events) {
      const eventName = event
        .split(/\r?\n/)
        .find((line) => line.startsWith('event:'))
        ?.slice('event:'.length)
        .trim()
      if (eventName === 'container-inventory') {
        onInventoryUpdate()
      } else if (eventName === 'container-activity') {
        const data = event
          .split(/\r?\n/)
          .filter((line) => line.startsWith('data:'))
          .map((line) => line.slice('data:'.length).trimStart())
          .join('\n')
        let payload: unknown
        try {
          payload = JSON.parse(data)
        } catch {
          throw new Error('Agent Connector sent invalid container activity data.')
        }
        if (!isManagedContainerEvent(payload)) {
          throw new Error('Agent Connector sent an invalid container activity event.')
        }
        onContainerEvent(payload)
      }
    }
  }
}
