"use client";

import { Button } from "@/components/ui";
import { cn } from "@/lib/cn";

export function QuestionNav({
  answered,
  index,
  onChange,
}: {
  /** Satu entri per soal, urut: sudah dijawab atau belum. */
  answered: boolean[];
  index: number;
  onChange: (index: number) => void;
}) {
  return (
    <>
      <div className="flex justify-between gap-3">
        <Button variant="secondary" disabled={index === 0} onClick={() => onChange(index - 1)}>
          Sebelumnya
        </Button>
        <Button
          variant="secondary"
          disabled={index === answered.length - 1}
          onClick={() => onChange(index + 1)}
        >
          Berikutnya
        </Button>
      </div>
      <details open>
        <summary className="cursor-pointer py-2.5 font-semibold">Nomor soal</summary>
        <nav aria-label="Nomor soal" className="mt-2 flex flex-wrap gap-2 p-1">
          {answered.map((done, i) => (
            <button
              key={i}
              type="button"
              aria-label={`Soal ${i + 1}${done ? ", terjawab" : ""}`}
              aria-current={i === index ? "step" : undefined}
              onClick={() => onChange(i)}
              className={cn(
                "size-11 rounded-btn border border-primary-600 bg-card font-semibold",
                done && "bg-primary-600 text-white",
                i === index && "ring-2 ring-primary-800 ring-offset-2",
              )}
            >
              {i + 1}
            </button>
          ))}
        </nav>
      </details>
    </>
  );
}
