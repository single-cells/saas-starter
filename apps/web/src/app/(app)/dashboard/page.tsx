"use client";

import { useEffect, useState } from "react";
import { api } from "@/lib/api";

type Dashboard = { workspaceName: string; plan: string; memberCount: number; mode: string };

export default function DashboardPage() {
  const [data, setData] = useState<Dashboard | null>(null);
  useEffect(() => { api<Dashboard>("/dashboard").then(setData); }, []);
  return <>
    <h1 className="text-3xl font-bold">工作台</h1>
    <p className="mt-2 text-slate-500">查看当前工作空间的基础状态。</p>
    <div className="mt-8 grid gap-4 md:grid-cols-3">
      <section className="card"><p className="text-sm text-slate-500">工作空间</p><p className="mt-2 text-xl font-bold">{data?.workspaceName ?? "加载中"}</p></section>
      <section className="card"><p className="text-sm text-slate-500">当前套餐</p><p className="mt-2 text-xl font-bold uppercase">{data?.plan ?? "-"}</p></section>
      <section className="card"><p className="text-sm text-slate-500">{data?.mode === "organization" ? "成员数量" : "订阅主体"}</p><p className="mt-2 text-xl font-bold">{data?.mode === "organization" ? data.memberCount : "个人用户"}</p></section>
    </div>
  </>;
}

