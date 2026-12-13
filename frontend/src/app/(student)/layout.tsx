import type { ReactNode } from "react";

import { StudentShell } from "@/components/layout/StudentShell";
import { requireUser } from "@/lib/auth/session";

// Gerbang login ada di layout: tidak ada "kerangka statis" yang berguna untuk tamu, jadi
// segmen ini boleh menunggu server (lihat docs Next.js: blocking-prerender-dynamic → Allow blocking route).
export const instant = false;

export default async function StudentLayout({ children }: { children: ReactNode }) {
  const user = await requireUser();
  return <StudentShell user={user}>{children}</StudentShell>;
}
