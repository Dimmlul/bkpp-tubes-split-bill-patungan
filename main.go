package main

import "fmt"

func main() {
	var mode, nama string
	var jumlah, i int
	var harga, total, pajak, diskon, bayar float64
	var adaPajak, lanjut bool

	lanjut = true

	for lanjut {
		fmt.Print("Mode (bagiRata / perItem): ")
		fmt.Scan(&mode)
		for mode != "bagiRata" && mode != "perItem" {
			fmt.Print("Mode salah. Ketik bagiRata atau perItem: ")
			fmt.Scan(&mode)
		}

		fmt.Print("Jumlah orang: ")
		fmt.Scan(&jumlah)
		for jumlah <= 0 {
			fmt.Print("Minimal 1 orang: ")
			fmt.Scan(&jumlah)
		}

		fmt.Print("Pakai pajak 10%? (true/false): ")
		fmt.Scan(&adaPajak)

		fmt.Print("Nominal diskon (0 jika tidak ada): ")
		fmt.Scan(&diskon)
		for diskon < 0 {
			fmt.Print("Diskon tidak boleh minus: ")
			fmt.Scan(&diskon)
		}

		if mode == "bagiRata" {
			fmt.Print("Total tagihan: ")
			fmt.Scan(&total)
			for total <= 0 {
				fmt.Print("Total harus > 0: ")
				fmt.Scan(&total)
			}

			pajak = 0
			if adaPajak {
				pajak = total * 0.10
			}

			total = total + pajak - diskon
			if total < 0 {
				total = 0
			}

			bayar = total / float64(jumlah)
			fmt.Println("Total akhir:", total)
			fmt.Println("Bayar per orang:", bayar)

		} else {
			i = 1
			total = 0
			for i <= jumlah {
				fmt.Print("Nama: ")
				fmt.Scan(&nama)
				fmt.Print("Harga pesanan: ")
				fmt.Scan(&harga)
				for harga < 0 {
					fmt.Print("Harga tidak boleh minus: ")
					fmt.Scan(&harga)
				}

				pajak = 0
				if adaPajak {
					pajak = harga * 0.10
				}

				bayar = harga + pajak - (diskon / float64(jumlah))
				if bayar < 0 {
					bayar = 0
				}

				fmt.Println("Tagihan", nama, ":", bayar)
				total = total + bayar
				i = i + 1
			}
			fmt.Println("Total semua tagihan:", total)
		}

		fmt.Print("Hitung lagi? (true/false): ")
		fmt.Scan(&lanjut)
	}
}
