import { hashPassword, createSession } from '../lib/auth.mjs';
export const password = 'foo-bar-test-password-do-not-deploy';
process.env.APP_URL = 'https://app.test';
process.env.ADMIN_USERNAME = 'admin';
process.env.ADMIN_PASSWORD_HASH = hashPassword(password);
process.env.SESSION_SECRET = 'ab'.repeat(32);
process.env.DATABASE_URL =
  process.env.TEST_DATABASE_URL ||
  process.env.DATABASE_URL ||
  'postgres://billhub:foo@127.0.0.1:5432/billhub_test?sslmode=disable';
process.env.LIVE_SUBMISSIONS_ENABLED = 'true';
export const testCookie = () => `bill_hub_session=${createSession()}`;
