"use client";

import Link from "next/link";
import { useState } from "react";
import { useRouter } from "next/navigation";
import { useForm } from "react-hook-form";
import { zodResolver } from "@hookform/resolvers/zod";
import { z } from "zod";
import { LogIn } from "lucide-react";
import { AuthCard } from "@/components/auth-card";
import { FormMessage } from "@/components/form";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { api, saveToken } from "@/lib/api";

const loginSchema = z.object({
  email: z.email("请输入有效邮箱"),
  password: z.string().min(10, "密码至少 10 个字符"),
});
type LoginValues = z.infer<typeof loginSchema>;

export default function LoginPage() {
  const router = useRouter();
  const [error, setError] = useState("");
  const form = useForm<LoginValues>({ resolver: zodResolver(loginSchema) });
  async function submit(values: LoginValues) {
    setError("");
    try {
      const session = await api<{ accessToken: string }>("/auth/login", {
        method: "POST", body: JSON.stringify(values),
      });
      saveToken(session.accessToken);
      const next = new URLSearchParams(window.location.search).get("next");
      router.replace(next ?? "/dashboard");
    } catch (err) { setError(err instanceof Error ? err.message : "登录失败"); }
  }
  return <AuthCard title="欢迎回来" subtitle="登录后进入你的工作空间">
    <form className="space-y-4" onSubmit={form.handleSubmit(submit)}>
      <div className="space-y-2"><Label htmlFor="email">邮箱</Label><Input id="email" type="email" {...form.register("email")} />{form.formState.errors.email && <p className="text-sm text-red-600">{form.formState.errors.email.message}</p>}</div>
      <div className="space-y-2"><Label htmlFor="password">密码</Label><Input id="password" type="password" {...form.register("password")} />{form.formState.errors.password && <p className="text-sm text-red-600">{form.formState.errors.password.message}</p>}</div>
      <FormMessage error={error} />
      <Button className="w-full" disabled={form.formState.isSubmitting}><LogIn className="size-4" />{form.formState.isSubmitting ? "处理中..." : "登录"}</Button>
    </form>
    <div className="mt-5 flex justify-between text-sm text-blue-700">
      <Link href="/register">创建账号</Link><Link href="/forgot-password">忘记密码</Link>
    </div>
  </AuthCard>;
}
