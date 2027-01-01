import type { Metadata } from "next";
import { Suspense } from "react";

import { Fresh } from "@/components/admin/shared";
import { SubchapterEditor } from "@/components/admin/SubchapterForm";
import { Spinner } from "@/components/ui";

export const metadata: Metadata = { title: "Edit subbab" };

async function Form({ params }: { params: PageProps<"/admin/subbab/[id]">["params"] }) {
  return <SubchapterEditor id={(await params).id} />;
}

export default function Page({ params }: PageProps<"/admin/subbab/[id]">) {
  return (
    <div className="space-y-4">
      <h1 className="text-2xl font-extrabold text-primary-700">Edit subbab</h1>
      <Suspense fallback={<Spinner />}>
        <Fresh>
          <Form params={params} />
        </Fresh>
      </Suspense>
    </div>
  );
}
