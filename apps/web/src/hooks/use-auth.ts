import { useMutation } from "@tanstack/react-query";
import { useAuthStore } from "@/store/auth.store";
import type { Result } from "@socialai/shared";
import type { TokenResponse, UserLoginInput, UserRegisterInput } from "@socialai/shared";

const API_BASE = process.env.NEXT_PUBLIC_API_URL ?? "http://localhost:8081/api/v1";

async function postJSON<T>(path: string, body: unknown): Promise<T> {
  const res = await fetch(`${API_BASE}${path}`, {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    credentials: "include",
    body: JSON.stringify(body),
  });
  if (!res.ok) {
    const err = await res.json().catch(() => ({ message: `HTTP ${res.status}` }));
    throw new Error((err as { message?: string }).message ?? `HTTP ${res.status}`);
  }
  return res.json() as Promise<T>;
}

async function postEmpty<T>(path: string): Promise<T> {
  const res = await fetch(`${API_BASE}${path}`, {
    method: "POST",
    credentials: "include",
  });
  if (!res.ok) {
    const err = await res.json().catch(() => ({ message: `HTTP ${res.status}` }));
    throw new Error((err as { message?: string }).message ?? `HTTP ${res.status}`);
  }
  return res.json() as Promise<T>;
}

export function useAuth() {
  const { setUser, clearUser } = useAuthStore();

  const loginMutation = useMutation({
    mutationFn: (data: UserLoginInput) =>
      postJSON<Result<TokenResponse>>("/auth/login", data),
    onSuccess: (data) => {
      if (data.data) {
        setUser(data.data.user);
      }
    },
  });

  const registerMutation = useMutation({
    mutationFn: (data: UserRegisterInput) =>
      postJSON<Result<TokenResponse>>("/auth/register", data),
    onSuccess: (data) => {
      if (data.data) {
        setUser(data.data.user);
      }
    },
  });

  const logoutMutation = useMutation({
    mutationFn: () => postEmpty<Result<{ message: string }>>("/auth/logout"),
    onSuccess: () => {
      clearUser();
    },
  });

  return {
    login: loginMutation.mutateAsync,
    register: registerMutation.mutateAsync,
    logout: logoutMutation.mutateAsync,
    isLoading: loginMutation.isPending || registerMutation.isPending || logoutMutation.isPending,
    error: loginMutation.error ?? registerMutation.error ?? logoutMutation.error,
  };
}
