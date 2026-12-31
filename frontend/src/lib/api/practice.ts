// Tipe kontrak latihan & progres (docs/api.md).
export type DifficultyMode = "EASY" | "MEDIUM" | "HOTS" | "MIXED";

export type Option = { id: string; label: string; content_md: string };

export type Attempt = {
  id: string;
  chapter: { id: string; title: string; grade_id: number };
  difficulty_mode: DifficultyMode;
  status: "IN_PROGRESS" | "SUBMITTED";
  total_questions: number;
  time_limit_seconds: number | null;
  expires_at: string | null;
  server_time: string;
  questions: {
    id: string;
    position: number;
    question_md: string;
    image_url: string | null;
    options: Option[];
    selected_option_id: string | null;
  }[];
};

export type ReviewItem = {
  position: number;
  question_id: string;
  question_md: string;
  image_url: string | null;
  options: (Option & { is_correct: boolean })[];
  selected_option_id: string | null;
  is_correct: boolean;
  key_changed: boolean;
  explanation_md: string;
  explanation_youtube_id: string | null;
};

export type Review = {
  attempt: {
    id: string;
    score: number;
    correct_count: number;
    total_questions: number;
    difficulty_mode: DifficultyMode;
    duration_seconds: number;
  };
  chapter: { id: string; title: string; youtube_video_id?: string | null };
  items: ReviewItem[];
};

export type Progress = {
  summary: {
    chapters_attempted: number;
    total_attempts: number;
    avg_best_score: number;
    overall_accuracy_pct: number;
  };
  chapters: {
    chapter_id: string;
    chapter_title: string;
    grade_id: number;
    best_score: number;
    last_score: number;
    accuracy_pct: number;
    attempts_count: number;
    last_attempt_at: string;
    needs_review: boolean;
  }[];
  needs_review: Progress["chapters"];
  not_started: { chapter_id: string; title: string }[];
};

export type HistoryItem = {
  id: string;
  chapter_title: string;
  score: number;
  correct_count: number;
  total_questions: number;
  completed_at: string;
};
