import type { Metadata } from "next";
import { Suspense } from "react";

import { ChapterForm } from "@/components/admin/ChapterForm";
import { Fresh } from "@/components/admin/shared";
import { Spinner } from "@/components/ui";

export const metadata: Metadata = { title: "Tambah bab" };

async function Form({
  searchParams,
}: {
  searchParams: PageProps<"/admin/bab/baru">["searchParams"];
}) {
  const grade = Number((await searchParams).kelas) || 7;
  return <ChapterForm grade={grade} />;
}

export default function Page({ searchParams }: PageProps<"/admin/bab/baru">) {
  return (
    <div className="space-y-4">
      <h1 className="text-2xl font-extrabold text-primary-700">Tambah bab</h1>
      <Suspense fallback={<Spinner />}>
        <Fresh>
          <Form searchParams={searchParams} />
        </Fresh>
      </Suspense>
    </div>
  );
}
