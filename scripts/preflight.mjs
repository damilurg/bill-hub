import { getConfig } from '../lib/config.mjs';
import { closePool } from '../db/postgres.mjs';
import { migrate } from './migrate.mjs';

getConfig();
try {
  await migrate();
  console.log('Configuration valid; PostgreSQL database ready.');
} finally {
  await closePool();
}
