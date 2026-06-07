"use client";

import { FormEvent, useState, use } from "react";
import { useRouter } from "next/navigation";
import { AuthCard } from "@/components/auth-card";
import { Field, FormMessage, SubmitButton } from "@/components/form";
import { api } from "@/lib/api";

export default function ResetPasswordPage({ params }: { params: Promise<{ token: string }> }) {
  const { token } = use(params);
  const router = useRouter();
  const [pending, setPending] = useState(false);
  const [error, setError] = useState("");
  async function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault(); setPending(true); setError("");
    const password = new FormData(event.currentTarget).get("password");
    try {
      await api("/auth/reset-password", { method: "POST", body: JSON.stringify({ token, password }) });
      router.replace("/login");
    } catch (err) { setError(err instanceof Error ? err.message : "重置失败"); setPending(false); }
  }
  return <AuthCard title="设置新密码" subtitle="新密码至少包含 10 个字符">
    <form className="space-y-4" onSubmit={submit}>
      <Field label="新密码" name="password" type="password" />
      <FormMessage error={error} />
      <SubmitButton pending={pending}>更新密码</SubmitButton>
    </form>
  </AuthCard>;
}

