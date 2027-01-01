import type { Metadata } from "next";
import Link from "next/link";
import { notFound, redirect } from "next/navigation";

import { ResultSummary } from "@/components/quiz/ResultSummary";
import { ReviewList } from "@/components/quiz/ReviewList";
import { ApiError } from "@/lib/api/errors";
import type { Attempt, Progress, Review } from "@/lib/api/practice";
import { serverFetch } from "@/lib/api/server";

export const metadata: Metadata = { title: "Hasil latihan" };
export const instant = false;

export default async function ResultPage({ params }: PageProps<"/latihan/[attemptId]/hasil">) {
  const { attemptId } = await params;
  const path = `/attempts/${encodeURIComponent(attemptId)}`;
  const attempt = await serverFetch<Attempt>(path).catch((err: unknown) => {
    if (err instanceof ApiError && err.status === 404) notFound();
    throw err;
  });
  if (attempt.status !== "SUBMITTED") redirect(`/latihan/${attempt.id}`);

  const [review, progress] = await Promise.all([
    serverFetch<Review>(`${path}/review`),
    serverFetch<Progress>("/me/progress"),
  ]);
  const best = progress.subchapters.find((c) => c.subchapter_id === review.subchapter.id)?.best_score;

  return (
    <div className="min-w-0 space-y-6">
      <h1 className="text-3xl font-extrabold tracking-tight break-words text-primary-700">
        Hasil: {review.subchapter.title}
      </h1>
      <ResultSummary review={review} bestScore={best} />
      {review.subchapter.youtube_video_id && (
        <Link href={`/belajar/subbab/${review.subchapter.id}`} className="inline-flex min-h-11 items-center font-semibold underline">
          Tonton ulang video materi
        </Link>
      )}
      {review.answers_revealed && <ReviewList key={attempt.id} items={review.items} />}
    </div>
  );
}
