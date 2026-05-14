import type { Result } from "@socialai/shared";
import { API_PATHS } from "@socialai/shared";

const API_BASE = process.env.NEXT_PUBLIC_API_URL ?? "http://localhost:8081/api/v1";

export interface ApiClientConfig {
  baseURL: string;
}

export class ApiClient {
  constructor(private config: ApiClientConfig) {}

  private async request<T>(path: string, init?: RequestInit): Promise<T> {
    const headers: Record<string, string> = {
      ...(init?.headers as Record<string, string> || {}),
    };

    // Don't set Content-Type for FormData
    if (!(init?.body instanceof FormData)) {
      headers["Content-Type"] = "application/json";
    }

    let res = await fetch(`${this.config.baseURL}${path}`, {
      ...init,
      headers,
      credentials: "include",
    });

    // Auto-refresh on 401
    if (res.status === 401) {
      const refreshRes = await fetch(`${this.config.baseURL}/auth/refresh`, {
        method: "POST",
        credentials: "include",
      });

      if (refreshRes.ok) {
        // Retry original request
        res = await fetch(`${this.config.baseURL}${path}`, {
          ...init,
          headers,
          credentials: "include",
        });
      }
    }

    if (!res.ok) {
      const body = await res.json().catch(() => ({ message: `HTTP ${res.status}` }));
      throw new Error((body as { message?: string }).message ?? `HTTP ${res.status}`);
    }

    return res.json() as Promise<T>;
  }

  async get<T>(path: string): Promise<T> {
    return this.request<T>(path, { method: "GET" });
  }

  async post<T>(path: string, body: unknown): Promise<T> {
    return this.request<T>(path, {
      method: "POST",
      body: JSON.stringify(body),
    });
  }

  async postFormData<T>(path: string, formData: FormData): Promise<T> {
    return this.request<T>(path, {
      method: "POST",
      body: formData,
    });
  }

  async delete<T>(path: string): Promise<T> {
    return this.request<T>(path, { method: "DELETE" });
  }
}

export const api = new ApiClient({ baseURL: API_BASE });
