# Aplikasi Split Bill / Patungan (CLI)

Tugas Proyek Mata Kuliah **Berpikir Komputasional dan Pengenalan Pemrograman (BKPP)**  
Prodi S1 Teknologi Informasi — TA 2026/2027 Semester Ganjil

## Anggota Kelompok
* **MUHAMMAD AZRIEL AL THAREQ** - `(103032600095)`
* **DIMAS PRADIPTA MULYA** - `(103032600077)`

## Deskripsi Proyek
Aplikasi berbasis antarmuka teks (*Command Line Interface*) yang dibuat menggunakan bahasa Go tanpa *library* tambahan (hanya menggunakan `fmt`) untuk menghitung pembagian tagihan (*split bill*) secara akurat.

### Fitur & Validasi Program
* **Dua Mode Pembagian:**
  * `bagiRata`: Membagi total akhir tagihan secara merata kepada seluruh anggota.
  * `perItem`: Menghitung tagihan masing-masing anggota sesuai harga pesanan tiap individu.
* **Perhitungan Tambahan:** Opsi penambahan pajak 10% dan pemotongan nominal diskon/voucher.
* **Penanganan Error (Validasi Input):** Mencegah kesalahan input seperti mode yang tidak sesuai, jumlah orang $\le 0$, serta nominal harga/total/diskon bernilai negatif dengan meminta pengguna mengisi ulang input yang valid.

## Cara Menjalankan Program
1. Pastikan Go sudah terpasang di perangkat.
2. Buka terminal pada folder proyek ini, lalu jalankan perintah:
   ```bash
   go run main.go