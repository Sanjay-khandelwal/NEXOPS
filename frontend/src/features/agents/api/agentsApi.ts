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
    typeof value.created_at === 'string'
  )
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
): Promise<EnrollmentToken> {
  const response = await fetchWithAuth('/api/v1/agents/enrollment-tokens', accessToken, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ organization_id: organizationId, name }),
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
): Promise<EnrollmentToken> {
  const response = await fetchWithAuth('/api/v1/agents/enrollment-tokens/reset', accessToken, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({
      organization_id: organizationId,
      name,
      token: previousToken,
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
