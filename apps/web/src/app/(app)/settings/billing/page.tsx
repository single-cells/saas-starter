"use client";

import { useEffect, useState } from "react";
import { CheckCircle2, CreditCard } from "lucide-react";
import { api } from "@/lib/api";
import { Button } from "@/components/ui/button";
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from "@/components/ui/card";

type Billing = {
  account: { planCode: string; status: string };
  provider: string;
  transactions: Array<{ id: string; planCode: string; amountCents: number; status: string; createdAt: string }>;
};

export default function BillingPage() {
  const [data, setData] = useState<Billing | null>(null);
  const [pending, setPending] = useState(false);
  const [message, setMessage] = useState("");

  async function load() {
    setData(await api<Billing>("/billing"));
  }
  useEffect(() => {
    api<Billing>("/billing").then(setData);
  }, []);

  async function checkout() {
    setPending(true); setMessage("");
    const result = await api<{ transactionId: string }>("/billing/checkout", {
      method: "POST",
      body: JSON.stringify({ planCode: "pro", returnUrl: window.location.href }),
    });
    await api(`/billing/mock/${result.transactionId}/complete`, { method: "POST" });
    setMessage("模拟支付成功，专业版已激活。");
    await load();
    setPending(false);
  }

  return <div className="max-w-4xl">
    <h1 className="text-3xl font-bold">订阅与支付</h1>
    <p className="mt-2 text-slate-500">当前使用可替换的支付 Provider，首版由 Mock Provider 模拟支付结果。</p>
    {message && <p className="mt-5 rounded-lg bg-green-50 p-4 text-green-700">{message}</p>}
    <div className="mt-8 grid gap-5 md:grid-cols-2">
      <Card><CardHeader><CardTitle>当前套餐</CardTitle><CardDescription>支付主体绑定当前 Workspace</CardDescription></CardHeader>
        <CardContent><div className="flex items-center gap-3"><CheckCircle2 className="text-green-600" /><strong className="text-xl uppercase">{data?.account.planCode ?? "加载中"}</strong></div></CardContent></Card>
      <Card><CardHeader><CardTitle>专业版</CardTitle><CardDescription>¥99 / 模拟周期</CardDescription></CardHeader>
        <CardContent className="space-y-4"><ul className="space-y-2 text-sm text-slate-600"><li>完整成员管理</li><li>更高使用额度</li><li>优先支持</li></ul>
          <Button onClick={checkout} disabled={pending || data?.account.planCode === "pro"}><CreditCard className="size-4" />{pending ? "模拟支付中..." : data?.account.planCode === "pro" ? "已开通" : "模拟支付并开通"}</Button>
        </CardContent></Card>
    </div>
    <Card className="mt-5"><CardHeader><CardTitle>交易记录</CardTitle><CardDescription>Provider：{data?.provider ?? "-"}</CardDescription></CardHeader>
      <CardContent>{data?.transactions.length ? <div className="space-y-3">{data.transactions.map((item) => <div key={item.id} className="flex justify-between border-b pb-3 text-sm"><span>{item.planCode.toUpperCase()} · ¥{(item.amountCents / 100).toFixed(2)}</span><span>{item.status}</span></div>)}</div> : <p className="text-sm text-slate-500">暂无交易。</p>}</CardContent>
    </Card>
  </div>;
}
