export interface ApiClientConfig {
  baseURL: string;
  getToken?: () => string | null;
}

export class ApiClient {
  constructor(private config: ApiClientConfig) {}

  private async request<T>(path: string, init?: RequestInit): Promise<T> {
    const headers = init?.headers
      ? { ...this.getAuthHeaders(), ...init.headers }
      : this.getAuthHeaders();
    const res = await fetch(`${this.config.baseURL}${path}`, {
      ...init,
      headers,
    });
    if (!res.ok) {
      const body = await res.json().catch(() => ({ message: `HTTP ${res.status}` }));
      throw new Error((body as { message?: string }).message ?? `HTTP ${res.status}`);
    }
    return res.json() as Promise<T>;
  }

  private getAuthHeaders(): Record<string, string> {
    const headers: Record<string, string> = {};
    const token = this.config.getToken?.();
    if (token) {
      headers["Authorization"] = `Bearer ${token}`;
    }
    return headers;
  }

  async get<T>(path: string): Promise<T> {
    return this.request<T>(path, { method: "GET", headers: this.getAuthHeaders() });
  }

  async post<T>(path: string, body: unknown): Promise<T> {
    return this.request<T>(path, {
      method: "POST",
      headers: { ...this.getAuthHeaders(), "Content-Type": "application/json" },
      body: JSON.stringify(body),
    });
  }

  async postFormData<T>(path: string, formData: FormData): Promise<T> {
    return this.request<T>(path, {
      method: "POST",
      body: formData,
      headers: this.getAuthHeaders(),
    });
  }

  async delete<T>(path: string): Promise<T> {
    return this.request<T>(path, { method: "DELETE", headers: this.getAuthHeaders() });
  }
}
