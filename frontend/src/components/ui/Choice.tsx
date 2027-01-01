"use client";

import { forwardRef, type InputHTMLAttributes, type ReactNode } from "react";

import { cn } from "@/lib/cn";

/** Checkbox dengan label yang bisa diklik di seluruh barisnya. */
export const Checkbox = forwardRef<
  HTMLInputElement,
  Omit<InputHTMLAttributes<HTMLInputElement>, "type"> & { label: ReactNode; error?: string }
>(function Checkbox({ label, error, className, id, ...rest }, ref) {
  const errorId = error && id ? `${id}-error` : undefined;
  return (
    <div className={className}>
      <label htmlFor={id} className="flex min-h-11 cursor-pointer items-center gap-3 text-sm text-slate-800">
        <input
          ref={ref}
          id={id}
          type="checkbox"
          aria-invalid={error ? true : undefined}
          aria-describedby={errorId}
          className="size-5 shrink-0 accent-primary-600"
          {...rest}
        />
        <span>{label}</span>
      </label>
      {error && (
        <p id={errorId} className="mt-1.5 text-sm font-medium text-danger">
          {error}
        </p>
      )}
    </div>
  );
});

export type ChoiceOption = { value: string; label: ReactNode };

/**
 * Pilihan tunggal berbentuk tombol (radio group). Dipakai untuk pilihan pendek
 * seperti kelas 7/8/9 — lebih mudah diketuk di HP daripada dropdown.
 */
export function ChoiceGroup({
  name,
  legend,
  options,
  value,
  onChange,
  error,
  className,
}: {
  name: string;
  legend: ReactNode;
  options: ChoiceOption[];
  value?: string;
  onChange: (value: string) => void;
  error?: string;
  className?: string;
}) {
  const errorId = error ? `${name}-error` : undefined;
  return (
    <fieldset
      className={cn("space-y-1.5", className)}
      aria-describedby={errorId}
      aria-invalid={error ? true : undefined}
    >
      <legend className="mb-1.5 text-sm font-semibold text-slate-800">{legend}</legend>
      <div className="flex gap-2">
        {options.map((opt) => {
          const checked = value === opt.value;
          return (
            <label
              key={opt.value}
              className={cn(
                "flex min-h-11 flex-1 cursor-pointer items-center justify-center rounded-btn border px-3 text-[0.95rem] font-semibold transition-colors",
                "has-[:focus-visible]:outline-3 has-[:focus-visible]:outline-offset-2 has-[:focus-visible]:outline-marker-strong",
                checked
                  ? "border-primary-600 bg-primary-600 text-white"
                  : "border-slate-300 bg-white text-slate-800 hover:border-primary-500",
                error && !checked && "border-danger",
              )}
            >
              <input
                type="radio"
                name={name}
                value={opt.value}
                checked={checked}
                onChange={() => onChange(opt.value)}
                className="sr-only"
              />
              {opt.label}
            </label>
          );
        })}
      </div>
      {error && (
        <p id={errorId} className="text-sm font-medium text-danger">
          {error}
        </p>
      )}
    </fieldset>
  );
}
