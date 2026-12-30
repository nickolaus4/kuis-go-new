import katex from "katex";

export type MathError = { snippet: string; message: string };

// $$…$$ atau $…$; \$ adalah dolar biasa.
const SEGMENT = /(?<!\\)\$\$([\s\S]+?)(?<!\\)\$\$|(?<!\\)\$((?:\\[\s\S]|[^$\\])+?)\$/g;
const CODE = /```[\s\S]*?```|`[^`\n]*`/g;

/** Daftar segmen rumus yang gagal dirender KaTeX. */
export function findMathErrors(md: string): MathError[] {
  const errors: MathError[] = [];
  for (const match of md.replace(CODE, "").matchAll(SEGMENT)) {
    try {
      katex.renderToString(match[1] ?? match[2] ?? "", {
        throwOnError: true,
        strict: "ignore",
        displayMode: match[1] !== undefined,
      });
    } catch (err) {
      errors.push({ snippet: match[0], message: err instanceof Error ? err.message : String(err) });
    }
  }
  return errors;
}

/** remark-math hanya menganggap $$ sebagai blok jika berada di baris sendiri. */
export function blockMath(md: string): string {
  return md.replace(/^[ \t]*\$\$([^\n]+?)\$\$[ \t]*$/gm, (_, body: string) => `$$\n${body}\n$$`);
}
