"use client";

import Link from "next/link";
import { FormEvent, useEffect, useState } from "react";
import { useRouter } from "next/navigation";
import { AuthCard } from "@/components/auth-card";
import { Field, FormMessage, SubmitButton } from "@/components/form";
import { api, SaaSMode, saveToken } from "@/lib/api";

export default function RegisterPage() {
  const router = useRouter();
  const [mode, setMode] = useState<SaaSMode>("organization");
  const [pending, setPending] = useState(false);
  const [error, setError] = useState("");
  useEffect(() => { api<{ mode: SaaSMode }>("/config").then((value) => setMode(value.mode)); }, []);
  async function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault(); setPending(true); setError("");
    try {
      const session = await api<{ accessToken: string }>("/auth/register", {
        method: "POST", body: JSON.stringify(Object.fromEntries(new FormData(event.currentTarget))),
      });
      saveToken(session.accessToken); router.replace("/dashboard");
    } catch (err) { setError(err instanceof Error ? err.message : "注册失败"); }
    finally { setPending(false); }
  }
  return <AuthCard title="创建账号" subtitle={mode === "organization" ? "创建账号和你的第一个组织" : "创建你的个人工作空间"}>
    <form className="space-y-4" onSubmit={submit}>
      <Field label="姓名" name="displayName" />
      <Field label="邮箱" name="email" type="email" />
      <Field label="密码" name="password" type="password" placeholder="至少 10 个字符" />
      {mode === "organization" && <Field label="组织名称" name="workspaceName" />}
      <FormMessage error={error} />
      <SubmitButton pending={pending}>注册</SubmitButton>
    </form>
    <p className="mt-5 text-sm text-slate-500">已有账号？ <Link className="text-blue-700" href="/login">登录</Link></p>
  </AuthCard>;
}

