import { render, screen } from "@testing-library/react";
import { describe, expect, it, vi } from "vitest";

import { BackLink } from "@/components/ui/BackLink";

import { NavLink } from "./NavLink";

vi.mock("next/navigation", () => ({ usePathname: () => "/latihan/abc" }));

describe("navigasi", () => {
  it("BackLink merender href dan teks", () => {
    render(<BackLink href="/belajar" label="Kembali" />);
    expect(screen.getByRole("link", { name: /Kembali/ })).toHaveAttribute("href", "/belajar");
  });

  it("NavLink aktif lewat also", () => {
    render(
      <NavLink href="/belajar" also={["/latihan"]}>
        Belajar
      </NavLink>,
    );
    expect(screen.getByRole("link", { name: "Belajar" })).toHaveAttribute("aria-current", "page");
  });
});
