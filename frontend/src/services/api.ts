import { ApiError } from '../types/checkout.types';

class ApiClient {
  async get<T>(url: string, signal?: AbortSignal): Promise<T> {
    const res = await fetch(url, { signal });
    if (!res.ok) {
      const err: ApiError = await res.json();
      throw err;
    }
    return res.json();
  }

  async post<T>(url: string, body: unknown, signal?: AbortSignal): Promise<T> {
    const res = await fetch(url, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify(body),
      signal,
    });

    if (!res.ok) {
      const err: ApiError = await res.json();
      throw err;
    }
    return res.json();
  }
}

export const api = new ApiClient();
