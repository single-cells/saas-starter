"use client";
export default function ErrorPage({ reset }: { error: Error & { digest?: string }; reset: () => void }) {
  return <main className="flex min-h-screen items-center justify-center p-5"><section className="card text-center"><h1 className="text-2xl font-bold">页面加载失败</h1><p className="my-4 text-slate-500">请重试，若问题持续请联系管理员。</p><button className="btn btn-primary" onClick={reset}>重试</button></section></main>;
}

