import { fireEvent, render, screen } from "@testing-library/react";
import { describe, expect, it } from "vitest";

import cases from "../../../testdata/youtube_cases.json";

import { YouTubeEmbed } from "@/components/content/YouTubeEmbed";
import { normalizeYouTube } from "./youtube";

describe("normalizeYouTube (paritas dengan Go)", () => {
  it.each(cases)("$note", ({ input, expected }) => {
    expect(normalizeYouTube(input)).toEqual(
      expected === "INVALID" ? { ok: false } : { ok: true, id: expected },
    );
  });
});

describe("YouTubeEmbed", () => {
  it("memuat iframe hanya setelah diklik", () => {
    const { container } = render(<YouTubeEmbed videoId="M7lc1UVf-VE" title="Contoh" />);
    expect(container.querySelector("iframe")).toBeNull();
    fireEvent.click(screen.getByRole("button", { name: "Putar video: Contoh" }));
    const frame = container.querySelector("iframe");
    expect(frame?.src).toMatch(/^https:\/\/www\.youtube-nocookie\.com\/embed\//);
    expect(frame?.getAttribute("referrerpolicy")).toBe("strict-origin-when-cross-origin");
  });

  it("ID tidak valid tidak merender apa pun", () => {
    const { container } = render(<YouTubeEmbed videoId="abc" title="x" />);
    expect(container.innerHTML).toBe("");
  });
});
