import { redirect } from "next/navigation";

import { homeFor } from "@/lib/auth/navigation";
import { getCurrentUser } from "@/lib/auth/session";

/**
 * Pengguna yang sudah login diarahkan ke berandanya saat membuka halaman masuk/daftar.
 * Membaca sesi → harus dirender di dalam <Suspense>.
 */
export async function RedirectIfAuthenticated() {
  const user = await getCurrentUser();
  if (user) redirect(homeFor(user.role));
  return null;
}
