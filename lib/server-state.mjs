import { getPool } from '../db/postgres.mjs';

function parseJson(raw, fallback) {
  if (typeof raw !== 'string') return raw ?? fallback;
  try {
    return JSON.parse(raw);
  } catch {
    return fallback;
  }
}

/**
 * Loads initial dashboard state directly from PostgreSQL during Next.js SSR.
 */
export async function loadInitialState(owner = 'owner') {
  try {
    const pool = getPool();
    const [accRes, readRes, recRes] = await Promise.all([
      pool.query(
        'SELECT provider, account, meters_json, updated FROM utility_accounts WHERE owner = $1 ORDER BY provider',
        [owner],
      ),
      pool.query(
        'SELECT id, provider, account, period, values_json, status, detail, created FROM utility_readings WHERE owner = $1 ORDER BY period DESC, created DESC',
        [owner],
      ),
      pool.query(
        'SELECT id, period, category, title, account, amount, paid_amount, status, due_date, paid_date, items_json, file_name, file_data, payment_method, transaction_id, paid_file_name, paid_file_data, notes, created, updated FROM utility_receipts WHERE owner = $1 ORDER BY period DESC, created DESC',
        [owner],
      ),
    ]);

    return {
      accounts: accRes.rows.map((r) => ({
        provider: r.provider,
        account: r.account,
        meters: parseJson(r.meters_json, []),
        updated: r.updated,
      })),
      readings: readRes.rows.map((r) => ({
        id: r.id,
        provider: r.provider,
        account: r.account,
        period: r.period,
        values: parseJson(r.values_json, []),
        status: r.status,
        detail: r.detail,
        created: r.created,
      })),
      receipts: recRes.rows.map((r) => ({
        id: r.id,
        period: r.period,
        category: r.category,
        title: r.title,
        account: r.account,
        amount: r.amount,
        paidAmount: r.paid_amount,
        status: r.status,
        dueDate: r.due_date,
        paidDate: r.paid_date,
        items: parseJson(r.items_json, []),
        fileName: r.file_name,
        fileData: r.file_data,
        paymentMethod: r.payment_method,
        transactionId: r.transaction_id,
        paidFileName: r.paid_file_name,
        paidFileData: r.paid_file_data,
        notes: r.notes,
        created: r.created,
        updated: r.updated,
      })),
    };
  } catch {
    return null;
  }
}
