"use client";

import { FormField, Select } from "@/components/ui";

import { ContentField } from "./ContentField";
import { ImageUploader, type UploadedImage } from "./ImageUploader";
import { newOption, OptionsEditor, type OptionValue } from "./OptionsEditor";
import { DIFFICULTY_LABEL, GRADES, type Chapter, type Difficulty, type Question } from "./shared";
import { VideoField } from "./VideoField";

export type QuestionValues = {
  chapter_id: string;
  difficulty: Difficulty;
  question_md: string;
  image: UploadedImage | null;
  explanation_md: string;
  explanation_youtube_input: string;
  options: OptionValue[];
};

export const fromQuestion = (q?: Question, chapterId = ""): QuestionValues => ({
  chapter_id: q?.chapter_id ?? chapterId,
  difficulty: q?.difficulty ?? "EASY",
  question_md: q?.question_md ?? "",
  image: q?.image ?? null,
  explanation_md: q?.explanation_md ?? "",
  explanation_youtube_input: q?.explanation_youtube_id ?? "",
  options: q
    ? q.options.map((o) => ({ ...o, key: o.id }))
    : [newOption(), newOption(), newOption(), newOption()],
});

export function QuestionFields({
  values,
  set,
  errors,
  chapters,
}: {
  values: QuestionValues;
  set: <K extends keyof QuestionValues>(key: K, value: QuestionValues[K]) => void;
  errors: Record<string, string>;
  chapters?: Chapter[];
}) {
  return (
    <>
      <FormField label="Bab" error={errors.chapter_id}>
        <Select
          key={chapters ? "ready" : "loading"}
          value={values.chapter_id}
          onChange={(e) => set("chapter_id", e.target.value)}
        >
          <option value="">Pilih bab</option>
          {GRADES.map((g) => (
            <optgroup key={g} label={`Kelas ${g}`}>
              {chapters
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
      <FormField label="Tingkat" error={errors.difficulty}>
        <Select
          value={values.difficulty}
          onChange={(e) => set("difficulty", e.target.value as Difficulty)}
        >
          {Object.entries(DIFFICULTY_LABEL).map(([value, label]) => (
            <option key={value} value={value}>
              {label}
            </option>
          ))}
        </Select>
      </FormField>
      <ContentField
        label="Teks soal"
        value={values.question_md}
        onChange={(v) => set("question_md", v)}
        error={errors.question_md}
      />
      <ImageUploader
        image={values.image}
        onChange={(v) => set("image", v)}
        error={errors.image_asset_id}
      />
      <OptionsEditor options={values.options} onChange={(v) => set("options", v)} errors={errors} />
      <ContentField
        label="Pembahasan"
        value={values.explanation_md}
        onChange={(v) => set("explanation_md", v)}
        error={errors.explanation_md}
      />
      <VideoField
        label="Link video pembahasan"
        value={values.explanation_youtube_input}
        onChange={(v) => set("explanation_youtube_input", v)}
        error={errors.explanation_youtube_input}
      />
    </>
  );
}
