import { MathContent } from "@/components/content/MathContent";

// Halaman uji lebar rumus (hanya development, lihat dev/layout.tsx).
export default function MathDemoPage() {
  const long = Array.from({ length: 30 }, (_, i) => `x_{${i}}^2`).join("+");
  return (
    <main className="w-full p-4">
      <MathContent source={`Persamaan panjang:\n\n$$${long}=0$$`} />
    </main>
  );
}
