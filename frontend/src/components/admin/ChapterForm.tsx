"use client";

import { useRouter } from "next/navigation";
import { useState } from "react";

import { MathContent } from "@/components/content/MathContent";
import { YouTubeEmbed } from "@/components/content/YouTubeEmbed";
import {
  Alert,
  Button,
  Checkbox,
  FormField,
  Input,
  Select,
  Spinner,
  useToast,
} from "@/components/ui";
import { apiFetch } from "@/lib/api/client";
import { ApiError } from "@/lib/api/errors";
import { chapterSchema, fieldErrors } from "@/lib/validation/content";
import { normalizeYouTube } from "@/lib/youtube";

import { ContentField } from "./ContentField";
import { EditorLayout, MathErrorPanel, mathErrorsOf, useDebounced } from "./LivePreview";
import { errorMessage, GRADES, useLoad, useUnsavedWarning, type Chapter } from "./shared";
import { VideoField } from "./VideoField";

export function ChapterEditor({ id }: { id: string }) {
  const { data, error } = useLoad<Chapter>(`/admin/chapters/${id}`, apiFetch);
  if (error) return <Alert tone="error">{error}</Alert>;
  return data ? <ChapterForm initial={data} /> : <Spinner />;
}

export function ChapterForm({ initial, grade = 7 }: { initial?: Chapter; grade?: number }) {
  const router = useRouter();
  const toast = useToast();
  const [id, setId] = useState(initial?.id);
  const [values, setValues] = useState({
    grade_id: initial?.grade_id ?? grade,
    title: initial?.title ?? "",
    summary_md: initial?.summary_md ?? "",
    youtube_input: initial?.youtube_video_id ?? "",
    is_premium: initial?.is_premium ?? false,
  });
  const [dirty, setDirty] = useState(false);
  const [busy, setBusy] = useState(false);
  const [errors, setErrors] = useState<Record<string, string>>({});
  const [failure, setFailure] = useState<ApiError | string>();
  useUnsavedWarning(dirty);

  const preview = useDebounced(values);
  const mathErrors = mathErrorsOf([preview.summary_md]);
  const video = normalizeYouTube(preview.youtube_input);

  const set = <K extends keyof typeof values>(key: K, value: (typeof values)[K]) => {
    setValues((v) => ({ ...v, [key]: value }));
    // Error lama tidak boleh menempel pada isian yang sudah diubah.
    setErrors((e) =>
      Object.fromEntries(Object.entries(e).filter(([k]) => k.split(".")[0] !== key)),
    );
    setDirty(true);
  };

  async function save(publish: boolean) {
    setFailure(undefined);
    const parsed = chapterSchema.safeParse(values);
    if (!parsed.success) return setErrors(fieldErrors(parsed.error));
    setErrors({});
    setBusy(true);
    try {
      const saved = await apiFetch<Chapter>(id ? `/admin/chapters/${id}` : "/admin/chapters", {
        method: id ? "PUT" : "POST",
        body: parsed.data,
      });
      setId(saved.id); // percobaan ulang tidak membuat bab ganda
      setDirty(false);
      if (publish) {
        await apiFetch(`/admin/chapters/${saved.id}/publish`, {
          method: "PATCH",
          body: { is_published: true },
        });
      }
      toast.success(publish ? "Bab diterbitkan" : "Bab disimpan");
      router.push(`/admin/bab?kelas=${saved.grade_id}`);
    } catch (err) {
      if (err instanceof ApiError) {
        setErrors(err.fieldErrors());
        setFailure(err);
      } else setFailure(errorMessage(err));
    } finally {
      setBusy(false);
    }
  }

  const form = (
    <form className="space-y-4" onSubmit={(e) => e.preventDefault()} noValidate>
      <FormField label="Kelas" error={errors.grade_id}>
        <Select value={values.grade_id} onChange={(e) => set("grade_id", Number(e.target.value))}>
          {GRADES.map((g) => (
            <option key={g} value={g}>
              Kelas {g}
            </option>
          ))}
        </Select>
      </FormField>
      <FormField label="Judul" error={errors.title}>
        <Input value={values.title} onChange={(e) => set("title", e.target.value)} />
      </FormField>
      <ContentField
        label="Ringkasan konsep"
        rows={8}
        value={values.summary_md}
        onChange={(v) => set("summary_md", v)}
        error={errors.summary_md}
      />
      <VideoField
        label="Link atau ID video YouTube"
        value={values.youtube_input}
        onChange={(v) => set("youtube_input", v)}
        error={errors.youtube_input}
      />
      <Checkbox
        id="is-premium"
        label="Bab premium"
        checked={values.is_premium}
        onChange={(e) => set("is_premium", e.target.checked)}
      />
      <MathErrorPanel errors={mathErrors} />
      {mathErrors.length > 0 && (
        <p className="text-sm text-warning">Draf tetap bisa disimpan, tetapi perbaiki rumusnya.</p>
      )}
      {failure && (
        <Alert tone="error" title={typeof failure === "string" ? failure : failure.message}>
          {typeof failure !== "string" &&
            failure.details.map((d) => <p key={d.field}>{d.message}</p>)}
        </Alert>
      )}
      <div className="flex flex-wrap gap-2">
        <Button variant="secondary" loading={busy} onClick={() => save(false)}>
          {initial?.is_published ? "Simpan" : "Simpan draf"}
        </Button>
        <Button disabled={busy || mathErrors.length > 0} onClick={() => save(true)}>
          Simpan &amp; terbitkan
        </Button>
      </div>
    </form>
  );

  return (
    <EditorLayout
      form={form}
      preview={
        <div className="space-y-4">
          <h2 className="text-xl font-bold break-words">{preview.title || "Judul bab"}</h2>
          <MathContent source={preview.summary_md} variant="summary" preview />
          {video.ok && video.id && <YouTubeEmbed videoId={video.id} title={preview.title} />}
        </div>
      }
    />
  );
}
