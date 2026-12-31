import { formatDateTime } from "@/lib/format";

export type History = {
  progress: {
    chapter_id: string;
    chapter_title: string;
    grade_id: number;
    best_score: number;
    last_score: number;
    accuracy_pct: number;
    attempts_count: number;
  }[];
  attempts: {
    id: string;
    chapter_title: string;
    score: number;
    correct_count: number;
    total_questions: number;
    completed_at: string;
  }[];
};

export function StudentHistory({ progress, attempts }: History) {
  return (
    <>
      <section className="space-y-2">
        <h2 className="text-xl font-bold">Progres</h2>
        {progress.length === 0 ? (
          <p className="text-slate-600">Belum ada progres.</p>
        ) : (
          <div className="overflow-x-auto" tabIndex={0} role="region" aria-label="Tabel progres">
            <table className="w-full text-left text-sm">
              <thead>
                <tr>
                  {["Bab", "Terbaik", "Terakhir", "Akurasi", "Latihan"].map((h) => (
                    <th key={h} className="p-2">
                      {h}
                    </th>
                  ))}
                </tr>
              </thead>
              <tbody>
                {progress.map((p) => (
                  <tr key={p.chapter_id} className="border-t border-slate-200">
                    <td className="p-2">
                      Kelas {p.grade_id} · {p.chapter_title}
                    </td>
                    <td className="p-2">{p.best_score}</td>
                    <td className="p-2">{p.last_score}</td>
                    <td className="p-2">{p.accuracy_pct}%</td>
                    <td className="p-2">{p.attempts_count}</td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        )}
      </section>

      <section className="space-y-2">
        <h2 className="text-xl font-bold">Riwayat latihan</h2>
        {attempts.length === 0 && <p className="text-slate-600">Belum ada latihan.</p>}
        <ul className="space-y-1 text-sm">
          {attempts.map((a) => (
            <li key={a.id} className="break-words">
              {formatDateTime(a.completed_at)} · {a.chapter_title} · skor {a.score} (
              {a.correct_count}/{a.total_questions})
            </li>
          ))}
        </ul>
      </section>
    </>
  );
}
