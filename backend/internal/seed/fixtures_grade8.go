package seed

func withImage(x Question) Question { x.Image = true; return x }

func grade8() []Chapter {
	return []Chapter{
		{Grade: 8, Title: "Geometri", Subchapters: []Subchapter{
			{Title: "Teorema Pythagoras", TimeLimitMinutes: 10, Video: true,
				Summary: `Pada segitiga siku-siku berlaku $$c^2 = a^2 + b^2$$ dengan $c$ sisi miring.`,
				Questions: []Question{
					q("EASY", `Sisi siku-siku sebuah segitiga $3$ cm dan $4$ cm. Panjang sisi miringnya ...`, `$5$ cm|$6$ cm|$7$ cm|$25$ cm`, 0, `$\sqrt{9+16}=5$ cm.`),
					withImage(q("EASY", `Perhatikan segitiga siku-siku pada gambar. Jika alasnya $12$ cm dan tingginya $5$ cm, sisi miringnya ...`,
						`$13$ cm|$17$ cm|$7$ cm|$15$ cm`, 0, `$\sqrt{144+25}=\sqrt{169}=13$ cm.`)),
					q("MEDIUM", `Sebuah segitiga siku-siku memiliki sisi siku-siku $6\text{ cm}$ dan $8\text{ cm}$. Panjang sisi miringnya adalah ...`,
						`$7\text{ cm}$|$10\text{ cm}$|$12\text{ cm}$|$14\text{ cm}$`, 1, `$$c^2 = 6^2 + 8^2 = 36 + 64 = 100 \Rightarrow c = \sqrt{100} = 10\text{ cm}$$`),
					q("MEDIUM", `Sisi miring $17$ cm dan salah satu sisi siku-siku $8$ cm. Sisi lainnya ...`, `$9$ cm|$12$ cm|$15$ cm|$25$ cm`, 2, `$\sqrt{289-64}=\sqrt{225}=15$ cm.`),
					q("HOTS", `Tangga $10$ m bersandar di tembok, kaki tangga $6$ m dari tembok. Tinggi ujung tangga ...`, `$4$ m|$8$ m|$12$ m|$16$ m`, 1, `$\sqrt{100-36}=8$ m.`),
					q("HOTS", `Panjang diagonal persegi panjang $24$ cm $\times$ $7$ cm adalah ...`, `$31$ cm|$17$ cm|$26$ cm|$25$ cm`, 3, `$\sqrt{576+49}=\sqrt{625}=25$ cm.`),
					draft(q("EASY", `Tripel Pythagoras di antara pilihan berikut adalah ...`, `$5, 12, 13$|$2, 3, 4$|$4, 5, 6$|$6, 7, 8$`, 0, `$25+144=169$.`)),
				}},
		}},
		{Grade: 8, Title: "Aljabar", Subchapters: []Subchapter{
			{Title: "Sistem Persamaan Linear Dua Variabel",
				Summary: `SPLDV berbentuk $ax+by=c$ dan $px+qy=r$. Selesaikan dengan substitusi atau eliminasi.`,
				Questions: []Question{
					q("EASY", `Jika $x+y=10$ dan $x=4$, nilai $y$ adalah ...`, `$4$|$6$|$10$|$14$`, 1, `$y=10-4=6$.`),
					q("EASY", `Penyelesaian $x+y=5$ dan $x-y=1$ adalah ...`, `$(2,3)$|$(4,1)$|$(3,2)$|$(1,4)$`, 2, `Jumlahkan: $2x=6$, $x=3$, $y=2$.`),
					q("MEDIUM", `Jika $2x+y=11$ dan $x-y=1$, nilai $x+y$ adalah ...`, `$7$|$4$|$3$|$8$`, 0, `$3x=12$, $x=4$, $y=3$, jadi $x+y=7$.`),
					q("MEDIUM", `Jika $3x+2y=16$ dan $x=2y$, nilai $x$ adalah ...`, `$2$|$8$|$6$|$4$`, 3, `$6y+2y=16$, $y=2$, $x=4$.`),
					q("HOTS", `Harga 2 buku dan 3 pensil Rp13.000; 1 buku dan 2 pensil Rp7.500. Harga 1 buku ...`,
						`Rp3.500|Rp2.000|Rp4.000|Rp5.000`, 0, `$2b+3p=13000$ dan $b+2p=7500$. Maka $p=2000$, $b=3500$.`),
					q("HOTS", `Di parkiran ada 30 kendaraan (motor dan mobil) dengan 84 roda. Banyak mobil ...`, `$18$|$12$|$10$|$15$`, 1, `$m+c=30$, $2m+4c=84$, maka $2c=24$, $c=12$.`),
					draft(q("EASY", `Banyak variabel pada SPLDV adalah ...`, `$1$|$2$|$3$|$4$`, 1, `Sesuai namanya, dua variabel.`)),
				}},
		}},
	}
}
