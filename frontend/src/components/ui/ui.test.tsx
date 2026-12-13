import { fireEvent, render, screen } from "@testing-library/react";
import { describe, expect, it, vi } from "vitest";

import { SampleQuestion } from "@/components/landing/SampleQuestion";

import { Button } from "./Button";
import { ChoiceGroup } from "./Choice";
import { ConfirmDialog } from "./ConfirmDialog";
import { FormField } from "./Field";
import { Input } from "./Input";

describe("Button", () => {
  it("loading → nonaktif, aria-busy, dan menampilkan spinner", () => {
    const onClick = vi.fn();
    render(
      <Button loading onClick={onClick}>
        Simpan
      </Button>,
    );
    const btn = screen.getByRole("button", { name: /simpan/i });
    expect(btn).toBeDisabled();
    expect(btn).toHaveAttribute("aria-busy", "true");
    expect(screen.getByTestId("spinner")).toBeInTheDocument();
    fireEvent.click(btn);
    expect(onClick).not.toHaveBeenCalled();
  });

  it("default type=button (tidak submit form tanpa sengaja)", () => {
    render(<Button>Batal</Button>);
    expect(screen.getByRole("button")).toHaveAttribute("type", "button");
  });
});

describe("FormField", () => {
  it("menghubungkan label, error, dan aria", () => {
    render(
      <FormField label="Email" error="Format email tidak valid">
        <Input />
      </FormField>,
    );
    const input = screen.getByLabelText("Email");
    expect(input).toHaveAttribute("aria-invalid", "true");
    const describedBy = input.getAttribute("aria-describedby");
    expect(describedBy).toBeTruthy();
    expect(document.getElementById(describedBy!)).toHaveTextContent("Format email tidak valid");
  });

  it("tanpa error → tidak aria-invalid, hint terhubung", () => {
    render(
      <FormField label="Kata sandi" hint="Minimal 8 karakter.">
        <Input />
      </FormField>,
    );
    const input = screen.getByLabelText("Kata sandi");
    expect(input).not.toHaveAttribute("aria-invalid");
    expect(input).toHaveAccessibleDescription("Minimal 8 karakter.");
  });
});

describe("ChoiceGroup", () => {
  it("memilih kelas lewat radio", () => {
    const onChange = vi.fn();
    render(
      <ChoiceGroup
        name="kelas"
        legend="Kelas"
        onChange={onChange}
        options={[
          { value: "7", label: "Kelas 7" },
          { value: "8", label: "Kelas 8" },
        ]}
      />,
    );
    fireEvent.click(screen.getByLabelText("Kelas 8"));
    expect(onChange).toHaveBeenCalledWith("8");
  });
});

describe("ConfirmDialog", () => {
  it("memanggil onConfirm dan onCancel (Esc)", () => {
    const onConfirm = vi.fn();
    const onCancel = vi.fn();
    render(
      <ConfirmDialog
        open
        title="Arsipkan?"
        confirmLabel="Arsipkan"
        onConfirm={onConfirm}
        onCancel={onCancel}
      />,
    );
    fireEvent.click(screen.getByRole("button", { name: "Arsipkan", hidden: true }));
    expect(onConfirm).toHaveBeenCalledOnce();
    fireEvent.keyDown(screen.getByRole("dialog", { hidden: true }), { key: "Escape" });
    expect(onCancel).toHaveBeenCalledOnce();
  });
});

describe("SampleQuestion", () => {
  it("jawaban salah menampilkan kunci dan pembahasan", () => {
    render(<SampleQuestion />);
    fireEvent.click(screen.getByRole("button", { name: /12 m/ }));
    expect(screen.getByText("Belum tepat. Jawabannya 8 m.")).toBeInTheDocument();
    expect(screen.getByText(/100 − 36 = 64/)).toBeInTheDocument();
    fireEvent.click(screen.getByRole("button", { name: "Coba lagi" }));
    fireEvent.click(screen.getByRole("button", { name: /8 m/ }));
    expect(screen.getByText("Benar! Jawabannya 8 m.")).toBeInTheDocument();
  });
});
