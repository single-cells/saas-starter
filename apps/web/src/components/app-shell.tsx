"use client";

import Link from "next/link";
import { usePathname, useRouter } from "next/navigation";
import { useEffect, useState } from "react";
import { CreditCard, LayoutDashboard, Settings, UserRound, UsersRound } from "lucide-react";
import { FaLayerGroup } from "react-icons/fa6";
import { api, saveToken, SaaSMode, signOut, token } from "@/lib/api";

type Config = { mode: SaaSMode; features: { members: boolean; workspaceSwitcher: boolean } };
type Workspace = { id: string; name: string; role: string };

export function AppShell({ children }: { children: React.ReactNode }) {
  const pathname = usePathname();
  const router = useRouter();
  const [config, setConfig] = useState<Config | null>(null);
  const [workspaces, setWorkspaces] = useState<Workspace[]>([]);

  useEffect(() => {
    if (!token()) {
      router.replace(`/login?next=${encodeURIComponent(pathname)}`);
      return;
    }
    api<Config>("/config").then(setConfig).catch(() => setConfig({
      mode: "individual", features: { members: false, workspaceSwitcher: false },
    }));
    api<{ items: Workspace[] }>("/workspaces").then((value) => setWorkspaces(value.items)).catch(() => undefined);
  }, [pathname, router]);

  if (!config) return <main className="p-8 text-slate-500">加载中...</main>;

  const links = [
    { href: "/dashboard", label: "工作台", icon: LayoutDashboard },
    ...(config.features.members ? [{ href: "/members", label: "成员", icon: UsersRound }] : []),
    ...(config.mode === "organization" ? [{ href: "/settings/organization", label: "组织设置", icon: Settings }] : []),
    { href: "/settings/billing", label: "订阅与支付", icon: CreditCard },
    { href: "/settings/profile", label: "个人设置", icon: UserRound },
  ];

  return (
    <div className="min-h-screen lg:grid lg:grid-cols-[240px_1fr]">
      <aside className="border-b border-slate-200 bg-slate-950 p-5 text-white lg:min-h-screen lg:border-b-0">
        <Link href="/dashboard" className="mb-8 flex items-center gap-2 text-xl font-black"><FaLayerGroup /> SaaS Starter</Link>
        {config.features.workspaceSwitcher && workspaces.length > 0 && (
          <select className="mb-6 w-full rounded-lg border border-slate-700 bg-slate-900 p-2 text-sm"
            defaultValue=""
            onChange={async (event) => {
              if (!event.target.value) return;
              const session = await api<{ accessToken: string }>(`/workspaces/${event.target.value}/select`, { method: "POST" });
              saveToken(session.accessToken);
              window.location.assign("/dashboard");
            }}>
            <option value="" disabled>切换工作空间</option>
            {workspaces.map((workspace) => <option key={workspace.id} value={workspace.id}>{workspace.name}</option>)}
          </select>
        )}
        <nav className="flex gap-2 overflow-x-auto lg:flex-col">
          {links.map((item) => (
            <Link key={item.href} href={item.href}
              className={`rounded-lg px-3 py-2 text-sm ${pathname === item.href ? "bg-blue-600" : "text-slate-300 hover:bg-slate-800"}`}>
              <item.icon className="size-4" /> {item.label}
            </Link>
          ))}
        </nav>
        <button className="mt-8 text-sm text-slate-400 hover:text-white" onClick={async () => {
          await signOut(); router.replace("/login");
        }}>退出登录</button>
      </aside>
      <main className="p-5 md:p-8 lg:p-10">{children}</main>
    </div>
  );
}
