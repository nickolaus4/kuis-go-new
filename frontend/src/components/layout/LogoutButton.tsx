"use client";

import { useState } from "react";

import { Button, type ButtonProps } from "@/components/ui";
import { apiFetch } from "@/lib/api/client";

/**
 * Keluar: hapus sesi di server lalu muat ulang penuh ke halaman login.
 * Navigasi penuh (bukan router.push) membersihkan cache router & state halaman yang
 * masih tersimpan di memori, sehingga tombol Back tidak menampilkan data lama.
 */
export function LogoutButton({
  redirectTo,
  ...rest
}: Omit<ButtonProps, "onClick" | "loading"> & { redirectTo: string }) {
  const [loading, setLoading] = useState(false);

  async function logout() {
    setLoading(true);
    try {
      await apiFetch<void>("/auth/logout", { method: "POST" });
    } catch {
      // Tetap arahkan ke login; cookie sesi sudah tidak dipakai lagi di sisi klien.
    }
    window.location.replace(redirectTo);
  }

  return (
    <Button variant="ghost" size="sm" {...rest} loading={loading} onClick={logout}>
      Keluar
    </Button>
  );
}
