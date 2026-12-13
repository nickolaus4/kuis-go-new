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
      <section className="border-b border-slate-200 bg-graph-paper">
        <div className="mx-auto grid w-full max-w-6xl items-center gap-10 px-4 py-12 md:grid-cols-12 md:py-20">
          <div className="md:col-span-5">
            <h1 className="text-4xl leading-[1.1] font-extrabold tracking-tight text-primary-700 sm:text-5xl">
              Kerjakan soalnya, pahami caranya.
            </h1>
            <p className="mt-5 max-w-[46ch] text-lg leading-relaxed text-slate-700">
              Latihan matematika untuk kelas 7, 8, dan 9. Mulai dari soal mudah sampai HOTS, dan
              setiap soal punya pembahasan langkah demi langkah.
            </p>
            <div className="mt-8 flex flex-wrap gap-3">
              <Link href="/daftar" className={buttonClasses("primary", "lg")}>
                Daftar gratis
              </Link>
              <Link href="/masuk" className={buttonClasses("secondary", "lg")}>
                Masuk
              </Link>
            </div>
          </div>
          <div className="md:col-span-7 md:pl-6">
            <p className="mb-3 text-sm font-semibold text-slate-600">Coba satu soal dulu:</p>
            <SampleQuestion />
          </div>
        </div>
      </section>

      <section aria-labelledby="cara-belajar" className="mx-auto w-full max-w-6xl px-4 py-14">
        <h2 id="cara-belajar" className="text-2xl font-bold tracking-tight text-primary-700">
          Cara belajarnya
        </h2>
        <ol className="mt-8 grid gap-8 md:grid-cols-3">
          {STEPS.map((step, i) => (
            <li key={step.title} className="border-l-4 border-primary-600 pl-4">
              <p className="text-sm font-bold text-primary-500">Langkah {i + 1}</p>
              <h3 className="mt-1 text-lg font-bold text-slate-900">{step.title}</h3>
              <p className="mt-2 max-w-[38ch] text-slate-700">{step.body}</p>
            </li>
          ))}
        </ol>
      </section>
    </>
  );
}
