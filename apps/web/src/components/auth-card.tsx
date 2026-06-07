export function AuthCard({ title, subtitle, children }: {
  title: string;
  subtitle: string;
  children: React.ReactNode;
}) {
  return (
    <main className="flex min-h-screen items-center justify-center px-5 py-12">
      <Card className="w-full max-w-md shadow-xl shadow-slate-200/50">
        <CardHeader>
          <div className="mb-3 inline-flex size-10 items-center justify-center rounded-lg bg-blue-600 text-white"><FaLayerGroup /></div>
          <h1 className="text-2xl font-bold">{title}</h1>
          <p className="mt-2 text-sm text-slate-500">{subtitle}</p>
        </CardHeader>
        <CardContent>{children}</CardContent>
      </Card>
    </main>
  );
}
import { FaLayerGroup } from "react-icons/fa6";
import { Card, CardContent, CardHeader } from "@/components/ui/card";

