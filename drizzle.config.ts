import { defineConfig } from 'drizzle-kit';

export default defineConfig({
    dialect: 'postgresql',
    dbCredentials: { url: 'postgres://postgres:postgres@localhost:5433/hotel_booking?sslmode=disable' },
});
