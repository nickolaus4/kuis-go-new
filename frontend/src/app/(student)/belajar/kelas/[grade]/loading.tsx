import { Skeleton } from "@/components/ui";

export default function Loading() {
  return (
    <div className="grid gap-4 md:grid-cols-2 lg:grid-cols-3">
      {[1, 2, 3].map((n) => (
        <Skeleton key={n} className="h-32" />
      ))}
    </div>
  );
}
