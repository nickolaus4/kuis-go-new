import { FormField, Input } from "@/components/ui";
import { normalizeYouTube } from "@/lib/youtube";

export function VideoField({
  label,
  value,
  onChange,
  error,
}: {
  label: string;
  value: string;
  onChange: (value: string) => void;
  error?: string;
}) {
  const result = normalizeYouTube(value);
  return (
    <FormField
      label={label}
      hint={result.ok && result.id ? `ID terdeteksi: ${result.id}` : "Opsional"}
      error={result.ok ? error : "Link atau ID video YouTube tidak valid"}
    >
      <Input value={value} onChange={(e) => onChange(e.target.value)} />
    </FormField>
  );
}
