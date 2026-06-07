"use client";

import { FormEvent, useState } from "react";
import { Field, FormMessage, SubmitButton } from "@/components/form";
import { api } from "@/lib/api";

export default function OrganizationSettingsPage() {
  const [pending, setPending] = useState(false);
  const [message, setMessage] = useState("");
  const [error, setError] = useState("");
  async function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault(); setPending(true); setMessage(""); setError("");
    const name = new FormData(event.currentTarget).get("name");
    try { await api("/workspaces/current", { method: "PATCH", body: JSON.stringify({ name }) }); setMessage("组织设置已更新。"); }
    catch (err) { setError(err instanceof Error ? err.message : "更新失败"); }
    finally { setPending(false); }
  }
  return <div className="max-w-xl"><h1 className="text-3xl font-bold">组织设置</h1>
    <form className="card mt-8 space-y-4" onSubmit={submit}><Field label="组织名称" name="name" /><FormMessage error={error} success={message} /><SubmitButton pending={pending}>保存</SubmitButton></form>
  </div>;
}

