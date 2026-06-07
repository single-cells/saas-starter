"use client";

import { use, useState } from "react";
import Link from "next/link";
import { api, token as accessToken } from "@/lib/api";

export default function AcceptInvitePage({ params }: { params: Promise<{ token: string }> }) {
  const { token } = use(params);
  const [message, setMessage] = useState("");
  const [error, setError] = useState("");
  async function accept() {
    try { await api(`/invitations/${token}/accept`, { method: "POST" }); setMessage("邀请已接受，可以进入工作台。"); }
    catch (err) { setError(err instanceof Error ? err.message : "无法接受邀请"); }
  }
  return <main className="flex min-h-screen items-center justify-center p-5"><section className="card max-w-md text-center"><h1 className="text-2xl font-bold">加入工作空间</h1><p className="my-5 text-slate-500">{message || error || "确认后你将加入邀请对应的组织。"}</p>
    {accessToken() ? <button className="btn btn-primary" onClick={accept}>接受邀请</button> : <Link className="btn btn-primary" href={`/login?next=/invite/${token}`}>登录后接受</Link>}
    {message && <Link className="btn btn-secondary ml-3" href="/dashboard">进入工作台</Link>}</section></main>;
}

