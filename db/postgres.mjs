import { Pool } from 'pg';

let pool;
let poolUrl;

export function databaseUrl(env = process.env) {
  const url = (env.DATABASE_URL || '').trim();
  if (!url) {
    throw new Error('DATABASE_URL is required (postgres://...). Run npm run setup.');
  }
  return url;
}

export function getPool(connectionString = databaseUrl()) {
  if (!pool || poolUrl !== connectionString) {
    if (pool) {
      pool.end().catch(() => {});
    }
    pool = new Pool({
      connectionString,
      max: 10,
      idleTimeoutMillis: 30_000,
      connectionTimeoutMillis: 10_000,
    });
    poolUrl = connectionString;
  }
  return pool;
}

export async function closePool() {
  if (pool) {
    const current = pool;
    pool = undefined;
    poolUrl = undefined;
    await current.end();
  }
}
