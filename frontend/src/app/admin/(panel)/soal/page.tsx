import type { Metadata } from "next";
import { Suspense } from "react";

import { QuestionList } from "@/components/admin/QuestionList";
import { Spinner } from "@/components/ui";

export const metadata: Metadata = { title: "Soal" };

export default function Page() {
  return (
    <Suspense fallback={<Spinner />}>
      <QuestionList />
    </Suspense>
  );
}
