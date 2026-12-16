import { env } from '@/shared/config/env.config'

type CognitoAuthResponse = {
  AuthenticationResult?: {
    AccessToken?: string
  }
  ChallengeName?: string
}

type CognitoTarget = 'InitiateAuth' | 'SignUp' | 'ConfirmSignUp'

export type UserProfile = {
  id: string
  email: string
  firstName: string
  lastName: string
  phoneNumber: string
}

function isRecord(value: unknown): value is Record<string, unknown> {
  return value !== null && typeof value === 'object'
}

function isAuthResponse(value: unknown): value is CognitoAuthResponse {
  if (!isRecord(value)) return false
  const result = value.AuthenticationResult
  return (
    (result === undefined ||
      (isRecord(result) &&
        (result.AccessToken === undefined || typeof result.AccessToken === 'string'))) &&
    (value.ChallengeName === undefined || typeof value.ChallengeName === 'string')
  )
}

async function cognitoRequest(target: CognitoTarget, body: Record<string, unknown>): Promise<unknown> {
  if (!env.cognitoClientId) {
    throw new Error('Cognito is not configured. Set VITE_COGNITO_CLIENT_ID.')
  }

  let response: Response
  try {
    response = await fetch(`${env.cognitoEndpoint.replace(/\/+$/, '')}/`, {
      method: 'POST',
      headers: {
        'Content-Type': 'application/x-amz-json-1.1',
        'X-Amz-Target': `AWSCognitoIdentityProviderService.${target}`,
      },
      body: JSON.stringify({ ClientId: env.cognitoClientId, ...body }),
    })
  } catch {
    throw new Error("Can't reach Cognito. Check your connection and configuration.")
  }

  let result: unknown
  try {
    result = await response.json()
  } catch {
    throw new Error('Cognito returned an invalid response.')
  }

  if (!response.ok) {
    const message = isRecord(result) && typeof result.message === 'string'
      ? result.message
      : 'Cognito request failed.'
    throw new Error(message)
  }

  return result
}

export async function signInWithPassword(email: string, password: string): Promise<string> {
  const result = await cognitoRequest('InitiateAuth', {
    AuthFlow: 'USER_PASSWORD_AUTH',
    AuthParameters: { USERNAME: email, PASSWORD: password },
  })

  if (!isAuthResponse(result)) {
    throw new Error('Cognito returned an invalid response.')
  }
  const authResponse = result
  const accessToken = authResponse.AuthenticationResult?.AccessToken
  if (!accessToken) {
    const challenge = authResponse.ChallengeName
    throw new Error(
      challenge
        ? `Cognito requires an additional sign-in challenge (${challenge}), which this app does not support yet.`
        : 'Cognito did not return an access token.',
    )
  }

  return accessToken
}

export async function registerWithPassword(email: string, password: string): Promise<boolean> {
  const result = await cognitoRequest('SignUp', {
    Username: email,
    Password: password,
    UserAttributes: [{ Name: 'email', Value: email }],
  })
  if (!isRecord(result) || typeof result.UserConfirmed !== 'boolean') {
    throw new Error('Cognito returned an invalid registration response.')
  }
  return result.UserConfirmed
}

export async function confirmRegistration(email: string, confirmationCode: string): Promise<void> {
  await cognitoRequest('ConfirmSignUp', {
    Username: email,
    ConfirmationCode: confirmationCode,
  })
}

export function parseUserProfile(value: unknown): UserProfile {
  if (
    !isRecord(value) ||
    typeof value.id !== 'string' ||
    typeof value.email !== 'string' ||
    typeof value.firstName !== 'string' ||
    typeof value.lastName !== 'string' ||
    typeof value.phoneNumber !== 'string'
  ) {
    throw new Error('The server returned an invalid user profile.')
  }

  return {
    id: value.id,
    email: value.email,
    firstName: value.firstName,
    lastName: value.lastName,
    phoneNumber: value.phoneNumber,
  }
}
