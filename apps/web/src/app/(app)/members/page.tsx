"use client";

import Link from "next/link";
import { useEffect, useState } from "react";
import { api } from "@/lib/api";

type Member = { id: string; displayName: string; email: string; role: string; active: boolean };

export default function MembersPage() {
  const [members, setMembers] = useState<Member[]>([]);
  const [error, setError] = useState("");
  useEffect(() => { api<{ items: Member[] }>("/members").then((x) => setMembers(x.items)).catch((e) => setError(e.message)); }, []);
  return <>
    <div className="flex items-center justify-between"><div><h1 className="text-3xl font-bold">成员</h1><p className="mt-2 text-slate-500">管理当前组织的成员与角色。</p></div><Link className="btn btn-primary" href="/members/invite">邀请成员</Link></div>
    {error && <p className="mt-6 rounded-lg bg-red-50 p-4 text-red-700">{error}</p>}
    <div className="card mt-8 overflow-x-auto p-0">
      <table className="w-full text-left text-sm"><thead className="border-b bg-slate-50"><tr><th className="p-4">成员</th><th className="p-4">角色</th><th className="p-4">状态</th></tr></thead>
        <tbody>{members.map((member) => <tr key={member.id} className="border-b last:border-0"><td className="p-4"><strong>{member.displayName}</strong><div className="text-slate-500">{member.email}</div></td><td className="p-4 capitalize">{member.role}</td><td className="p-4">{member.active ? "正常" : "停用"}</td></tr>)}</tbody>
      </table>
    </div>
  </>;
}

