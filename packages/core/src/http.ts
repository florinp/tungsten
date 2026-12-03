import { http } from '@inertiajs/react';

/** Progress is how much of a request's body has been sent. */
export interface Progress {
  loaded: number;
  total?: number;
}

export interface JSONResponse<T> {
  status: number;
  data: T | undefined;
}

export interface SendOptions {
  method: 'get' | 'post' | 'put' | 'patch' | 'delete';
  url: string;
  /** data is sent as JSON, or as multipart form data when it is FormData. */
  data?: unknown;
  signal?: AbortSignal;
  onUploadProgress?: (event: Progress) => void;
}

/**
 * send sends a request to a panel endpoint through Inertia's HTTP client,
 * which adds the CSRF header, and returns the status and decoded body. An
 * error status is returned too, not thrown; a network failure or an abort
 * throws.
 */
export async function send<T>({ method, url, data, signal, onUploadProgress }: SendOptions): Promise<JSONResponse<T>> {
  const headers: Record<string, string> = { Accept: 'application/json', 'X-Requested-With': 'XMLHttpRequest' };
  // The browser sets a multipart body's content type, with its boundary.
  if (data !== undefined && !(data instanceof FormData)) headers['Content-Type'] = 'application/json';
  try {
    const res = await http.getClient().request({ method, url, data, headers, signal, onUploadProgress });
    return { status: res.status, data: decode<T>(res.data) };
  } catch (error) {
    const response = (error as { response?: { status: number; data: string } }).response;
    if (response) return { status: response.status, data: decode<T>(response.data) };
    throw error;
  }
}

/** postJSON posts body as JSON to a panel endpoint; see send. */
export function postJSON<T>(url: string, body: unknown): Promise<JSONResponse<T>> {
  return send<T>({ method: 'post', url, data: body });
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
