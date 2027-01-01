package seed

func grade9() []Chapter {
	return []Chapter{
		{Grade: 9, Title: "Bilangan Berpangkat", Subchapters: []Subchapter{
			{Title: "Perpangkatan dan Bentuk Akar", Video: true,
				Summary: `Sifat pangkat: $a^m \times a^n = a^{m+n}$ dan $(a^m)^n=a^{mn}$. Bentuk akar: $\sqrt{ab}=\sqrt{a}\sqrt{b}$.`,
				Questions: []Question{
					q("EASY", `Nilai $2^3 \times 2^2$ adalah ...`, `$32$|$64$|$12$|$16$`, 0, `$2^{3+2}=2^5=32$.`),
					q("EASY", `Nilai $\sqrt{144}$ adalah ...`, `$14$|$12$|$11$|$13$`, 1, `$12^2=144$.`),
					q("MEDIUM", `Bentuk sederhana $\sqrt{50}$ adalah ...`, `$2\sqrt{5}$|$10\sqrt{5}$|$5\sqrt{2}$|$25\sqrt{2}$`, 2, `$\sqrt{25\times2}=5\sqrt{2}$.`),
					q("MEDIUM", `Nilai $(3^2)^3 \div 3^4$ adalah ...`, `$3$|$27$|$81$|$9$`, 3, `$3^6\div3^4=3^2=9$.`),
					q("HOTS", `Nilai $\sqrt{12}+\sqrt{27}-\sqrt{3}$ adalah ...`, `$4\sqrt{3}$|$6\sqrt{3}$|$\sqrt{36}$|$5\sqrt{3}$`, 0, `$2\sqrt3+3\sqrt3-\sqrt3=4\sqrt3$.`),
					q("HOTS", `Bakteri membelah dua setiap 20 menit. Mula-mula 5 bakteri. Setelah 2 jam jumlahnya ...`, `$160$|$320$|$60$|$640$`, 1, `Ada 6 pembelahan: $5\times2^6=320$.`),
					draft(q("EASY", `Nilai $7^0$ adalah ...`, `$0$|$1$|$7$|$70$`, 1, `$a^0=1$ untuk $a\neq0$.`)),
				}},
		}},
		{Grade: 9, Title: "Fungsi dan Persamaan Kuadrat", Subchapters: []Subchapter{
			{Title: "Persamaan Kuadrat",
				Summary: `Bentuk umum $ax^2+bx+c=0$. Jika akarnya $p$ dan $q$: $p+q=-\frac{b}{a}$, $pq=\frac{c}{a}$.`,
				Questions: []Question{
					q("EASY", `Akar-akar $x^2 - 9 = 0$ adalah ...`, `$\pm 3$|$\pm 9$|hanya $3$|$0$ dan $9$`, 0, `$x^2=9$, $x=\pm3$.`),
					q("EASY", `Nilai $a$, $b$, $c$ pada $2x^2-3x+1=0$ adalah ...`, `$2, 3, 1$|$2, -3, 1$|$-3, 2, 1$|$2, -3, -1$`, 1, `$a=2$, $b=-3$, $c=1$.`),
					q("MEDIUM", `Akar-akar $x^2+2x-8=0$ adalah ...`, `$4$ dan $-2$|$8$ dan $-1$|$2$ dan $-4$|$-2$ dan $-4$`, 2, `$(x+4)(x-2)=0$.`),
					q("MEDIUM", `Diskriminan $x^2-4x+4=0$ adalah ...`, `$8$|$16$|$32$|$0$`, 3, `$D=b^2-4ac=16-16=0$.`),
					q("HOTS", `Akar-akar persamaan $x^2 - 5x + 6 = 0$ adalah $p$ dan $q$. Nilai $p^2 + q^2$ adalah ...`,
						`$11$|$13$|$25$|$37$`, 1, `$p+q=5$, $pq=6$, sehingga $p^2+q^2=(p+q)^2-2pq=25-12=13$.`),
					q("HOTS", `Luas persegi panjang 48 cm², panjangnya 2 cm lebih dari lebarnya. Lebarnya ...`, `$6$ cm|$8$ cm|$4$ cm|$12$ cm`, 0, `$l(l+2)=48$, $(l+8)(l-6)=0$, maka $l=6$.`),
					draft(q("EASY", `Pangkat tertinggi pada persamaan kuadrat adalah ...`, `$1$|$2$|$3$|$4$`, 1, `Persamaan kuadrat berderajat dua.`)),
				}},
		}},
	}
}
