"use client";

export function Field({ label, name, type = "text", placeholder, required = true }: {
  label: string; name: string; type?: string; placeholder?: string; required?: boolean;
}) {
  return (
    <label className="block space-y-2 text-sm font-semibold">
      <span>{label}</span>
      <input className="field" name={name} type={type} placeholder={placeholder} required={required} />
    </label>
  );
}

export function SubmitButton({ children, pending }: { children: React.ReactNode; pending: boolean }) {
  return <button className="btn btn-primary w-full" disabled={pending}>{pending ? "处理中..." : children}</button>;
}

export function FormMessage({ error, success }: { error?: string; success?: string }) {
  if (!error && !success) return null;
  return <p className={`rounded-lg p-3 text-sm ${error ? "bg-red-50 text-red-700" : "bg-green-50 text-green-700"}`}>{error ?? success}</p>;
}

