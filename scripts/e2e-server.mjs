import { spawn, execFileSync } from 'node:child_process';
import { randomBytes } from 'node:crypto';
import { existsSync } from 'node:fs';
import { resolve } from 'node:path';
import { Pool } from 'pg';
import { hashPassword } from '../lib/auth.mjs';

const port = Number(process.env.E2E_PORT || 3199);
const url = `http://127.0.0.1:${port}`;
const password = process.env.E2E_PASSWORD || 'e2e-disposable-test-password-123';
const baseDatabaseUrl = process.env.E2E_DATABASE_URL || process.env.TEST_DATABASE_URL;

if (!baseDatabaseUrl) {
  console.error('Set E2E_DATABASE_URL or TEST_DATABASE_URL to run Playwright E2E tests.');
  process.exit(1);
}

const standaloneServer = resolve('.next/standalone/server.js');
if (!existsSync(standaloneServer)) {
  console.error('Standalone build missing. Run `pnpm build` before `pnpm test:e2e`.');
  process.exit(1);
}

const dbName = `billhub_e2e_${process.pid}_${Date.now()}`;
const adminPool = new Pool({ connectionString: baseDatabaseUrl });
await adminPool.query(`CREATE DATABASE "${dbName}"`);
const parsed = new URL(baseDatabaseUrl);
parsed.pathname = `/${dbName}`;
const databaseUrl = parsed.toString();

const env = {
  ...process.env,
  NODE_ENV: 'production',
  PORT: String(port),
  HOSTNAME: '127.0.0.1',
  APP_URL: url,
  DATABASE_URL: databaseUrl,
  ADMIN_USERNAME: 'admin',
  ADMIN_PASSWORD_HASH: hashPassword(password),
  SESSION_SECRET: randomBytes(32).toString('hex'),
  LIVE_SUBMISSIONS_ENABLED: 'false',
};

execFileSync(process.execPath, ['scripts/migrate.mjs'], { env, stdio: 'inherit' });

const child = spawn(process.execPath, [standaloneServer], {
  env,
  stdio: 'inherit',
});

let cleaning = false;
async function cleanup(code = 0) {
  if (cleaning) return;
  cleaning = true;
  if (!child.killed) {
    child.kill('SIGTERM');
    await new Promise((r) => setTimeout(r, 400));
  }
  await adminPool.query(`DROP DATABASE IF EXISTS "${dbName}" WITH (FORCE)`).catch(() => {});
  await adminPool.end().catch(() => {});
  process.exit(code);
}

process.on('SIGINT', () => cleanup(0));
process.on('SIGTERM', () => cleanup(0));
child.on('exit', (code) => cleanup(code ?? 0));
