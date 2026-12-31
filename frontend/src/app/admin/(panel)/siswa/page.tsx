import type { Metadata } from "next";
import { Suspense } from "react";

import { StudentList } from "@/components/admin/StudentList";
import { Spinner } from "@/components/ui";

export const metadata: Metadata = { title: "Siswa" };

export default function Page() {
  return (
    <Suspense fallback={<Spinner />}>
      <StudentList />
    </Suspense>
  );
}
