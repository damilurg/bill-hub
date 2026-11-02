import { chmodSync, mkdirSync, writeFileSync } from 'node:fs';
import { dirname, resolve } from 'node:path';
import { pathToFileURL } from 'node:url';
import { closePool, getPool } from '../db/postgres.mjs';

export async function backupTo(destination, pool = getPool()) {
  const file = resolve(destination);
  mkdirSync(dirname(file), { recursive: true });
  const client = await pool.connect();
  try {
    await client.query('BEGIN TRANSACTION ISOLATION LEVEL REPEATABLE READ READ ONLY');
    const accounts = await client.query('SELECT * FROM utility_accounts ORDER BY provider, id');
    const readings = await client.query(
      'SELECT * FROM utility_readings ORDER BY period, provider, id',
    );
    const receipts = await client.query(
      'SELECT * FROM utility_receipts ORDER BY period, category, id',
    );
    await client.query('COMMIT');
    const payload = {
      format: 2,
      dialect: 'postgresql',
      exportedAt: new Date().toISOString(),
      tables: {
        utility_accounts: accounts.rows,
        utility_readings: readings.rows,
        utility_receipts: receipts.rows,
      },
    };
    writeFileSync(file, JSON.stringify(payload, null, 2), { mode: 0o600 });
    chmodSync(file, 0o600);
    return file;
  } catch (error) {
    await client.query('ROLLBACK').catch(() => {});
    throw error;
  } finally {
    client.release();
  }
}

if (process.argv[1] && import.meta.url === pathToFileURL(resolve(process.argv[1])).href) {
  const destination =
    process.argv[2] ||
    resolve('backups', `bill-hub-${new Date().toISOString().replace(/[:.]/g, '-')}.json`);
  try {
    console.log(await backupTo(destination));
  } finally {
    await closePool();
  }
}
