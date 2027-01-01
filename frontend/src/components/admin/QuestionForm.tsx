"use client";

import { useRouter, useSearchParams } from "next/navigation";
import { useState } from "react";

import { QuestionView } from "@/components/content/QuestionView";
import { Alert, BackLink, Button, Spinner, useToast } from "@/components/ui";
import { apiFetch } from "@/lib/api/client";
import { ApiError } from "@/lib/api/errors";
import { fieldErrors, questionSchema } from "@/lib/validation/content";
import { normalizeYouTube } from "@/lib/youtube";

import { EditorLayout, MathErrorPanel, mathErrorsOf, useDebounced } from "./LivePreview";
import { optionLabel } from "./OptionsEditor";
import { fromQuestion, QuestionFields, type QuestionValues } from "./QuestionFields";
import { errorMessage, useLoad, useUnsavedWarning, safeBack, type Question, type Subchapter } from "./shared";

export function QuestionEditor({ id }: { id: string }) {
  const { data, error } = useLoad<Question>(`/admin/questions/${id}`, apiFetch);
  if (error) return <Alert tone="error">{error}</Alert>;
  return data ? <QuestionForm initial={data} /> : <Spinner />;
}

export function QuestionForm({ initial, subchapterId }: { initial?: Question; subchapterId?: string }) {
  const router = useRouter();
  const toast = useToast();
  const subchapters = useLoad<Subchapter[]>("/admin/subchapters", apiFetch);
  const back = safeBack(useSearchParams().get("kembali"));
  const [id, setId] = useState(initial?.id);
  const [values, setValues] = useState(() => fromQuestion(initial, subchapterId));
  const [dirty, setDirty] = useState(false);
  const [busy, setBusy] = useState(false);
  const [errors, setErrors] = useState<Record<string, string>>({});
  const [failure, setFailure] = useState<ApiError | string>();
  useUnsavedWarning(dirty);

  const preview = useDebounced(values);
  const mathErrors = mathErrorsOf([
    preview.question_md,
    preview.explanation_md,
    ...preview.options.map((o) => o.content_md),
  ]);
  const video = normalizeYouTube(preview.explanation_youtube_input);

  const set = <K extends keyof QuestionValues>(key: K, value: QuestionValues[K]) => {
    setValues((v) => ({ ...v, [key]: value }));
    // Error lama tidak boleh menempel pada isian yang sudah diubah.
    setErrors((e) =>
      Object.fromEntries(Object.entries(e).filter(([k]) => k.split(".")[0] !== key)),
    );
    setDirty(true);
  };

  async function save(publish: boolean, another = false) {
    setFailure(undefined);
    const { image, options, ...rest } = values;
    const parsed = questionSchema.safeParse({
      ...rest,
      image_asset_id: image?.id ?? null,
      options: options.map(({ id, content_md, is_correct }) => ({ id, content_md, is_correct })),
    });
    if (!parsed.success) return setErrors(fieldErrors(parsed.error));
    setErrors({});
    setBusy(true);
    try {
      const saved = await apiFetch<Question>(id ? `/admin/questions/${id}` : "/admin/questions", {
        method: id ? "PUT" : "POST",
        body: parsed.data,
      });
      // Percobaan ulang (mis. terbit gagal) memperbarui soal & opsi yang sama.
      setId(saved.id);
      setValues((v) => ({ ...v, options: saved.options.map((o) => ({ ...o, key: o.id })) }));
      setDirty(false);
      if (publish) {
        await apiFetch(`/admin/questions/${saved.id}/publish`, {
          method: "PATCH",
          body: { is_published: true },
        });
      }
      toast.success(publish ? "Soal diterbitkan" : "Soal disimpan");
      if (another) {
        setId(undefined);
        setValues({ ...fromQuestion(undefined, values.subchapter_id), difficulty: values.difficulty });
        window.scrollTo({ top: 0 });
      } else router.push(back ?? "/admin/soal");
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
      <QuestionFields values={values} set={set} errors={errors} subchapters={subchapters.data} />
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
        <Button variant="secondary" disabled={busy} onClick={() => save(false, true)}>
          Simpan &amp; buat soal baru
        </Button>
      </div>
    </form>
  );

  return (
    <div className="space-y-4">
    {back && <BackLink href={back} label="Kembali" />}
    <EditorLayout
      form={form}
      preview={
        <QuestionView
          mode="preview"
          question_md={preview.question_md}
          image_url={preview.image?.url}
          options={preview.options.map((o, i) => ({
            id: o.key,
            label: optionLabel(i),
            content_md: o.content_md,
          }))}
          correctOptionId={preview.options.find((o) => o.is_correct)?.key}
          explanation_md={preview.explanation_md}
          explanation_video_id={video.ok ? video.id : null}
        />
      }
    />
    </div>
  );
}
