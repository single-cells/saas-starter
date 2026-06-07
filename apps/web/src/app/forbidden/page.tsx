import Link from "next/link";
export default function ForbiddenPage() {
  return <main className="flex min-h-screen items-center justify-center p-5"><section className="text-center"><p className="text-6xl font-black text-amber-500">403</p><h1 className="mt-4 text-2xl font-bold">无权访问</h1><Link className="btn btn-primary mt-6" href="/dashboard">返回工作台</Link></section></main>;
}
