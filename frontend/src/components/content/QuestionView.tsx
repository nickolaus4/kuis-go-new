import { Badge } from "@/components/ui";
import { cn } from "@/lib/cn";

import { MathContent } from "./MathContent";
import { MediaImage } from "./MediaImage";
import { YouTubeEmbed } from "./YouTubeEmbed";

export type QuestionViewProps = {
  question_md: string;
  image_url?: string | null;
  options: { id: string; label: string; content_md: string }[];
  /** answer: kartu radio (T-505). review: kunci & jawaban siswa (T-506). */
  mode: "preview" | "answer" | "review";
  selectedOptionId?: string;
  correctOptionId?: string;
  explanation_md?: string;
  explanation_video_id?: string | null;
  onSelect?: (optionId: string) => void;
};

export function QuestionView({
  question_md,
  image_url,
  options,
  mode,
  selectedOptionId,
  correctOptionId,
  onSelect,
  explanation_md,
  explanation_video_id,
}: QuestionViewProps) {
  const preview = mode === "preview";
  return (
    <div className="space-y-4">
      <MathContent source={question_md} preview={preview} />
      {image_url && <MediaImage src={image_url} />}
      <ul className="space-y-2">
        {options.map((o) => {
          const correct = o.id === correctOptionId;
          const selected = o.id === selectedOptionId;
          if (mode === "answer") {
            return (
              <li key={o.id}>
                <label
                  className={cn(
                    "flex min-h-11 w-full cursor-pointer items-center gap-3 rounded-btn border bg-card p-3",
                    selected ? "border-primary-600 bg-primary-50 ring-1 ring-primary-600" : "border-slate-300",
                  )}
                >
                  <input
                    type="radio"
                    name="option"
                    checked={selected}
                    disabled={!onSelect}
                    onChange={() => onSelect?.(o.id)}
                  />
                  <strong>{o.label}.</strong>
                  <div className="min-w-0 flex-1">
                    <MathContent source={o.content_md} variant="option" />
                  </div>
                </label>
              </li>
            );
          }
          const wrong = mode === "review" && selected && !correct;
          return (
            <li
              key={o.id}
              className={cn(
                "flex flex-wrap items-start gap-3 rounded-btn border bg-card p-3",
                correct
                  ? "border-success bg-success-50"
                  : wrong
                    ? "border-danger"
                    : "border-slate-200",
              )}
            >
              <strong>{o.label}.</strong>
              <MathContent source={o.content_md} variant="option" preview={preview} />
              {mode === "review" && selected && (
                <Badge tone={correct ? "success" : "danger"} className="ml-auto">
                  {correct ? "✓" : "✗"} Jawabanmu
                </Badge>
              )}
              {correct && (
                <Badge tone="success" className="ml-auto">
                  Kunci
                </Badge>
              )}
            </li>
          );
        })}
      </ul>
      {(explanation_md || explanation_video_id) && (
        <section className="space-y-2 border-t border-slate-200 pt-3">
          <h3 className="font-bold">Pembahasan</h3>
          <MathContent source={explanation_md ?? ""} variant="explanation" preview={preview} />
          {explanation_video_id && (
            <YouTubeEmbed videoId={explanation_video_id} title="Video pembahasan" />
          )}
        </section>
      )}
    </div>
  );
}
