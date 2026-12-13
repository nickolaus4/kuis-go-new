import type { ReactNode } from "react";

import { AdminShell } from "@/components/layout/AdminShell";
import { requireAdmin } from "@/lib/auth/session";

// Gerbang admin di layout (tamu → /admin/masuk, siswa → /belajar). Lihat (student)/layout.tsx.
export const instant = false;

export default async function AdminPanelLayout({ children }: { children: ReactNode }) {
  const user = await requireAdmin();
  return <AdminShell user={user}>{children}</AdminShell>;
}
