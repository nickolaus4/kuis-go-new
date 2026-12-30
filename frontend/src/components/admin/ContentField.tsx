"use client";

import { useId, useRef } from "react";

import { FieldError, Label, Textarea } from "@/components/ui";

import { MathToolbar } from "./MathToolbar";

/** Textarea Markdown + LaTeX dengan toolbar rumus. */
export function ContentField({
  label,
  value,
  onChange,
  error,
  rows = 4,
}: {
  label: string;
  value: string;
  onChange: (value: string) => void;
  error?: string;
  rows?: number;
}) {
  const id = useId();
  const ref = useRef<HTMLTextAreaElement>(null);
  return (
    <div className="space-y-1.5">
      <Label htmlFor={id}>{label}</Label>
      <MathToolbar target={ref} label={label} onChange={onChange} />
      <Textarea
        ref={ref}
        id={id}
        rows={rows}
        className="font-mono text-sm"
        value={value}
        onChange={(e) => onChange(e.target.value)}
        aria-invalid={error ? true : undefined}
        aria-describedby={error ? `${id}-error` : undefined}
      />
      <FieldError id={`${id}-error`}>{error}</FieldError>
    </div>
  );
}
