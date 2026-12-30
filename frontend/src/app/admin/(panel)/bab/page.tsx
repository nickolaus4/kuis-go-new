import type { Metadata } from "next";
import { Suspense } from "react";

import { ChapterList } from "@/components/admin/ChapterList";
import { Spinner } from "@/components/ui";

export const metadata: Metadata = { title: "Bab" };

export default function Page() {
  return (
    <Suspense fallback={<Spinner />}>
      <ChapterList />
    </Suspense>
  );
}
