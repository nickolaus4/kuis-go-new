"use client";

import { useRouter } from "next/navigation";
import { useState } from "react";

import { MathContent } from "@/components/content/MathContent";
import { YouTubeEmbed } from "@/components/content/YouTubeEmbed";
import {
  Alert,
  BackLink,
  Button,
  Checkbox,
  EmptyState,
  FormField,
  Input,
  Select,
  Spinner,
  useToast,
} from "@/components/ui";
import { apiFetch } from "@/lib/api/client";
import { ApiError } from "@/lib/api/errors";
import { fieldErrors, subchapterSchema } from "@/lib/validation/content";
import { normalizeYouTube } from "@/lib/youtube";

import { ContentField } from "./ContentField";
import { EditorLayout, MathErrorPanel, mathErrorsOf, useDebounced } from "./LivePreview";
import { errorMessage, GRADES, useLoad, useUnsavedWarning, type Chapter, type Subchapter } from "./shared";
import { QuestionList } from "./QuestionList";
import { VideoField } from "./VideoField";

export function SubchapterEditor({ id }: { id: string }) {
  const { data, error } = useLoad<Subchapter>(`/admin/subchapters/${id}`, apiFetch);
  if (error) return <Alert tone="error">{error}</Alert>;
  return data ? <SubchapterForm initial={data} /> : <Spinner />;
}

export function SubchapterForm({ initial, chapterId = "" }: { initial?: Subchapter; chapterId?: string }) {
  const router = useRouter();
  const toast = useToast();
  const chapters = useLoad<Chapter[]>("/admin/chapters", apiFetch);
  const [saved, setSaved] = useState(initial);
  const [values, setValues] = useState({
    chapter_id: initial?.chapter_id ?? chapterId,
    title: initial?.title ?? "",
    summary_md: initial?.summary_md ?? "",
    youtube_input: initial?.youtube_video_id ?? "",
    is_premium: initial?.is_premium ?? false,
    practice_time_limit_minutes: String(initial?.practice_time_limit_minutes ?? 0),
    reveal_answers: initial?.reveal_answers ?? true,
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
      Object.fromEntries(Object.entries(e).filter(([k]) => k !== key)),
    );
    setDirty(true);
  };

  async function save(publish: boolean) {
    setFailure(undefined);
    const minutes = values.practice_time_limit_minutes;
    const parsed = subchapterSchema.safeParse({
      ...values,
      practice_time_limit_minutes: minutes === "" ? NaN : Number(minutes),
    });
    if (!parsed.success) return setErrors(fieldErrors(parsed.error));
    setErrors({});
    setBusy(true);
    try {
      const next = await apiFetch<Subchapter>(saved ? `/admin/subchapters/${saved.id}` : "/admin/subchapters", {
        method: saved ? "PUT" : "POST",
        body: parsed.data,
      });
      setSaved(next); // percobaan ulang tidak membuat subbab ganda
      setDirty(false);
      if (publish) {
        await apiFetch(`/admin/subchapters/${next.id}/publish`, { method: "PATCH", body: { is_published: true } });
        setSaved({ ...next, is_published: true });
      }
      toast.success(publish ? "Subbab diterbitkan" : "Subbab disimpan");
      if (!initial) router.replace(`/admin/subbab/${next.id}`);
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
      <FormField label="Bab" error={errors.chapter_id}>
        <Select
          key={chapters.data ? "ready" : "loading"}
          value={values.chapter_id}
          onChange={(e) => set("chapter_id", e.target.value)}
        >
          <option value="">Pilih bab</option>
          {GRADES.map((g) => (
            <optgroup key={g} label={`Kelas ${g}`}>
              {chapters.data
                ?.filter((c) => c.grade_id === g)
                .map((c) => (
                  <option key={c.id} value={c.id}>
                    {c.title}
                  </option>
                ))}
            </optgroup>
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
        label="Subbab premium"
        checked={values.is_premium}
        onChange={(e) => set("is_premium", e.target.checked)}
      />
      <fieldset className="space-y-3">
        <legend className="font-bold">Pengaturan latihan</legend>
        <FormField label="Waktu latihan (menit)" hint="0 = tanpa batas waktu" error={errors.practice_time_limit_minutes}>
          <Input
            type="number"
            min={0}
            max={180}
            step={1}
            value={values.practice_time_limit_minutes}
            onChange={(e) => set("practice_time_limit_minutes", e.target.value)}
          />
        </FormField>
        <Checkbox
          id="reveal-answers"
          label="Tampilkan kunci jawaban & pembahasan setelah latihan dikumpulkan"
          checked={values.reveal_answers}
          onChange={(e) => set("reveal_answers", e.target.checked)}
        />
        <p className="text-sm text-slate-600">
          {values.reveal_answers ? (
            <>Siswa melihat jawaban benar dan pembahasan. Latihan hanya bisa dikerjakan <strong>sekali</strong>.</>
          ) : (
            <>Siswa hanya melihat jumlah benar dan salah, dan <strong>boleh mengulang</strong>.</>
          )}
        </p>
      </fieldset>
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
          {saved?.is_published ? "Simpan" : "Simpan draf"}
        </Button>
        <Button disabled={busy || mathErrors.length > 0} onClick={() => save(true)}>
          Simpan &amp; terbitkan
        </Button>
      </div>
    </form>
  );

  return (
    <div className="space-y-6">
      {values.chapter_id && <BackLink href={`/admin/bab/${values.chapter_id}`} label="Kembali ke bab" />}
      <EditorLayout
        form={form}
        preview={
          <div className="space-y-4">
            <h2 className="text-xl font-bold break-words">{preview.title || "Judul subbab"}</h2>
            <MathContent source={preview.summary_md} variant="summary" preview />
            {video.ok && video.id && <YouTubeEmbed videoId={video.id} title={preview.title} />}
          </div>
        }
      />
      {saved ? <QuestionList subchapter={saved} onChange={() => void apiFetch<Subchapter>(`/admin/subchapters/${saved.id}`).then(setSaved, () => {})} /> : <EmptyState title="Simpan subbab terlebih dahulu untuk menambahkan soal." />}
    </div>
  );
}
