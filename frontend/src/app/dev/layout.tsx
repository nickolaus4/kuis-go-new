import { notFound } from "next/navigation";
import type { ReactNode } from "react";

// Halaman /dev/* hanya untuk development (galeri komponen, status sistem).
export default function DevLayout({ children }: { children: ReactNode }) {
  if (process.env.NODE_ENV === "production") notFound();
  return <div className="mx-auto w-full max-w-5xl flex-1 px-4 py-10">{children}</div>;
}
