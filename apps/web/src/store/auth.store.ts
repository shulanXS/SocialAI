import { create } from "zustand";

// User info stored in client (no sensitive data like tokens).
interface UserInfo {
  id: string;
  username: string;
  email: string;
  created_at: string;
}

interface AuthState {
  user: UserInfo | null;
  setUser: (user: UserInfo) => void;
  clearUser: () => void;
}

// Zustand store holds only user info (UI state).
// Tokens are managed via httpOnly Cookies on the server side.
export const useAuthStore = create<AuthState>()((set) => ({
  user: null,
  setUser: (user) => set({ user }),
  clearUser: () => set({ user: null }),
}));
