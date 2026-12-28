import { postJson } from '../../../shared/api/http'

export interface RegisterUserRequest {
  email: string
  full_name: string
  password: string
}

export interface VerifyEmailRequest {
  token: string
}

export interface RegisteredUser {
  id: string
  email: string
  full_name: string
  status: string
  email_verified: boolean
  created_at: string
}

export function registerUser(
  request: RegisterUserRequest,
): Promise<RegisteredUser> {
  return postJson<RegisterUserRequest, RegisteredUser>(
    '/api/v1/identity/register',
    request,
  )
}

export async function verifyEmail(token: string): Promise<void> {
  await postJson<VerifyEmailRequest, null>(
    '/api/v1/identity/email/verify',
    { token },
  )
}
