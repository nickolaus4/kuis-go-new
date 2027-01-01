import type { Metadata, Viewport } from "next";

// Font di-bundle dari npm (bukan diunduh dari Google Fonts saat build).
import "@fontsource-variable/plus-jakarta-sans";
import "katex/dist/katex.min.css";
import "./globals.css";

import { ToastProvider } from "@/components/ui";

const appName = process.env.NEXT_PUBLIC_APP_NAME ?? "MathSMP";

export const metadata: Metadata = {
  title: {
    default: `${appName} — Latihan Matematika SMP`,
    template: `%s · ${appName}`,
  },
  description: "Latihan soal matematika SMP kelas 7, 8, dan 9 lengkap dengan pembahasan.",
};

export const viewport: Viewport = {
  width: "device-width",
  initialScale: 1,
  themeColor: "#0b1149",
};

export default function RootLayout({ children }: LayoutProps<"/">) {
  return (
    <html lang="id" className="h-full">
      <body className="flex min-h-full flex-col">
        <ToastProvider>{children}</ToastProvider>
      </body>
    </html>
  );
}
