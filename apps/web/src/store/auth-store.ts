"use client";

import { create } from "zustand";

const TOKEN_KEY = "saas_access_token";

type AuthState = {
  accessToken: string | null;
  setAccessToken: (token: string) => void;
  clearAccessToken: () => void;
  hydrate: () => string | null;
};

export const useAuthStore = create<AuthState>((set) => ({
  accessToken: null,
  setAccessToken: (accessToken) => {
    localStorage.setItem(TOKEN_KEY, accessToken);
    set({ accessToken });
  },
  clearAccessToken: () => {
    localStorage.removeItem(TOKEN_KEY);
    set({ accessToken: null });
  },
  hydrate: () => {
    const accessToken = typeof window === "undefined" ? null : localStorage.getItem(TOKEN_KEY);
    set({ accessToken });
    return accessToken;
  },
}));

export function currentAccessToken() {
  const state = useAuthStore.getState();
  return state.accessToken ?? state.hydrate();
}

