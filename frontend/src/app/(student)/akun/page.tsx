import type { Metadata } from "next";

import { AccountForms } from "@/components/auth/AccountForms";
import { requireUser } from "@/lib/auth/session";

export const metadata: Metadata = { title: "Akun" };
export const instant = false;

export default async function AccountPage() {
  return (
    <div className="space-y-6">
      <h1 className="text-3xl font-extrabold tracking-tight text-primary-700">Akun</h1>
      <AccountForms user={await requireUser()} />
    </div>
  );
}
