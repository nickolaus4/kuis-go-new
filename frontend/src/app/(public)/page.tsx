import Link from "next/link";

import { SampleQuestion } from "@/components/landing/SampleQuestion";
import { buttonClasses } from "@/components/ui";

const STEPS = [
  {
    title: "Baca ringkasan",
    body: "Rumus penting tiap bab dirangkum singkat, dilengkapi video pendek dari guru.",
  },
  {
    title: "Latihan bertahap",
    body: "Soal disusun dari mudah, sedang, sampai HOTS, jadi kamu naik level pelan-pelan.",
  },
  {
    title: "Pahami pembahasan",
    body: "Setelah jawaban dikumpulkan, lihat langkah penyelesaian setiap soal — yang benar maupun yang salah.",
  },
];

export default function HomePage() {
  return (
    <>
      <section className="bg-linear-to-br from-primary-600 to-brand-navy text-white">
        <div className="mx-auto w-full max-w-6xl px-4 py-12 text-center md:py-20">
          <h1 className="text-4xl leading-[1.1] font-extrabold sm:text-5xl">
            Kerjakan soalnya, pahami caranya.
          </h1>
          <p className="mx-auto mt-5 max-w-2xl text-lg leading-relaxed text-primary-100">
            Latihan matematika untuk kelas 7, 8, dan 9. Mulai dari soal mudah sampai HOTS, dan
            setiap soal punya pembahasan langkah demi langkah.
          </p>
          <div className="mt-8 flex flex-wrap justify-center gap-3">
            <Link
              href="/daftar"
              className={buttonClasses(
                "primary",
                "lg",
                "bg-white text-primary-700 hover:bg-primary-50 active:bg-primary-100",
              )}
            >
              Daftar gratis
            </Link>
            <Link
              href="/masuk"
              className={buttonClasses(
                "secondary",
                "lg",
                "border-white bg-transparent text-white hover:bg-white/10 active:bg-white/20",
              )}
            >
              Masuk
            </Link>
          </div>
          <div className="mx-auto mt-12 max-w-2xl text-left">
            <p className="mb-3 text-center text-sm font-semibold text-primary-100">
              Coba satu soal dulu:
            </p>
            <SampleQuestion />
          </div>
        </div>
      </section>

      <section aria-labelledby="cara-belajar" className="mx-auto w-full max-w-6xl px-4 py-14">
        <h2 id="cara-belajar" className="section-title text-2xl sm:text-3xl">
          Cara belajarnya
        </h2>
        <ol className="mt-8 grid gap-4 md:grid-cols-3">
          {STEPS.map((step, i) => (
            <li
              key={step.title}
              className="rounded-card border border-slate-200 bg-card p-6 text-center shadow-card"
            >
              <p className="text-sm font-bold text-primary-500">Langkah {i + 1}</p>
              <h3 className="mt-1 text-lg font-bold text-slate-900">{step.title}</h3>
              <p className="mx-auto mt-2 max-w-[38ch] text-slate-700">{step.body}</p>
            </li>
          ))}
        </ol>
      </section>
    </>
  );
}
