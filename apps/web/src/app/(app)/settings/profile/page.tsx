"use client";

import { FormEvent, useEffect, useState } from "react";
import Link from "next/link";
import { Field, FormMessage, SubmitButton } from "@/components/form";
import { api } from "@/lib/api";

export default function ProfilePage() {
  const [me, setMe] = useState<{ displayName: string; email: string } | null>(null);
  const [pending, setPending] = useState(false);
  const [message, setMessage] = useState("");
  useEffect(() => { api<typeof me>("/me").then(setMe); }, []);
  async function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault(); setPending(true);
    const displayName = new FormData(event.currentTarget).get("displayName");
    await api("/me", { method: "PATCH", body: JSON.stringify({ displayName }) });
    setMessage("个人资料已更新。"); setPending(false);
  }
  return <div className="max-w-xl"><h1 className="text-3xl font-bold">个人设置</h1>
    <form className="card mt-8 space-y-4" onSubmit={submit}>
      <Field label="姓名" name="displayName" placeholder={me?.displayName} />
      <label className="block space-y-2 text-sm font-semibold"><span>邮箱</span><input className="field bg-slate-50" value={me?.email ?? ""} disabled /></label>
      <FormMessage success={message} /><SubmitButton pending={pending}>保存</SubmitButton>
    </form>
    <section className="card mt-5"><h2 className="font-bold">订阅</h2><p className="mt-2 text-sm text-slate-500">套餐和交易记录按当前 Workspace 管理。</p><Link className="mt-3 inline-block text-sm font-semibold text-blue-700" href="/settings/billing">管理订阅与支付</Link></section>
  </div>;
}
