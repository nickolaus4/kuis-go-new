"use client";

import { useState } from "react";

import {
  Alert,
  Badge,
  Button,
  Card,
  ConfirmDialog,
  FormField,
  Input,
  Select,
} from "@/components/ui";
import { apiFetch } from "@/lib/api/client";
import { formatDate } from "@/lib/format";

import { errorMessage } from "./shared";

export type Grant = {
  id: string;
  starts_at: string;
  ends_at: string;
  note: string;
  revoked_at: string | null;
};

export function PremiumSection({
  path,
  grants,
  reload,
}: {
  path: string;
  grants: Grant[];
  reload: () => void;
}) {
  const [months, setMonths] = useState(1);
  const [note, setNote] = useState("");
  const [revoke, setRevoke] = useState<string>();
  const [busy, setBusy] = useState(false);
  const [failure, setFailure] = useState<string>();
  // Waktu saat halaman dibuka; cukup untuk label status.
  const [now] = useState(() => Date.now());

  const live = grants.filter((g) => !g.revoked_at && Date.parse(g.ends_at) > now);
  const endsAt = live.map((g) => g.ends_at).sort((a, b) => Date.parse(b) - Date.parse(a))[0];

  async function run(url: string, method: "POST" | "DELETE", body?: object) {
    setBusy(true);
    setFailure(undefined);
    try {
      await apiFetch(url, { method, body });
      setNote("");
      reload();
    } catch (err) {
      setFailure(errorMessage(err));
    }
    setBusy(false);
    setRevoke(undefined);
  }

  return (
    <Card className="space-y-4">
      <h2 className="text-xl font-bold">Premium</h2>
      <p>{endsAt ? `Premium aktif s.d. ${formatDate(endsAt)}` : "Belum premium"}</p>
      {failure && <Alert tone="error">{failure}</Alert>}
      <form
        className="space-y-3"
        onSubmit={(e) => {
          e.preventDefault();
          void run(`${path}/premium`, "POST", { months, note });
        }}
      >
        <FormField label="Durasi">
          <Select value={months} onChange={(e) => setMonths(Number(e.target.value))}>
            {[1, 3, 6, 12].map((m) => (
              <option key={m} value={m}>
                {m} bulan
              </option>
            ))}
          </Select>
        </FormField>
        <FormField label="Catatan pembayaran">
          <Input value={note} maxLength={500} onChange={(e) => setNote(e.target.value)} />
        </FormField>
        <Button type="submit" loading={busy}>
          Aktifkan Premium
        </Button>
      </form>

      {grants.length > 0 && (
        <ul aria-label="Riwayat premium" className="divide-y divide-slate-200">
          {grants.map((g) => (
            <li key={g.id} className="flex flex-wrap items-center justify-between gap-2 py-2">
              <span className="min-w-0 break-words">
                {formatDate(g.starts_at)} – {formatDate(g.ends_at)}
                {g.note && ` · ${g.note}`}
              </span>
              {g.revoked_at ? (
                <Badge tone="danger">Dicabut</Badge>
              ) : Date.parse(g.ends_at) <= now ? (
                <Badge>Berakhir</Badge>
              ) : (
                <Button variant="secondary" onClick={() => setRevoke(g.id)}>
                  Cabut
                </Button>
              )}
            </li>
          ))}
        </ul>
      )}

      <ConfirmDialog
        open={revoke !== undefined}
        title="Cabut premium?"
        description="Akses dari grant ini langsung berakhir."
        confirmLabel="Ya, cabut"
        tone="danger"
        loading={busy}
        onCancel={() => setRevoke(undefined)}
        onConfirm={() => run(`${path}/premium/${revoke}`, "DELETE")}
      />
    </Card>
  );
}
