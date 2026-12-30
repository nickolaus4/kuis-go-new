import ReactMarkdown, { type Components } from "react-markdown";
import rehypeKatex from "rehype-katex";
import remarkGfm from "remark-gfm";
import remarkMath from "remark-math";

import { cn } from "@/lib/cn";
import { blockMath } from "@/lib/math";

import { MediaImage } from "./MediaImage";

export type MathVariant = "summary" | "question" | "option" | "explanation";

/** Satu-satunya perender teks konten (Markdown + LaTeX). HTML mentah tidak pernah dirender. */
export function MathContent({
  source,
  variant = "question",
  preview = false,
}: {
  source: string;
  variant?: MathVariant;
  /** Mode admin: beri tahu jika gambar ditolak. */
  preview?: boolean;
}) {
  const components: Components = {
    img: ({ src, alt }) =>
      typeof src === "string" && src.startsWith("/api/v1/media/") ? (
        <MediaImage src={src} alt={alt} />
      ) : preview ? (
        <span className="text-xs text-warning">
          [Gambar diabaikan: hanya gambar yang diunggah yang ditampilkan]
        </span>
      ) : null,
    a: ({ href, children }) =>
      href && /^https?:\/\//i.test(href) ? (
        <a href={href} target="_blank" rel="noopener noreferrer" className="underline">
          {children}
        </a>
      ) : (
        <span>{children}</span>
      ),
    ...(variant === "option" && { p: ({ children }) => <>{children}</> }),
  };
  const Tag = variant === "option" ? "span" : "div";

  return (
    <Tag className={cn("markdown min-w-0 break-words", variant !== "option" && "space-y-3")}>
      <ReactMarkdown
        remarkPlugins={[remarkGfm, remarkMath]}
        rehypePlugins={[
          [
            rehypeKatex,
            { throwOnError: false, strict: "ignore", trust: false, output: "htmlAndMathml" },
          ],
        ]}
        components={components}
      >
        {blockMath(source)}
      </ReactMarkdown>
    </Tag>
  );
}
