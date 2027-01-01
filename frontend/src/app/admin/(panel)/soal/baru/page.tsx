import type { Metadata } from "next";
import { Suspense } from "react";

import { QuestionForm } from "@/components/admin/QuestionForm";
import { Fresh } from "@/components/admin/shared";
import { Spinner } from "@/components/ui";

export const metadata: Metadata = { title: "Tambah soal" };

async function Form({
  searchParams,
}: {
  searchParams: PageProps<"/admin/soal/baru">["searchParams"];
}) {
  const subbab = (await searchParams).subbab;
  return <QuestionForm subchapterId={typeof subbab === "string" ? subbab : ""} />;
}

export default function Page({ searchParams }: PageProps<"/admin/soal/baru">) {
  return (
    <div className="space-y-4">
      <h1 className="text-2xl font-extrabold text-primary-700">Tambah soal</h1>
      <Suspense fallback={<Spinner />}>
        <Fresh>
          <Form searchParams={searchParams} />
        </Fresh>
      </Suspense>
    </div>
  );
}
