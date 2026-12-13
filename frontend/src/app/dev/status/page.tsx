import { Suspense } from "react";

import { SystemStatus, SystemStatusSkeleton } from "@/components/SystemStatus";

export default function DevStatusPage() {
  return (
    <div className="max-w-xl space-y-4">
      <h1 className="text-2xl font-bold text-primary-700">Status sistem</h1>
      <Suspense fallback={<SystemStatusSkeleton />}>
        <SystemStatus />
      </Suspense>
    </div>
  );
}
