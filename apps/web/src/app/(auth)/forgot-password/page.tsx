"use client";

import { FormEvent, useState } from "react";
import { AuthCard } from "@/components/auth-card";
import { Field, FormMessage, SubmitButton } from "@/components/form";
import { api } from "@/lib/api";

export default function ForgotPasswordPage() {
  const [pending, setPending] = useState(false);
  const [message, setMessage] = useState("");
  async function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault(); setPending(true);
    const email = new FormData(event.currentTarget).get("email");
    await api("/auth/forgot-password", { method: "POST", body: JSON.stringify({ email }) }).catch(() => undefined);
    setMessage("如果账号存在，我们会发送重置邮件。"); setPending(false);
  }
  return <AuthCard title="重置密码" subtitle="输入注册邮箱获取重置链接">
    <form className="space-y-4" onSubmit={submit}>
      <Field label="邮箱" name="email" type="email" />
      <FormMessage success={message} />
      <SubmitButton pending={pending}>发送重置邮件</SubmitButton>
    </form>
  </AuthCard>;
}

