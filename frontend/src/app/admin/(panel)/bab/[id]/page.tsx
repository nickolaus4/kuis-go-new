import type { Metadata } from "next";
import { Suspense } from "react";

import { ChapterEditor } from "@/components/admin/ChapterForm";
import { Fresh } from "@/components/admin/shared";
import { Spinner } from "@/components/ui";

export const metadata: Metadata = { title: "Edit bab" };

async function Form({ params }: { params: PageProps<"/admin/bab/[id]">["params"] }) {
  return <ChapterEditor id={(await params).id} />;
}

export default function Page({ params }: PageProps<"/admin/bab/[id]">) {
  return (
    <div className="space-y-4">
      <h1 className="text-2xl font-extrabold text-primary-700">Edit bab</h1>
      <Suspense fallback={<Spinner />}>
        <Fresh>
          <Form params={params} />
        </Fresh>
      </Suspense>
    </div>
  );
}
