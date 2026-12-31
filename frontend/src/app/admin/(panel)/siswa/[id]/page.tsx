import type { Metadata } from "next";
import { Suspense } from "react";

import { Fresh } from "@/components/admin/shared";
import { StudentDetail } from "@/components/admin/StudentDetail";
import { Spinner } from "@/components/ui";

export const metadata: Metadata = { title: "Detail siswa" };

async function Detail({ params }: { params: PageProps<"/admin/siswa/[id]">["params"] }) {
  return <StudentDetail id={(await params).id} />;
}

export default function Page({ params }: PageProps<"/admin/siswa/[id]">) {
  return (
    <Suspense fallback={<Spinner />}>
      <Fresh>
        <Detail params={params} />
      </Fresh>
    </Suspense>
  );
}
