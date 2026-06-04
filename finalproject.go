package main

import "fmt"

// KAMUS GLOBAL

const NMAXMEJA int = 100
const NMAXRESERVASI int = 100

// Tipe bentukan untuk data meja restoran
type Meja struct {
	kodeMeja  int
	kapasitas int
	status    string
}

// Tipe array untuk menyimpan banyak data meja
type TabMeja [NMAXMEJA]Meja

// Tipe bentukan untuk data reservasi
type Reservasi struct {
	kodeReservasi int
	namaPelanggan string
	jumlahOrang   int
	kodeMeja      int
}

// Tipe array untuk menyimpan banyak data reservasi
type TabReservasi [NMAXRESERVASI]Reservasi

func main() {
	// KAMUS LOKAL

	// Array utama untuk menyimpan data meja
	var dataMeja TabMeja

	// Array utama untuk menyimpan data reservasi
	var dataReservasi TabReservasi

	// Banyak data meja yang sudah tersimpan
	var nMeja int

	// Banyak data reservasi yang sudah tersimpan
	var nReservasi int

	// Variabel pilihan menu utama
	var pilihanUtama int

	// Variabel pilihan submenu manajemen kursi/meja
	var pilihanManajemen int

	// Variabel pilihan submenu reservasi
	var pilihanReservasi int

	// Variabel pilihan submenu laporan
	var pilihanLaporan int

	// Inisialisasi awal jumlah data
	nMeja = 0
	nReservasi = 0
	pilihanUtama = 0
	
	// Mengisi data awal meja yang sudah tersedia di café
	isiDataAwalMeja(&dataMeja, &nMeja)

	// ALGORITMA PROGRAM UTAMA

	for pilihanUtama != 4 {
		fmt.Println("======================================")
		fmt.Println(" APLIKASI RESERVASI MEJA RESTORAN")
		fmt.Println("======================================")
		fmt.Println("1. Manajemen Kursi / Meja")
		fmt.Println("2. Reservasi Meja")
		fmt.Println("3. Laporan Data Meja")
		fmt.Println("4. Keluar")
		fmt.Print("Pilih menu: ")
		fmt.Scan(&pilihanUtama)

		if pilihanUtama == 1 {
			pilihanManajemen = 0

			for pilihanManajemen != 7 {
				fmt.Println()
				fmt.Println("======================================")
				fmt.Println(" MENU MANAJEMEN KURSI / MEJA")
				fmt.Println("======================================")
				fmt.Println("1. Tambah Data Meja")
				fmt.Println("2. Hapus Data Meja")
				fmt.Println("3. Cari Data Meja")
				fmt.Println("4. Update Data Meja")
				fmt.Println("5. Urutkan Meja Berdasarkan Kapasitas")
				fmt.Println("6. Tampilkan Daftar Data Meja")
				fmt.Println("7. Kembali ke Menu Utama")
				fmt.Print("Pilih menu: ")
				fmt.Scan(&pilihanManajemen)

				if pilihanManajemen == 1 {
					tambahDataMeja(&dataMeja, &nMeja)

				} else if pilihanManajemen == 2 {
					hapusDataMeja(&dataMeja, &nMeja)

				} else if pilihanManajemen == 3 {
					cariDataMeja(&dataMeja, nMeja)

				} else if pilihanManajemen == 4 {
					updateDataMeja(&dataMeja, nMeja)

				} else if pilihanManajemen == 5 {
					selectionSortMeja(&dataMeja, nMeja)

				} else if pilihanManajemen == 6 {
					tampilDataMeja(&dataMeja, nMeja)
					
				} else if pilihanManajemen == 7 {
					fmt.Println("Kembali ke menu utama.")

				} else {
					fmt.Println("Pilihan tidak valid.")
				}
			}

		} else if pilihanUtama == 2 {
			pilihanReservasi = 0

			for pilihanReservasi != 6 {
				fmt.Println()
				fmt.Println("======================================")
				fmt.Println(" MENU RESERVASI MEJA")
				fmt.Println("======================================")
				fmt.Println("1. Cari Meja Tersedia Berdasarkan Kapasitas")
				fmt.Println("2. Buat Reservasi")
				fmt.Println("3. Batalkan Reservasi")
				fmt.Println("4. Urutkan Reservasi Berdasarkan Jumlah Orang")
				fmt.Println("5. Tampilkan Data Reservasi")
				fmt.Println("6. Kembali ke Menu Utama")
				fmt.Print("Pilih menu: ")
				fmt.Scan(&pilihanReservasi)

				if pilihanReservasi == 1 {
					// Nanti sisipkan subprogram searching meja tersedia di bagian ini
					fmt.Println("Fitur cari meja tersedia belum dibuat.")

				} else if pilihanReservasi == 2 {
					// Nanti sisipkan subprogram buat reservasi di bagian ini
					fmt.Println("Fitur buat reservasi belum dibuat.")

				} else if pilihanReservasi == 3 {
					// Nanti sisipkan subprogram batalkan reservasi di bagian ini
					fmt.Println("Fitur batalkan reservasi belum dibuat.")

				} else if pilihanReservasi == 4 {
					// Nanti sisipkan subprogram batalkan reservasi di bagian ini
					fmt.Println("Fitur batalkan reservasi belum dibuat.")

				}else if pilihanReservasi == 5 {
					// Nanti sisipkan subprogram tampil data reservasi di bagian ini
					fmt.Println("Fitur tampil data reservasi belum dibuat.")

				} else if pilihanReservasi == 6 {
					fmt.Println("Kembali ke menu utama.")

				} else {
					fmt.Println("Pilihan tidak valid.")
				}
			}

		} else if pilihanUtama == 3 {
			pilihanLaporan = 0

			for pilihanLaporan != 5 {
				fmt.Println()
				fmt.Println("======================================")
				fmt.Println(" MENU LAPORAN DATA MEJA")
				fmt.Println("======================================")
				fmt.Println("1. Tampilkan Jumlah Meja Tersedia")
				fmt.Println("2. Tampilkan Jumlah Meja Dipesan")
				fmt.Println("3. Tampilkan Meja dengan Kapasitas Terbesar")
				fmt.Println("4. Tampilkan Meja dengan Kapasitas Terkecil")
				fmt.Println("5. Kembali ke Menu Utama")
				fmt.Print("Pilih menu: ")
				fmt.Scan(&pilihanLaporan)

				if pilihanLaporan == 1 {
					// Nanti sisipkan subprogram hitung meja tersedia di bagian ini
					fmt.Println("Fitur jumlah meja tersedia belum dibuat.")

				} else if pilihanLaporan == 2 {
					// Nanti sisipkan subprogram hitung meja dipesan di bagian ini
					fmt.Println("Fitur jumlah meja dipesan belum dibuat.")

				} else if pilihanLaporan == 3 {
					// Nanti sisipkan subprogram nilai ekstrim maksimum di bagian ini
					fmt.Println("Fitur kapasitas terbesar belum dibuat.")

				} else if pilihanLaporan == 4 {
					// Nanti sisipkan subprogram nilai ekstrim minimum di bagian ini
					fmt.Println("Fitur kapasitas terkecil belum dibuat.")

				} else if pilihanLaporan == 5 {
					fmt.Println("Kembali ke menu utama.")

				} else {
					fmt.Println("Pilihan tidak valid.")
				}
			}

		} else if pilihanUtama == 4 {
			fmt.Println()
			fmt.Println("Program selesai. Terima kasih.")

		} else {
			fmt.Println("Pilihan tidak valid.")
		}

		fmt.Println()
	}

	// Baris di bawah ini hanya agar variabel utama tidak dianggap tidak digunakan
	// Nanti dapat dihapus jika dataMeja dan dataReservasi sudah dipakai pada subprogram
	_ = dataMeja
	_ = dataReservasi
	_ = nMeja
	_ = nReservasi
}
//Data awal
func isiDataAwalMeja(T *TabMeja, n *int) {
	// KAMUS LOKAL

	// Tidak ada variabel lokal

	// ALGORITMA

	T[0].kodeMeja = 101
	T[0].kapasitas = 2
	T[0].status = "tersedia"

	T[1].kodeMeja = 102
	T[1].kapasitas = 2
	T[1].status = "tersedia"

	T[2].kodeMeja = 103
	T[2].kapasitas = 2
	T[2].status = "dipesan"

	T[3].kodeMeja = 104
	T[3].kapasitas = 4
	T[3].status = "tersedia"

	T[4].kodeMeja = 105
	T[4].kapasitas = 4
	T[4].status = "tersedia"

	T[5].kodeMeja = 106
	T[5].kapasitas = 4
	T[5].status = "dipesan"

	T[6].kodeMeja = 107
	T[6].kapasitas = 4
	T[6].status = "tersedia"

	T[7].kodeMeja = 108
	T[7].kapasitas = 4
	T[7].status = "tersedia"

	T[8].kodeMeja = 109
	T[8].kapasitas = 6
	T[8].status = "tersedia"

	T[9].kodeMeja = 110
	T[9].kapasitas = 6
	T[9].status = "dipesan"

	T[10].kodeMeja = 111
	T[10].kapasitas = 6
	T[10].status = "tersedia"

	T[11].kodeMeja = 112
	T[11].kapasitas = 6
	T[11].status = "tersedia"

	T[12].kodeMeja = 113
	T[12].kapasitas = 8
	T[12].status = "tersedia"

	T[13].kodeMeja = 114
	T[13].kapasitas = 8
	T[13].status = "dipesan"

	T[14].kodeMeja = 115
	T[14].kapasitas = 8
	T[14].status = "tersedia"

	T[15].kodeMeja = 116
	T[15].kapasitas = 10
	T[15].status = "tersedia"

	T[16].kodeMeja = 117
	T[16].kapasitas = 10
	T[16].status = "dipesan"

	T[17].kodeMeja = 118
	T[17].kapasitas = 12
	T[17].status = "tersedia"

	T[18].kodeMeja = 119
	T[18].kapasitas = 4
	T[18].status = "tersedia"

	T[19].kodeMeja = 120
	T[19].kapasitas = 6
	T[19].status = "tersedia"

	*n = 20
}


// 1.1 Tambah data meja
func tambahDataMeja(T *TabMeja, n *int) {
	// KAMUS LOKAL

	var kode int
	var kapasitas int
	var posisi int

	// ALGORITMA

	fmt.Println()
	fmt.Println("======================================")
	fmt.Println(" TAMBAH DATA MEJA")
	fmt.Println("======================================")

	if *n >= NMAXMEJA {
		fmt.Println("Data meja sudah penuh.")
	} else {
		fmt.Print("Masukkan kode meja     : ")
		fmt.Scan(&kode)

		// Mengecek apakah kode meja sudah ada atau belum
		posisi = cariIndexMeja(T, *n, kode)

		if posisi != -1 {
			fmt.Println("Data meja dengan kode tersebut sudah ada.")
			fmt.Println("Data tidak ditambahkan.")
		} else {
			fmt.Print("Masukkan kapasitas meja: ")
			fmt.Scan(&kapasitas)

			T[*n].kodeMeja = kode
			T[*n].kapasitas = kapasitas
			T[*n].status = "tersedia"

			*n = *n + 1

			fmt.Println("Data meja berhasil ditambahkan.")
		}
	}
}

//pencarian meja (searching)
func cariIndexMeja(T *TabMeja, n int, kode int) int {
	// KAMUS LOKAL

	// Variabel indeks untuk melakukan pencarian satu per satu
	var i int

	// Variabel untuk menyimpan posisi data yang ditemukan
	var ketemu int

	// ALGORITMA

	// Nilai -1 berarti data belum ditemukan
	ketemu = -1

	// Pencarian dilakukan selama data belum ditemukan dan indeks belum melewati jumlah data
	i = 0
	for i < n && ketemu == -1 {
		if T[i].kodeMeja == kode {
			ketemu = i
		}

		i = i + 1
	}

	// Mengembalikan indeks data jika ditemukan, atau -1 jika tidak ditemukan
	return ketemu
}
//hapus data  meja
func hapusDataMeja(T *TabMeja, n *int) {
	// KAMUS LOKAL

	// Variabel untuk menyimpan kode meja yang ingin dihapus
	var kode int

	// Variabel untuk menyimpan indeks data meja yang ditemukan
	var posisi int

	// Variabel untuk proses pergeseran data
	var i int

	// ALGORITMA

	fmt.Println()
	fmt.Println("======================================")
	fmt.Println(" HAPUS DATA MEJA")
	fmt.Println("======================================")

	// Mengecek apakah data meja masih kosong
	if *n == 0 {
		fmt.Println("Data meja masih kosong.")
	} else {
		// Input kode meja yang ingin dihapus
		fmt.Print("Masukkan kode meja yang ingin dihapus: ")
		fmt.Scan(&kode)

		// Mencari posisi meja berdasarkan kode meja
		posisi = cariIndexMeja(T, *n, kode)

		// Jika posisi bernilai -1, artinya data tidak ditemukan
		if posisi == -1 {
			fmt.Println("Data meja tidak ditemukan.")
		} else {
			// Menggeser data setelah posisi yang dihapus ke kiri
			i = posisi

			for i <= *n-2 {
				T[i] = T[i+1]
				i = i + 1
			}

			// Mengosongkan data terakhir setelah proses geser
			T[*n-1].kodeMeja = 0
			T[*n-1].kapasitas = 0
			T[*n-1].status = ""


			// Jumlah data meja dikurangi satu
			*n = *n - 1

			fmt.Println("Data meja berhasil dihapus.")
		}
	}
}
//cari data meja
func cariDataMeja(T *TabMeja, n int) {
	// KAMUS LOKAL

	var kode int
	var posisi int

	// ALGORITMA

	fmt.Println()
	fmt.Println("======================================")
	fmt.Println(" CARI DATA MEJA")
	fmt.Println("======================================")

	if n == 0 {
		fmt.Println("Data meja masih kosong.")
	} else {
		fmt.Print("Masukkan kode meja yang dicari: ")
		fmt.Scan(&kode)

		posisi = cariIndexMeja(T, n, kode)

		if posisi == -1 {
			fmt.Println("Data meja tidak ditemukan.")
		} else {
			fmt.Println()
			fmt.Println("Data meja ditemukan.")
			fmt.Println("--------------------------------------")
			fmt.Println("Kode Meja :", T[posisi].kodeMeja)
			fmt.Println("Kapasitas :", T[posisi].kapasitas, "kursi")
			fmt.Println("Status    :", T[posisi].status)
			fmt.Println("--------------------------------------")
		}
	}
}

//update data meja
func updateDataMeja(T *TabMeja, n int) {
	// KAMUS LOKAL

	var kode int
	var posisi int
	var kapasitasBaru int
	var statusBaru string
	var pilihanUpdate int

	// ALGORITMA

	fmt.Println()
	fmt.Println("======================================")
	fmt.Println(" UPDATE DATA MEJA")
	fmt.Println("======================================")

	if n == 0 {
		fmt.Println("Data meja masih kosong.")
	} else {
		fmt.Print("Masukkan kode meja yang ingin diupdate: ")
		fmt.Scan(&kode)

		posisi = cariIndexMeja(T, n, kode)

		if posisi == -1 {
			fmt.Println("Data meja tidak ditemukan.")
		} else {
			fmt.Println()
			fmt.Println("Data meja ditemukan.")
			fmt.Println("--------------------------------------")
			fmt.Println("Kode Meja :", T[posisi].kodeMeja)
			fmt.Println("Kapasitas :", T[posisi].kapasitas, "kursi")
			fmt.Println("Status    :", T[posisi].status)
			fmt.Println("--------------------------------------")

			fmt.Println()
			fmt.Println("Pilih data yang ingin diupdate:")
			fmt.Println("1. Kapasitas Meja")
			fmt.Println("2. Status Meja")
			fmt.Println("3. Kapasitas dan Status Meja")
			fmt.Println("4. Kembali")
			fmt.Print("Pilih menu: ")
			fmt.Scan(&pilihanUpdate)

			if pilihanUpdate == 1 {
				fmt.Print("Masukkan kapasitas baru: ")
				fmt.Scan(&kapasitasBaru)

				T[posisi].kapasitas = kapasitasBaru

				fmt.Println("Kapasitas meja berhasil diupdate.")

			} else if pilihanUpdate == 2 {
				fmt.Print("Masukkan status baru tersedia/dipesan: ")
				fmt.Scan(&statusBaru)

				T[posisi].status = statusBaru

				fmt.Println("Status meja berhasil diupdate.")

			} else if pilihanUpdate == 3 {
				fmt.Print("Masukkan kapasitas baru: ")
				fmt.Scan(&kapasitasBaru)

				fmt.Print("Masukkan status baru tersedia/dipesan: ")
				fmt.Scan(&statusBaru)

				T[posisi].kapasitas = kapasitasBaru
				T[posisi].status = statusBaru

				fmt.Println("Kapasitas dan status meja berhasil diupdate.")

			} else if pilihanUpdate == 4 {
				fmt.Println("Update data meja dibatalkan.")

			} else {
				fmt.Println("Pilihan update tidak valid.")
			}
		}
	}
}

//mengurutkan data meja berdasar kapasitas
func selectionSortMeja(T *TabMeja, n int) {
	// KAMUS LOKAL

	var pass int
	var idx int
	var i int
	var temp Meja

	// ALGORITMA

	fmt.Println()
	fmt.Println("======================================")
	fmt.Println(" URUTKAN MEJA BERDASARKAN KAPASITAS")
	fmt.Println("======================================")

	if n == 0 {
		fmt.Println("Data meja masih kosong.")
	} else {
		for pass = 1; pass <= n-1; pass++ {
			idx = pass - 1

			for i = pass; i <= n-1; i++ {
				if T[idx].kapasitas > T[i].kapasitas {
					idx = i
				}
			}

			temp = T[pass-1]
			T[pass-1] = T[idx]
			T[idx] = temp
		}

		fmt.Println("Data meja berhasil diurutkan berdasarkan kapasitas dari kecil ke besar.")
	}
}
//menampilkan data meja
func tampilDataMeja(T *TabMeja, n int) {
	// KAMUS LOKAL

	var i int
	var garis string

	// ALGORITMA

	garis = "------------------------------------------------------"

	fmt.Println()
	fmt.Println("======================================================")
	fmt.Println(" DAFTAR DATA MEJA")
	fmt.Println("======================================================")

	if n == 0 {
		fmt.Println("Data meja masih kosong.")
	} else {
		fmt.Println(garis)
		fmt.Printf("%-3s | %-9s | %-13s | %-10s\n", "No", "Kode Meja", "Kapasitas", "Status")
		fmt.Println(garis)

		i = 0
		for i < n {
			fmt.Printf("%-3d | %-9d | %-3d %-9s | %-10s\n", i+1, T[i].kodeMeja, T[i].kapasitas, "kursi", T[i].status)
			i = i + 1
		}

		fmt.Println(garis)
		fmt.Println("Jumlah data meja:", n)
	}
}

