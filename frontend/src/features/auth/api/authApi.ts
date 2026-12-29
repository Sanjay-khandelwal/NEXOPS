import { postJson } from '../../../shared/api/http'

export interface AuthUser {
  id: string
  email: string
  full_name: string
  status: string
  email_verified: boolean
  default_organization_id?: string
  created_at: string
}

export interface RegisterUserRequest {
  email: string
  full_name: string
  password: string
}

export interface LoginRequest {
  email: string
  password: string
}

export interface VerifyEmailRequest {
  token: string
}

export interface RefreshTokenRequest {
  refresh_token: string
}

export interface TokenPairResponse {
  access_token: string
  refresh_token: string
  token_type: string
  access_expires_at: string
  refresh_expires_at: string
  user?: AuthUser
}

export interface LoginResponse extends TokenPairResponse {
  user: AuthUser
}

export type RegisteredUser = AuthUser

export function registerUser(
  request: RegisterUserRequest,
): Promise<RegisteredUser> {
  return postJson<RegisterUserRequest, RegisteredUser>(
    '/api/v1/identity/register',
    request,
  )
}

export function loginUser(request: LoginRequest): Promise<LoginResponse> {
  return postJson<LoginRequest, LoginResponse>(
    '/api/v1/identity/login',
    request,
  )
}

export function refreshTokens(
  refreshToken: string,
): Promise<TokenPairResponse> {
  return postJson<RefreshTokenRequest, TokenPairResponse>(
    '/api/v1/identity/refresh',
    { refresh_token: refreshToken },
  )
}

export async function logoutUser(refreshToken: string): Promise<void> {
  await postJson<RefreshTokenRequest, null>(
    '/api/v1/identity/logout',
    { refresh_token: refreshToken },
  )
}

export async function verifyEmail(token: string): Promise<void> {
  await postJson<VerifyEmailRequest, null>(
    '/api/v1/identity/email/verify',
    { token },
  )
}
