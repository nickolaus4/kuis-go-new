import { Badge } from "@/components/ui";
import { cn } from "@/lib/cn";

import { MathContent } from "./MathContent";
import { MediaImage } from "./MediaImage";
import { YouTubeEmbed } from "./YouTubeEmbed";

export type QuestionViewProps = {
  question_md: string;
  image_url?: string | null;
  options: { id: string; label: string; content_md: string }[];
  /** "answer" (T-505) dan "review" (T-506) menyusul. */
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
  correctOptionId,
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
          return (
            <li
              key={o.id}
              className={cn(
                "flex items-start gap-3 rounded-lg border p-3",
                correct ? "border-success bg-success-50" : "border-slate-200",
              )}
            >
              <strong>{o.label}.</strong>
              <MathContent source={o.content_md} variant="option" preview={preview} />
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
