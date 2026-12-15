# Hotels frontend

React + Vite + TypeScript, Tailwind v4, shadcn-style components, TanStack Query, React Router, Zod.

## Run

```bash
npm install
cp .env.example .env
npm run dev
```

Start the Go API on `:8080` first. In dev, calls to `/api/catalog/...` are proxied to `http://localhost:8080/catalog/...`
(change the target with `API_PROXY_TARGET` in `.env`).

## Things to adjust

- `src/features/catalog/lib/amenity-options.config.ts`: amenity values must match your seed data.
- `VITE_CURRENCY` in `.env`: currency code used to format prices.
- `src/features/catalog/api/catalog.schema.ts`: `hotelRoomSchema` expects snake_case room fields like the search presenter.
