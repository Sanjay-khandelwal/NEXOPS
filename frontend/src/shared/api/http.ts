function isRecord(value: unknown): value is Record<string, unknown> {
  return typeof value === 'object' && value !== null
}

export async function postJson<TRequest, TResponse>(
  path: string,
  requestBody: TRequest,
): Promise<TResponse> {
  let response: Response
  try {
    response = await fetch(path, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify(requestBody),
    })
  } catch (error) {
    throw new Error('Unable to reach the identity service. Check that it is running.', {
      cause: error,
    })
  }

  let payload: unknown
  try {
    payload = await response.json()
  } catch (error) {
    throw new Error('The identity service returned an invalid response.', {
      cause: error,
    })
  }

  if (!isRecord(payload) || typeof payload.success !== 'boolean') {
    throw new Error('The identity service returned an unexpected response.')
  }

  if (!response.ok || payload.success !== true) {
    const message =
      typeof payload.message === 'string'
        ? payload.message
        : 'The request could not be completed.'
    throw new Error(message)
  }

  return payload.data as TResponse
}
