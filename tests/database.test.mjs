import { test } from 'node:test';
import assert from 'node:assert/strict';
import { mkdtempSync, readFileSync, rmSync, writeFileSync } from 'node:fs';
import { join } from 'node:path';
import { tmpdir } from 'node:os';
import { Pool } from 'pg';
import { migrate } from '../scripts/migrate.mjs';
import { backupTo } from '../scripts/backup.mjs';

const pgUrl = process.env.TEST_DATABASE_URL || '';

function scopedUrl(baseUrl, schema) {
  const u = new URL(baseUrl);
  u.searchParams.set('options', `-c search_path=${schema}`);
  return u.toString();
}

test('PostgreSQL migration is repeatable and refuses edited applied SQL', async (t) => {
  if (!pgUrl) {
    t.skip('Set TEST_DATABASE_URL to run PostgreSQL migration tests');
    return;
  }
  const schema = `mig_${Date.now()}_${Math.floor(Math.random() * 10000)}`;
  const admin = new Pool({ connectionString: pgUrl });
  await admin.query(`CREATE SCHEMA "${schema}"`);
  const pool = new Pool({ connectionString: scopedUrl(pgUrl, schema) });
  const directory = mkdtempSync(join(tmpdir(), 'bill-pg-migration-'));
  try {
    writeFileSync(join(directory, '0001_foo.sql'), 'CREATE TABLE foo_fixture (id TEXT);');
    await migrate(pool, directory);
    await migrate(pool, directory);
    const { rows } = await pool.query('SELECT count(*)::int AS n FROM _bill_hub_migrations');
    assert.equal(rows[0].n, 1);

    writeFileSync(join(directory, '0001_foo.sql'), 'DROP TABLE foo_fixture;');
    await assert.rejects(() => migrate(pool, directory), /modified/);
    const { rows: fixtureRows } = await pool.query('SELECT count(*)::int AS n FROM foo_fixture');
    assert.equal(fixtureRows[0].n, 0);
  } finally {
    await pool.end();
    await admin.query(`DROP SCHEMA IF EXISTS "${schema}" CASCADE`);
    await admin.end();
    rmSync(directory, { recursive: true, force: true });
  }
});

test('PostgreSQL consistent JSON backup contains committed rows', async (t) => {
  if (!pgUrl) {
    t.skip('Set TEST_DATABASE_URL to run PostgreSQL backup tests');
    return;
  }
  const schema = `bak_${Date.now()}_${Math.floor(Math.random() * 10000)}`;
  const admin = new Pool({ connectionString: pgUrl });
  await admin.query(`CREATE SCHEMA "${schema}"`);
  const pool = new Pool({ connectionString: scopedUrl(pgUrl, schema) });
  const directory = mkdtempSync(join(tmpdir(), 'bill-pg-backup-'));
  try {
    await migrate(pool);
    await pool.query(
      'INSERT INTO utility_accounts (id, owner, provider, account, meters, updated) VALUES ($1, $2, $3, $4, $5, $6)',
      ['foo-id', 'owner', 'water', '000000123', '[]', '2026-12-23T00:00:00Z'],
    );
    const file = await backupTo(join(directory, 'backup.json'), pool);
    const parsed = JSON.parse(readFileSync(file, 'utf8'));
    assert.equal(parsed.dialect, 'postgresql');
    assert.equal(parsed.tables.utility_accounts.length, 1);
    assert.equal(parsed.tables.utility_accounts[0].account, '000000123');
  } finally {
    await pool.end();
    await admin.query(`DROP SCHEMA IF EXISTS "${schema}" CASCADE`);
    await admin.end();
    rmSync(directory, { recursive: true, force: true });
  }
});
