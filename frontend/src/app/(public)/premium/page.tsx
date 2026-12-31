import type { Metadata } from "next";
import Link from "next/link";
import { Suspense } from "react";

import { buttonClasses, Card, Spinner } from "@/components/ui";
import { getCurrentUser } from "@/lib/auth/session";
import { formatDate } from "@/lib/format";

export const metadata: Metadata = { title: "Premium" };

const CONTACT_URL = process.env.NEXT_PUBLIC_CONTACT_URL;

async function PremiumStatus() {
  const user = await getCurrentUser();
  const premium = user?.premium;
  return (
    <>
      <p className="text-lg font-semibold" data-testid="premium-status">
        {premium?.active && premium.ends_at
          ? `Premium aktif s.d. ${formatDate(premium.ends_at)}`
          : "Belum premium"}
      </p>
      <Link href={user ? "/belajar" : "/masuk"} className={buttonClasses("ghost")}>
        {user ? "Kembali belajar" : "Masuk"}
      </Link>
    </>
  );
}

export default function PremiumPage() {
  return (
    <div className="mx-auto w-full max-w-3xl space-y-6 px-4 py-12">
      <h1 className="text-3xl font-extrabold tracking-tight text-primary-700">Premium</h1>
      <Card className="space-y-3">
        <ul className="list-disc space-y-1 pl-6">
          <li>Membuka semua bab Premium.</li>
          <li>Ringkasan konsep dan video di bab Premium.</li>
          <li>Latihan soal dan pembahasan di bab Premium.</li>
        </ul>
        <Suspense fallback={<Spinner />}>
          <PremiumStatus />
        </Suspense>
        {CONTACT_URL && (
          <a
            href={CONTACT_URL}
            target="_blank"
            rel="noopener noreferrer"
            className={buttonClasses()}
          >
            Hubungi admin
          </a>
        )}
      </Card>
    </div>
  );
}
