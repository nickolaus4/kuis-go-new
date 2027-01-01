import Link from "next/link";
import type { ReactNode } from "react";

import { Button, buttonClasses, Card } from "@/components/ui";

import { StatusBadge } from "./shared";

/** Baris daftar berurut untuk bab dan subbab. */
export function ChapterRow({
  item,
  number,
  editHref,
  badges,
  children,
  onMove,
  isFirst,
  isLast,
  onPublish,
  onArchive,
  onRestore,
}: {
  item: { title: string; is_published: boolean; archived_at: string | null };
  number: string;
  editHref: string;
  badges?: ReactNode;
  children: ReactNode;
  /** Tidak diisi jika urutan tidak bisa diubah (ada filter). */
  onMove?: (delta: number) => void;
  isFirst: boolean;
  isLast: boolean;
  onPublish: () => void;
  onArchive: () => void;
  onRestore: () => void;
}) {
  return (
    <Card className="flex flex-wrap items-center justify-between gap-3 p-3">
      <div className="min-w-0">
        <p className="font-semibold break-words">
          {number} {item.title} <StatusBadge item={item} /> {badges}
        </p>
        <p className="text-sm text-slate-600">{children}</p>
      </div>
      <div className="flex flex-wrap gap-2">
        {item.archived_at ? (
          <Button onClick={onRestore}>Pulihkan</Button>
        ) : (
          <>
            {onMove && (
              <>
                <Button variant="ghost" aria-label={`Naikkan ${item.title}`} disabled={isFirst} onClick={() => onMove(-1)}>
                  ▲
                </Button>
                <Button variant="ghost" aria-label={`Turunkan ${item.title}`} disabled={isLast} onClick={() => onMove(1)}>
                  ▼
                </Button>
              </>
            )}
            <Link href={editHref} className={buttonClasses("secondary")}>
              Edit
            </Link>
            <Button variant="secondary" onClick={onPublish}>
              {item.is_published ? "Batalkan terbit" : "Terbitkan"}
            </Button>
            <Button variant="ghost" onClick={onArchive}>
              Arsipkan
            </Button>
          </>
        )}
      </div>
    </Card>
  );
}
