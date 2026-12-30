/** Apakah posisi kursor berada di dalam $…$ atau $$…$$ (\$ diabaikan). */
function insideMath(text: string): boolean {
  return (text.replace(/\\\$/g, "").match(/\$\$|\$/g)?.length ?? 0) % 2 === 1;
}

/** Menyisipkan snippet di kursor; di luar rumus, snippet dibungkus $. */
export function insertSnippet(value: string, start: number, end: number, snippet: string) {
  const wrap = !snippet.includes("$") && !insideMath(value.slice(0, start));
  const text = wrap ? `$${snippet}$` : snippet;
  return {
    value: value.slice(0, start) + text + value.slice(end),
    cursor: start + text.length - (wrap ? 1 : 0),
  };
}
