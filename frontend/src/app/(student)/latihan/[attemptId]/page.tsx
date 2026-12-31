import type { Metadata } from "next";
import { notFound, redirect } from "next/navigation";

import { QuizPlayer } from "@/components/quiz/QuizPlayer";
import { ApiError } from "@/lib/api/errors";
import type { Attempt } from "@/lib/api/practice";
import { serverFetch } from "@/lib/api/server";

export const metadata: Metadata = { title: "Latihan" };
export const instant = false;

export default async function PracticePage({ params }: PageProps<"/latihan/[attemptId]">) {
  const { attemptId } = await params;
  const attempt = await serverFetch<Attempt>(`/attempts/${encodeURIComponent(attemptId)}`).catch(
    (err: unknown) => {
      if (err instanceof ApiError && err.status === 404) notFound();
      throw err;
    },
  );
  if (attempt.status === "SUBMITTED") redirect(`/latihan/${attempt.id}/hasil`);
  return <QuizPlayer key={attempt.id} attempt={attempt} />;
}
