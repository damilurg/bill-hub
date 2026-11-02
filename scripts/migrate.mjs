import { createHash } from 'node:crypto';
import { readdirSync, readFileSync } from 'node:fs';
import { fileURLToPath, pathToFileURL } from 'node:url';
import { resolve } from 'node:path';
import { closePool, getPool } from '../db/postgres.mjs';

const MIGRATION_LOCK_ID = 847291042;

export async function migrate(
  pool = getPool(),
  directory = fileURLToPath(new URL('../drizzle/', import.meta.url)),
) {
  const client = await pool.connect();
  try {
    await client.query('SELECT pg_advisory_lock($1)', [MIGRATION_LOCK_ID]);
    await client.query(`
      CREATE TABLE IF NOT EXISTS _bill_hub_migrations (
        name TEXT PRIMARY KEY,
        checksum TEXT NOT NULL,
        applied_at TEXT NOT NULL
      )
    `);
    const files = readdirSync(directory)
      .filter((f) => /^\d+.*\.sql$/.test(f))
      .sort();
    for (const name of files) {
      const sql = readFileSync(resolve(directory, name), 'utf8');
      const checksum = createHash('sha256').update(sql).digest('hex');
      await client.query('BEGIN');
      try {
        const { rows } = await client.query(
          'SELECT checksum FROM _bill_hub_migrations WHERE name = $1',
          [name],
        );
        const existing = rows[0];
        if (existing && existing.checksum !== checksum) {
          throw new Error(`Applied migration was modified: ${name}`);
        }
        if (!existing) {
          await client.query(sql);
          await client.query(
            'INSERT INTO _bill_hub_migrations (name, checksum, applied_at) VALUES ($1, $2, $3)',
            [name, checksum, new Date().toISOString()],
          );
        }
        await client.query('COMMIT');
      } catch (error) {
        await client.query('ROLLBACK');
        throw error;
      }
    }
  } finally {
    await client.query('SELECT pg_advisory_unlock($1)', [MIGRATION_LOCK_ID]).catch(() => {});
    client.release();
  }
}

if (process.argv[1] && import.meta.url === pathToFileURL(resolve(process.argv[1])).href) {
  try {
    await migrate();
    console.log('Database migrations complete.');
  } finally {
    await closePool();
  }
}
