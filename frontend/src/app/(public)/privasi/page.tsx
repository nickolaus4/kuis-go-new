import type { Metadata } from "next";

export const metadata: Metadata = { title: "Kebijakan privasi" };

// TEMPLATE — isi halaman ini wajib ditinjau pemilik aplikasi (sebaiknya oleh pihak yang
// memahami UU No. 27 Tahun 2022 tentang Pelindungan Data Pribadi) sebelum rilis.
export default function PrivacyPage() {
  return (
    <article className="mx-auto w-full max-w-3xl px-4 py-12 text-slate-800">
      <h1 className="text-3xl font-extrabold tracking-tight text-primary-700">Kebijakan privasi</h1>
      <p className="mt-3 text-slate-600">
        Halaman ini menjelaskan data apa yang kami simpan saat kamu memakai aplikasi ini, dan untuk
        apa.
      </p>

      <div className="mt-8 space-y-8 leading-relaxed">
        <section>
          <h2 className="text-xl font-bold text-slate-900">Data yang kami simpan</h2>
          <ul className="mt-3 list-disc space-y-1 pl-6">
            <li>Nama, email, dan kelas yang kamu isi saat mendaftar.</li>
            <li>
              Kata sandi dalam bentuk terenkripsi (kami tidak bisa melihat kata sandi aslinya).
            </li>
            <li>Riwayat latihan: soal yang dikerjakan, jawaban, dan skor.</li>
            <li>
              Waktu masuk terakhir, serta jenis perangkat dan alamat IP saat masuk (untuk keamanan
              akun).
            </li>
          </ul>
        </section>

        <section>
          <h2 className="text-xl font-bold text-slate-900">Untuk apa data dipakai</h2>
          <ul className="mt-3 list-disc space-y-1 pl-6">
            <li>Menampilkan latihan sesuai kelas dan mencatat progres belajarmu.</li>
            <li>Menjaga keamanan akun, misalnya mendeteksi percobaan masuk yang mencurigakan.</li>
          </ul>
          <p className="mt-3">
            Kami tidak menjual data dan tidak menampilkan iklan berdasarkan data pribadimu.
          </p>
        </section>

        <section>
          <h2 className="text-xl font-bold text-slate-900">Persetujuan orang tua/wali</h2>
          <p className="mt-3">
            Karena pengguna aplikasi ini adalah siswa SMP, pendaftaran memerlukan persetujuan orang
            tua atau wali. Orang tua/wali dapat meminta data anak ditunjukkan, diperbaiki, atau
            dihapus.
          </p>
        </section>

        <section>
          <h2 className="text-xl font-bold text-slate-900">Video</h2>
          <p className="mt-3">
            Video materi diputar dari YouTube dalam mode privasi yang ditingkatkan
            (youtube-nocookie.com) dan baru dimuat setelah kamu menekan tombol putar.
          </p>
        </section>

        <section>
          <h2 className="text-xl font-bold text-slate-900">Menghubungi kami</h2>
          <p className="mt-3">
            Untuk pertanyaan atau permintaan terkait data, hubungi admin melalui kontak yang
            tercantum di aplikasi.
          </p>
        </section>
      </div>
    </article>
  );
}
