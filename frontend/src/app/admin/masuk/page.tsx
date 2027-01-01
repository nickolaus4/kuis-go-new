import type { Metadata } from "next";
import Link from "next/link";
import { Suspense } from "react";

import { AuthCard } from "@/components/auth/AuthCard";
import { LoginForm } from "@/components/auth/LoginForm";
import { RedirectIfAuthenticated } from "@/components/auth/RedirectIfAuthenticated";
import { Logo } from "@/components/layout/Logo";

export const metadata: Metadata = { title: "Masuk admin" };

export default function AdminLoginPage() {
  return (
    <div className="flex min-h-full flex-1 flex-col">
      <header className="border-b-4 border-gold-500 bg-brand-navy">
        <div className="mx-auto flex h-16 w-full max-w-6xl items-center justify-between px-4">
          <Logo />
          <Link href="/" className="inline-flex min-h-11 items-center text-sm font-semibold text-white hover:underline">
            Ke halaman depan
          </Link>
        </div>
      </header>
      <AuthCard title="Masuk panel admin" intro="Khusus pengelola konten dan sistem.">
        <Suspense fallback={null}>
          <RedirectIfAuthenticated />
        </Suspense>
        <Suspense fallback={null}>
          <LoginForm portal="admin" />
        </Suspense>
      </AuthCard>
    </div>
  );
}
