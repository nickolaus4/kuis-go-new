import type { Metadata } from "next";
import { Suspense } from "react";

import { Fresh } from "@/components/admin/shared";
import { SubchapterForm } from "@/components/admin/SubchapterForm";
import { Spinner } from "@/components/ui";

export const metadata: Metadata = { title: "Tambah subbab" };

async function Form({ searchParams }: { searchParams: PageProps<"/admin/subbab/baru">["searchParams"] }) {
  const bab = (await searchParams).bab;
  return <SubchapterForm chapterId={typeof bab === "string" ? bab : ""} />;
}

export default function Page({ searchParams }: PageProps<"/admin/subbab/baru">) {
  return (
    <div className="space-y-4">
      <h1 className="text-2xl font-extrabold text-primary-700">Tambah subbab</h1>
      <Suspense fallback={<Spinner />}>
        <Fresh>
          <Form searchParams={searchParams} />
        </Fresh>
      </Suspense>
    </div>
  );
}
