import { render } from "@testing-library/react";
import { describe, expect, it } from "vitest";

import { findMathErrors } from "@/lib/math";

import { MathContent } from "./MathContent";

const dom = (source: string) => render(<MathContent source={source} />).container;

describe("MathContent", () => {
  it("merender pecahan dan blok", () => {
    const inline = dom("$\\frac{1}{2}$");
    expect(inline.querySelector(".katex")).toBeTruthy();
    expect(inline.querySelector("mfrac")).toBeTruthy();
    expect(dom("$$x^2 + y^2 = z^2$$").querySelector(".katex-display")).toBeTruthy();
  });

  it("rumus rusak tidak melempar error", () => {
    expect(dom("$\\frac{1}{$").querySelector(".katex-error")).toBeTruthy();
    expect(findMathErrors("$\\frac{1}{$")).toHaveLength(1);
    expect(findMathErrors("harga \\$5 dan $x$")).toHaveLength(0);
  });

  it("menolak HTML, javascript:, dan gambar luar", () => {
    expect(dom("<script>alert(1)</script>").querySelector("script")).toBeNull();
    expect(dom("[x](javascript:alert(1))").querySelector('[href^="javascript:"]')).toBeNull();
    expect(dom("![a](https://evil.com/x.png)").querySelector("img")).toBeNull();
    expect(dom("![a](/api/v1/media/abc)").querySelector("img")).toBeTruthy();
    expect(dom("$\\href{javascript:alert(1)}{x}$").querySelector("a")).toBeNull();
  });
});
