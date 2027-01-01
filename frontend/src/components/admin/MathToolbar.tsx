"use client";

import { useState, type RefObject } from "react";

import { insertSnippet } from "@/lib/insertSnippet";

import { MathGuideModal } from "./MathGuideModal";

export const SNIPPETS: [label: string, snippet: string][] = [
  ["Pecahan", "\\frac{a}{b}"],
  ["Akar", "\\sqrt{x}"],
  ["Akar ke-n", "\\sqrt[n]{x}"],
  ["Pangkat", "x^{2}"],
  ["Indeks", "x_{1}"],
  ["×", "\\times "],
  ["÷", "\\div "],
  ["±", "\\pm "],
  ["≤", "\\le "],
  ["≥", "\\ge "],
  ["≠", "\\neq "],
  ["π", "\\pi "],
  ["Derajat", "^\\circ"],
  ["Sudut", "\\angle "],
  ["Segitiga", "\\triangle "],
  ["Inline $", "$x$"],
  ["Blok $$", "\n$$x$$\n"],
];

const button =
  "min-h-11 min-w-11 rounded-md border border-slate-300 bg-white px-2 text-xs font-semibold hover:bg-primary-50";

export function MathToolbar({
  target,
  label,
  onChange,
}: {
  target: RefObject<HTMLTextAreaElement | null>;
  label: string;
  onChange: (value: string) => void;
}) {
  const [guide, setGuide] = useState(false);

  function insert(snippet: string) {
    const el = target.current;
    if (!el) return;
    const next = insertSnippet(el.value, el.selectionStart, el.selectionEnd, snippet);
    onChange(next.value);
    requestAnimationFrame(() => {
      el.focus();
      el.setSelectionRange(next.cursor, next.cursor);
    });
  }

  return (
    <div role="toolbar" aria-label={`Toolbar rumus: ${label}`} className="flex flex-wrap gap-1">
      {SNIPPETS.map(([name, snippet]) => (
        <button key={name} type="button" className={button} onClick={() => insert(snippet)}>
          {name}
        </button>
      ))}
      <button type="button" className={button} onClick={() => setGuide(true)}>
        Panduan rumus
      </button>
      {guide && <MathGuideModal onClose={() => setGuide(false)} />}
    </div>
  );
}
