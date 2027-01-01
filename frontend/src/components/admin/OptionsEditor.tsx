"use client";

import { Button, FieldError } from "@/components/ui";

import { ContentField } from "./ContentField";

export type OptionValue = { key: string; id?: string; content_md: string; is_correct: boolean };

export const newOption = (): OptionValue => ({
  key: crypto.randomUUID(),
  content_md: "",
  is_correct: false,
});

export const optionLabel = (i: number) => String.fromCharCode(65 + i);

export function OptionsEditor({
  options,
  onChange,
  errors,
}: {
  options: OptionValue[];
  onChange: (options: OptionValue[]) => void;
  errors: Record<string, string>;
}) {
  const update = (i: number, content_md: string) =>
    onChange(options.map((o, j) => (j === i ? { ...o, content_md } : o)));
  const move = (i: number, delta: number) => {
    const next = [...options];
    const [item] = next.splice(i, 1);
    next.splice(i + delta, 0, item!);
    onChange(next);
  };

  return (
    <fieldset className="space-y-3">
      <legend className="mb-2 text-sm font-semibold text-slate-800">Opsi jawaban</legend>
      {options.map((o, i) => {
        const label = optionLabel(i);
        return (
          <div key={o.key} className="space-y-1 rounded-btn border border-slate-200 p-3">
            <ContentField
              label={`Opsi ${label}`}
              rows={2}
              value={o.content_md}
              onChange={(v) => update(i, v)}
              error={errors[`options.${i}.content_md`]}
            />
            <div className="flex flex-wrap items-center gap-2">
              <label className="mr-auto flex min-h-11 items-center gap-2 text-sm font-semibold">
                <input
                  type="radio"
                  name="kunci"
                  className="size-5 accent-primary-600"
                  checked={o.is_correct}
                  onChange={() => onChange(options.map((x, j) => ({ ...x, is_correct: j === i })))}
                />
                Kunci {label}
              </label>
              <Button
                variant="ghost"
                aria-label={`Naikkan opsi ${label}`}
                disabled={i === 0}
                onClick={() => move(i, -1)}
              >
                ▲
              </Button>
              <Button
                variant="ghost"
                aria-label={`Turunkan opsi ${label}`}
                disabled={i === options.length - 1}
                onClick={() => move(i, 1)}
              >
                ▼
              </Button>
              <Button
                variant="ghost"
                aria-label={`Hapus opsi ${label}`}
                disabled={options.length <= 2}
                onClick={() => onChange(options.filter((_, j) => j !== i))}
              >
                Hapus
              </Button>
            </div>
          </div>
        );
      })}
      <FieldError>{errors.options}</FieldError>
      <Button
        variant="secondary"
        disabled={options.length >= 5}
        onClick={() => onChange([...options, newOption()])}
      >
        Tambah opsi
      </Button>
    </fieldset>
  );
}
