import type { Metadata } from "next";
import { Suspense } from "react";

import { Fresh } from "@/components/admin/shared";
import { StudentCreateForm } from "@/components/admin/StudentCreateForm";
import { Spinner } from "@/components/ui";

export const metadata: Metadata = { title: "Tambah siswa" };

export default function Page() {
  return (
    <div className="space-y-4">
      <h1 className="text-2xl font-extrabold text-primary-700">Tambah siswa</h1>
      <Suspense fallback={<Spinner />}>
        <Fresh>
          <StudentCreateForm />
        </Fresh>
      </Suspense>
    </div>
  );
}