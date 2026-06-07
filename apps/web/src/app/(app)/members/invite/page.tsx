"use client";

import { FormEvent, useState } from "react";
import { Field, FormMessage, SubmitButton } from "@/components/form";
import { api } from "@/lib/api";

export default function InvitePage() {
  const [pending, setPending] = useState(false);
  const [error, setError] = useState("");
  const [link, setLink] = useState("");
  async function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault(); setPending(true); setError("");
    try {
      const result = await api<{ token: string }>("/invitations", { method: "POST", body: JSON.stringify(Object.fromEntries(new FormData(event.currentTarget))) });
      setLink(`${window.location.origin}/invite/${result.token}`);
    } catch (err) { setError(err instanceof Error ? err.message : "邀请失败"); }
    finally { setPending(false); }
  }
  return <div className="max-w-xl"><h1 className="text-3xl font-bold">邀请成员</h1><p className="mt-2 text-slate-500">邀请链接有效期为 7 天。</p>
    <form className="card mt-8 space-y-4" onSubmit={submit}>
      <Field label="成员邮箱" name="email" type="email" />
      <label className="block space-y-2 text-sm font-semibold"><span>角色</span><select className="field" name="role"><option value="member">普通成员</option><option value="admin">管理员</option></select></label>
      <FormMessage error={error} success={link ? `邀请已创建：${link}` : undefined} />
      <SubmitButton pending={pending}>创建邀请</SubmitButton>
    </form>
  </div>;
}

