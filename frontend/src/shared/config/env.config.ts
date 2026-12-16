export const env = {
  apiUrl: import.meta.env.VITE_API_URL ?? '/api',
  cognitoEndpoint: import.meta.env.VITE_COGNITO_ENDPOINT ?? '/cognito',
  cognitoClientId: import.meta.env.VITE_COGNITO_CLIENT_ID ?? '',
  currency: import.meta.env.VITE_CURRENCY ?? 'USD',
}
