import Link from "next/link";
export default function NotFound() {
  return <main className="flex min-h-screen items-center justify-center p-5"><section className="text-center"><p className="text-6xl font-black text-blue-600">404</p><h1 className="mt-4 text-2xl font-bold">页面不存在</h1><Link className="btn btn-primary mt-6" href="/dashboard">返回工作台</Link></section></main>;
}

