package seed

func grade7() []Chapter {
	return []Chapter{
		{Grade: 7, Title: "Bilangan dan Aljabar", Subchapters: []Subchapter{
			{Title: "Bilangan Bulat", Video: true,
				Summary: `Bilangan bulat terdiri atas negatif, nol, dan positif. Ingat: $(-a)\times(-b)=ab$ dan $a-(-b)=a+b$.`,
				Questions: []Question{
					q("EASY", `Hasil dari $-7 + 12$ adalah ...`, `$-19$|$-5$|$5$|$19$`, 2, `$-7+12=12-7=5$.`),
					q("EASY", `Hasil dari $8 - (-3)$ adalah ...`, `$5$|$11$|$-11$|$-5$`, 1, `$8-(-3)=8+3=11$.`),
					q("MEDIUM", `Hasil dari $(-6)\times 4 + 30$ adalah ...`, `$6$|$54$|$-54$|$-6$`, 0, `$(-6)\times4=-24$, lalu $-24+30=6$.`),
					q("MEDIUM", `Hasil dari $-48 \div 6 - 5$ adalah ...`, `$-3$|$3$|$13$|$-13$`, 3, `$-48\div6=-8$, lalu $-8-5=-13$.`),
					q("HOTS", `Suhu awal ruang pendingin $-4^\circ$C, turun $3^\circ$C setiap 10 menit. Suhu setelah 40 menit adalah ...`,
						`$-16^\circ$C|$-12^\circ$C|$8^\circ$C|$-7^\circ$C`, 0, `Ada 4 kali penurunan: $-4-4\times3=-16^\circ$C.`),
					q("HOTS", `Tes berisi 20 soal: benar bernilai 4, salah $-1$, kosong 0. Ani menjawab 15 benar dan 3 salah. Nilainya ...`,
						`$60$|$57$|$55$|$63$`, 1, `$15\times4+3\times(-1)=60-3=57$.`),
					draft(q("EASY", `Lawan dari $-9$ adalah ...`, `$9$|$-9$|$0$|$\frac{1}{9}$`, 0, `Lawan $a$ adalah $-a$, jadi $9$.`)),
				}},
			{Title: "Bentuk Aljabar", HideAnswers: true,
				Summary: `Suku sejenis punya variabel dan pangkat sama: $3x+5x=8x$. Sifat distributif: $a(b+c)=ab+ac$.`,
				Questions: []Question{
					q("EASY", `Bentuk sederhana dari $4x + 3x$ adalah ...`, `$7x$|$12x$|$7x^2$|$x$`, 0, `Suku sejenis: $(4+3)x=7x$.`),
					q("EASY", `Koefisien $y$ pada $2x - 5y + 7$ adalah ...`, `$2$|$5$|$-5$|$7$`, 2, `Suku yang memuat $y$ adalah $-5y$.`),
					q("MEDIUM", `Hasil dari $3(2a - 4) + 5a$ adalah ...`, `$11a-4$|$11a-12$|$6a-12$|$a-12$`, 1, `$6a-12+5a=11a-12$.`),
					q("MEDIUM", `Jika $x = -2$, nilai $x^2 - 3x$ adalah ...`, `$-2$|$2$|$-10$|$10$`, 3, `$(-2)^2-3(-2)=4+6=10$.`),
					q("HOTS", `Persegi panjang berukuran $(x+3)$ cm dan $x$ cm memiliki keliling 26 cm. Luasnya ...`,
						`40 cm²|30 cm²|54 cm²|70 cm²`, 0, `$2(2x+3)=26$, maka $x=5$. Luas $=8\times5=40$ cm².`),
					q("HOTS", `Hasil dari $(2x+1)(x-3)$ adalah ...`, `$2x^2-5x-3$|$2x^2+5x-3$|$2x^2-7x-3$|$2x^2-5x+3$`, 0, `$2x^2-6x+x-3=2x^2-5x-3$.`),
					draft(q("EASY", `Banyak suku pada $3p + 2q - 1$ adalah ...`, `$1$|$2$|$3$|$4$`, 2, `Sukunya $3p$, $2q$, dan $-1$.`)),
				}},
			{Title: "Himpunan", Draft: true,
				Summary: `Himpunan adalah kumpulan objek yang terdefinisi jelas, misalnya $A=\{1,2,3\}$.`},
		}},
	}
}
