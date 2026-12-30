import type { Metadata } from "next";

import { Dashboard } from "@/components/admin/Dashboard";

export const metadata: Metadata = { title: "Dasbor admin" };

export default function AdminDashboardPage() {
  return <Dashboard />;
}
