import { http } from '@inertiajs/react';

export interface JSONResponse<T> {
  status: number;
  data: T | undefined;
}

/**
 * postJSON posts body to a panel endpoint through Inertia's HTTP client,
 * which adds the CSRF header, and returns the status and decoded body. An
 * error status is returned too, not thrown; a network failure throws.
 */
export async function postJSON<T>(url: string, body: unknown): Promise<JSONResponse<T>> {
  const headers = { Accept: 'application/json', 'Content-Type': 'application/json', 'X-Requested-With': 'XMLHttpRequest' };
  try {
    const res = await http.getClient().request({ method: 'post', url, data: body, headers });
    return { status: res.status, data: decode<T>(res.data) };
  } catch (error) {
    const response = (error as { response?: { status: number; data: string } }).response;
    if (response) return { status: response.status, data: decode<T>(response.data) };
    throw error;
  }
}

function decode<T>(data: unknown): T | undefined {
  if (typeof data !== 'string') return data as T;
  if (data === '') return undefined;
  try {
    return JSON.parse(data) as T;
  } catch {
    return undefined;
  }
}
