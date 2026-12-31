import Link from "next/link";

import { Badge, Button, buttonClasses, Card } from "@/components/ui";

import { StatusBadge, type Chapter } from "./shared";

export function ChapterRow({
  chapter: ch,
  number,
  onMove,
  isLast,
  onPublish,
  onArchive,
  onRestore,
}: {
  chapter: Chapter;
  number: number;
  /** Tidak diisi jika urutan tidak bisa diubah (ada filter). */
  onMove?: (delta: number) => void;
  isLast: boolean;
  onPublish: () => void;
  onArchive: () => void;
  onRestore: () => void;
}) {
  const by = ch.question_counts.by_difficulty;
  return (
    <Card className="flex flex-wrap items-center justify-between gap-3 p-3">
      <div className="min-w-0">
        <p className="font-semibold break-words">
          {number}. {ch.title} <StatusBadge item={ch} /> {ch.is_premium && <Badge>Premium</Badge>}
        </p>
        <p className="text-sm text-slate-600">
          Soal terbit: Mudah {by.EASY} · Sedang {by.MEDIUM} · HOTS {by.HOTS}
        </p>
      </div>
      <div className="flex flex-wrap gap-2">
        {ch.archived_at ? (
          <Button onClick={onRestore}>Pulihkan</Button>
        ) : (
          <>
            {onMove && (
              <>
                <Button
                  variant="ghost"
                  aria-label={`Naikkan ${ch.title}`}
                  disabled={number === 1}
                  onClick={() => onMove(-1)}
                >
                  ▲
                </Button>
                <Button
                  variant="ghost"
                  aria-label={`Turunkan ${ch.title}`}
                  disabled={isLast}
                  onClick={() => onMove(1)}
                >
                  ▼
                </Button>
              </>
            )}
            <Link href={`/admin/bab/${ch.id}`} className={buttonClasses("secondary")}>
              Edit
            </Link>
            <Button variant="secondary" onClick={onPublish}>
              {ch.is_published ? "Batalkan terbit" : "Terbitkan"}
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
