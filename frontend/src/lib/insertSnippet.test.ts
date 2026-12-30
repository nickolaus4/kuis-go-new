import { describe, expect, it } from "vitest";

import { insertSnippet } from "./insertSnippet";

describe("insertSnippet", () => {
  it("membungkus $ di luar rumus", () => {
    expect(insertSnippet("ab cd", 3, 3, "\\frac{a}{b}").value).toBe("ab $\\frac{a}{b}$cd");
  });

  it("tidak menambah $ di dalam rumus", () => {
    expect(insertSnippet("$x + $", 5, 5, "\\pi").value).toBe("$x + \\pi$");
    expect(insertSnippet("$$x$$", 3, 3, "\\pm").value).toBe("$$x\\pm$$");
  });

  it("tidak membungkus snippet blok", () => {
    expect(insertSnippet("a", 1, 1, "\n$$x$$\n").value).toBe("a\n$$x$$\n");
  });

  it("mengabaikan \\$ mata uang", () => {
    expect(insertSnippet("\\$5 ", 4, 4, "\\pi").value).toBe("\\$5 $\\pi$");
  });
});
