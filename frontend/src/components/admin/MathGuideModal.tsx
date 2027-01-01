"use client";

import { useEffect, useRef } from "react";

import { MathContent } from "@/components/content/MathContent";
import { Button } from "@/components/ui";

const EXAMPLES = [
  "$\\frac{3}{4}$",
  "$\\sqrt{16}$",
  "$\\sqrt[3]{8}$",
  "$x^{2}+x_{1}$",
  "$6 \\times 4 \\div 2$",
  "$x \\le 5,\\ x \\neq 0$",
  "$\\angle ABC = 90^\\circ$",
  "$$c^2 = a^2 + b^2$$",
  "Harga \\$5",
];

export function MathGuideModal({ onClose }: { onClose: () => void }) {
  const ref = useRef<HTMLDialogElement>(null);
  useEffect(() => {
    if (!ref.current?.open) ref.current?.showModal();
  }, []);

  return (
    <dialog
      ref={ref}
      aria-label="Panduan rumus"
      onClose={onClose}
      className="m-auto max-h-[90vh] w-[calc(100%-2rem)] max-w-md rounded-card p-4 shadow-card backdrop:bg-brand-navy/50"
    >
      <h2 className="mb-2 text-lg font-bold">Panduan rumus</h2>
      <table className="w-full text-sm">
        <thead>
          <tr className="text-left">
            <th>Tulisan</th>
            <th>Hasil</th>
          </tr>
        </thead>
        <tbody>
          {EXAMPLES.map((source) => (
            <tr key={source} className="border-t border-slate-200">
              <td className="py-2 pr-2 font-mono break-all">{source}</td>
              <td>
                <MathContent source={source} />
              </td>
            </tr>
          ))}
        </tbody>
      </table>
      <p className="my-3 text-sm">
        Tulis <code>\$</code> untuk tanda dolar sebagai mata uang.
      </p>
      <Button onClick={onClose}>Tutup</Button>
    </dialog>
  );
}
