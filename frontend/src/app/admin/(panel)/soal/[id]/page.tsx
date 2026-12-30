import type { Metadata } from "next";
import { Suspense } from "react";

import { QuestionEditor } from "@/components/admin/QuestionForm";
import { Fresh } from "@/components/admin/shared";
import { Spinner } from "@/components/ui";

export const metadata: Metadata = { title: "Edit soal" };

async function Form({ params }: { params: PageProps<"/admin/soal/[id]">["params"] }) {
  return <QuestionEditor id={(await params).id} />;
}

export default function Page({ params }: PageProps<"/admin/soal/[id]">) {
  return (
    <div className="space-y-4">
      <h1 className="text-2xl font-extrabold text-primary-700">Edit soal</h1>
      <Suspense fallback={<Spinner />}>
        <Fresh>
          <Form params={params} />
        </Fresh>
      </Suspense>
    </div>
  );
}
