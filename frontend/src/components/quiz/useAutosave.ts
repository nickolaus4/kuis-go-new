import { useCallback, useRef, useState } from "react";

import { apiFetch } from "@/lib/api/client";
import type { Attempt } from "@/lib/api/practice";

export type SaveState = "saving" | "saved" | "failed";

const sleep = (ms: number) => new Promise((r) => setTimeout(r, ms));

/** Simpan otomatis per soal, berurutan agar pilihan terakhir yang menang. Retry 3x dengan backoff. */
export function useAutosave({ id, questions }: Attempt) {
  const [answers, setAnswers] = useState<Record<string, string>>(() =>
    Object.fromEntries(
      questions.flatMap((q) => (q.selected_option_id ? [[q.id, q.selected_option_id]] : [])),
    ),
  );
  const [saves, setSaves] = useState<Record<string, SaveState>>({});
  const queue = useRef<Record<string, Promise<boolean>>>({});

  const save = useCallback(
    (questionId: string, optionId: string) => {
      setAnswers((a) => ({ ...a, [questionId]: optionId }));
      setSaves((s) => ({ ...s, [questionId]: "saving" }));
      const previous = queue.current[questionId] ?? Promise.resolve(true);
      const next: Promise<boolean> = previous.then(async () => {
        let ok = false;
        for (let retry = 0; retry <= 3 && !ok; retry++) {
          if (retry) await sleep(500 * 2 ** (retry - 1));
          ok = await apiFetch(`/attempts/${id}/answers/${questionId}`, {
            method: "PUT",
            body: { selected_option_id: optionId },
          }).then(
            () => true,
            () => false,
          );
        }
        if (queue.current[questionId] === next)
          setSaves((s) => ({ ...s, [questionId]: ok ? "saved" : "failed" }));
        return ok;
      });
      queue.current[questionId] = next;
    },
    [id],
  );

  /** Tunggu antrean; false bila ada jawaban yang gagal tersimpan. */
  const flush = useCallback(
    async () => !(await Promise.all(Object.values(queue.current))).includes(false),
    [],
  );

  return { answers, saves, save, flush };
}
