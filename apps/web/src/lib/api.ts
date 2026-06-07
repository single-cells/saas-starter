"use client";

import { currentAccessToken, useAuthStore } from "@/store/auth-store";

export type SaaSMode = "organization" | "individual";

const API_URL = process.env.NEXT_PUBLIC_API_URL ?? "http://localhost:8080";
export class ApiError extends Error {
  constructor(public code: string, message: string) {
    super(message);
  }
}

export function token() {
  return currentAccessToken();
}

export function saveToken(value: string) {
  useAuthStore.getState().setAccessToken(value);
}

export function clearToken() {
  useAuthStore.getState().clearAccessToken();
}

export async function api<T>(path: string, init: RequestInit = {}, retry = true): Promise<T> {
  const headers = new Headers(init.headers);
  headers.set("Content-Type", "application/json");
  const current = token();
  if (current) headers.set("Authorization", `Bearer ${current}`);
  const response = await fetch(`${API_URL}/api/v1${path}`, {
    ...init,
    headers,
    credentials: "include",
  });
  if (response.status === 401 && retry && current) {
    const refreshed = await fetch(`${API_URL}/api/v1/auth/refresh`, {
      method: "POST",
      credentials: "include",
    });
    if (refreshed.ok) {
      const session = await refreshed.json();
      saveToken(session.accessToken);
      return api<T>(path, init, false);
    }
    clearToken();
  }
  if (!response.ok) {
    const body = await response.json().catch(() => null);
    throw new ApiError(body?.error?.code ?? "REQUEST_FAILED", body?.error?.message ?? "请求失败");
  }
  if (response.status === 204) return undefined as T;
  return response.json();
}

export async function signOut() {
  await api<void>("/auth/logout", { method: "POST" }).catch(() => undefined);
  clearToken();
}
