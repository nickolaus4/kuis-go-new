import type { Metadata } from "next";
import { Suspense } from "react";

import { AuthCard } from "@/components/auth/AuthCard";
import { RedirectIfAuthenticated } from "@/components/auth/RedirectIfAuthenticated";
import { RegisterForm } from "@/components/auth/RegisterForm";

export const metadata: Metadata = { title: "Daftar" };

export default function RegisterPage() {
  return (
    <AuthCard title="Buat akun" intro="Gratis. Pilih kelasmu agar latihan yang muncul sesuai.">
      <Suspense fallback={null}>
        <RedirectIfAuthenticated />
      </Suspense>
      <RegisterForm />
    </AuthCard>
  );
}
