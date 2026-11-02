// Disposable CI configuration. Never use these credentials for a real deployment.
import { writeFileSync } from 'node:fs';
import { randomBytes } from 'node:crypto';
import { hashPassword } from '../lib/auth.mjs';

if (!process.env.CI || !process.env.SMOKE_PASSWORD || !process.env.DATABASE_URL)
  throw new Error(
    'This script is only for CI (requires CI, SMOKE_PASSWORD, DATABASE_URL). For deployment use scripts/setup.mjs.',
  );

writeFileSync(
  '.env.ci',
  [
    `APP_URL=${process.env.SMOKE_URL}`,
    `ADMIN_USERNAME=admin`,
    `ADMIN_PASSWORD_HASH=${hashPassword(process.env.SMOKE_PASSWORD)}`,
    `SESSION_SECRET=${randomBytes(32).toString('hex')}`,
    `DATABASE_URL=${process.env.DATABASE_URL}`,
    `LIVE_SUBMISSIONS_ENABLED=false`,
    '',
  ].join('\n'),
  { mode: 0o600 },
);
