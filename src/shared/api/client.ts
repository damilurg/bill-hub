export async function api<T = any>(path: string, body?: unknown): Promise<T> {
  const response = await fetch('/api/' + path, {
    method: body === undefined ? 'GET' : 'POST',
    headers: body === undefined ? {} : { 'Content-Type': 'application/json' },
    body: body === undefined ? undefined : JSON.stringify(body),
  });
  const text = await response.text();
  let data: any;
  try {
    data = JSON.parse(text);
  } catch {
    throw new Error(
      response.status === 401 ? 'Войдите, чтобы сохранить данные.' : 'Сервис временно недоступен.',
    );
  }
  if (!response.ok) {
    throw new Error(data.error || data.detail || 'Не удалось выполнить запрос.');
  }
  return data as T;
}

export async function apiDelete(path: string, body: unknown): Promise<void> {
  const response = await fetch('/api/' + path, {
    method: 'DELETE',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(body),
  });
  if (!response.ok) {
    const text = await response.text();
    let msg = 'Не удалось выполнить запрос.';
    try {
      const data = JSON.parse(text);
      msg = data.error || data.detail || msg;
    } catch {}
    throw new Error(msg);
  }
}
