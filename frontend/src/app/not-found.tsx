import Link from "next/link";

import { buttonClasses } from "@/components/ui";

export default function NotFound() {
  return (
    <main className="flex flex-1 items-center justify-center bg-graph-paper px-4 py-16">
      <div className="max-w-md text-center">
        <p className="text-6xl font-extrabold text-primary-600">404</p>
        <h1 className="mt-3 text-2xl font-bold text-slate-900">Halaman tidak ditemukan</h1>
        <p className="mt-2 text-slate-700">
          Alamatnya mungkin salah ketik, atau halaman ini sudah dipindahkan.
        </p>
        <Link href="/" className={buttonClasses("primary", "md", "mt-6")}>
          Ke halaman depan
        </Link>
      </div>
    </main>
  );
}
