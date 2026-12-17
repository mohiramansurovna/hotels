# Hotels frontend

React + Vite + TypeScript, Tailwind v4, shadcn/ui New York components with the Zinc palette, TanStack Query,
React Router, and Zod. Shadcn configuration lives in `components.json`; shared primitives live in
`src/shared/components/ui`.

## Run

```bash
pnpm install
cp .env.example .env
pnpm run dev
```

Start the Go API and Cognito Local on `:8080` and `:9229` first. In dev, `/api` is proxied to the Go API and `/cognito`
is proxied to Cognito Local (change the targets with `API_PROXY_TARGET` and `COGNITO_PROXY_TARGET` in `.env`).

Set `VITE_COGNITO_CLIENT_ID` in `frontend/.env` to the same Cognito app client ID as the backend's
`COGNITO_CLIENT_ID`. Use a public app client (no client secret) with `USER_PASSWORD_AUTH` enabled. The app sends the
returned access token as a Bearer token to the backend's authenticated `GET /me` and `PUT /me` endpoints. Registration and email confirmation are
handled directly by Cognito; the backend does not provide signup, MFA challenge, or token-refresh endpoints. Access
tokens are kept in `sessionStorage` and are cleared when the user signs out or closes the browser tab.

## Things to adjust

- `src/features/catalog/lib/amenity-options.config.ts`: amenity values must match your seed data.
- `VITE_CURRENCY` in `.env`: currency code used to format prices.
- `src/features/catalog/api/catalog.schema.ts`: `hotelRoomSchema` expects snake_case room fields like the search presenter.
