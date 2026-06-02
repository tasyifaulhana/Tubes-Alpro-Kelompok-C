package main

import "fmt"

const NMAX int = 100

type target struct {
	id  int
	namaTugas string
	tanggal string
	progress string
	stress int
	mood int
	kepetingan int
	status string
}

type arrTarget [NMAX]target

func main() {
	var data arrTarget
	var n int
	var pilihan int

	for {
		fmt.Println("=== APLIKASI MINDSTONE ===")
		fmt.Println("1. Tambah Data Target")
		fmt.Println("2. Tampilkan Data Target")
		fmt.Println("3. Ubah Data Target")
		fmt.Println("4. Hapus Data Target")
		fmt.Println("5. Cari Data Sequential Search")
		fmt.Println("6. Cari Data Binary Search")
		fmt.Println("7. Urutkan Berdasarkan Kepentingan")
		fmt.Println("8. Urutkan Berdasarkan Mood")
		fmt.Println("9. Tampilkan Statistik")
		fmt.Println("0. Keluar")
		fmt.Print("Pilih menu: ")
		fmt.Scan(&pilihan)

		if pilihan == 1 {
			tambahData(&data, &n)
		} else if pilihan == 2 {
			tampilkanData(data, n)
		} else if pilihan == 3 {
			ubahData(&data, n)
		} else if pilihan == 4 {
			hapusData(&data, &n)
		} else if pilihan == 5 {
			cariDataSequential(data, n)
		} else if pilihan == 6 {
			cariDataBinary(&data, n)
		} else if pilihan == 7 {
			SelectionSortKepentingan(&data, n)
			fmt.Println("Data telah diurutkan berdasarkan kepentingan.")
		} else if pilihan == 8 {
			InsertionSortMood(&data, n)
			fmt.Println("Data telah diurutkan berdasarkan mood.")
		} else if pilihan == 9 {
			tampilkanStatistik(data, n)
		} else if pilihan == 0 {
			fmt.Println("Terima kasih telah menggunakan aplikasi mindstone!")
			break
		} else {
			fmt.Println("Pilihan tidak valid. Silakan coba lagi.")
		}

		fmt.Println()
		
	}
}

func tambahData(data *arrTarget, n *int) {
	if *n >= NMAX {
		fmt.Println("Data sudah penuh. Tidak dapat menambahkan data baru.")
		return
	}

	fmt.Print("ID: ")
	fmt.Scan(&data[*n].id)
	fmt.Print("Nama Tugas: ")
	fmt.Scan(&data[*n].namaTugas)
	fmt.Print("Tanggal: ")
	fmt.Scan(&data[*n].tanggal)

	for !validTanggal(data[*n].tanggal) {
		fmt.Println("Format tanggal salah. Gunakan format YYYY-MM-DD.")
		fmt.Print("Masukkan tanggal yang ingin dicari (YYYY-MM-DD): ")
		fmt.Scan(&data[*n].tanggal)
	}
	
	fmt.Print("Progress: ")
	fmt.Scan(&data[*n].progress)
	fmt.Print("Skor Stress (1-10): ")
	fmt.Scan(&data[*n].stress)
	fmt.Print("Skor Mood (1-10): ")
	fmt.Scan(&data[*n].mood)
	fmt.Print("Tingkat Kepentingan (1-10): ")
	fmt.Scan(&data[*n].kepetingan)
	fmt.Print("Status (Selesai/Belum): ")
	fmt.Scan(&data[*n].status)

	*n++

	fmt.Println("Data berhasil ditambahkan.")
}

func tampilkanData(data arrTarget, n int) {
	if n == 0 {
		fmt.Println("Tidak ada data untuk ditampilkan.")
		return
	}

	fmt.Println("=== Data Target ===")
	for i := 0; i < n; i++ {
		fmt.Printf("ID: %d\n", data[i].id)
		fmt.Printf("Nama Tugas: %s\n", data[i].namaTugas)
		fmt.Printf("Tanggal: %s\n", data[i].tanggal)
		fmt.Printf("Progress: %s\n", data[i].progress)
		fmt.Printf("Skor Stress: %d\n", data[i].stress)
		fmt.Printf("Skor Mood: %d\n", data[i].mood)
		fmt.Printf("Tingkat Kepentingan: %d\n", data[i].kepetingan)
		fmt.Printf("Status: %s\n", data[i].status)
		fmt.Println("----------------------")
	}
}

func ubahData(data *arrTarget, n int) {
	var idCari int
	var posisi int = -1

	fmt.Print("Masukkan ID target yang ingin diubah: ")
	fmt.Scan(&idCari)

	for i := 0; i < n; i++ {
		if data[i].id == idCari {
			posisi = i
		}
	}

	if posisi == -1 {
		fmt.Println("Data tidak ditemukan.")
		return
	}

	fmt.Print("Nama Tugas Baru: ")
	fmt.Scan(&data[posisi].namaTugas)

	fmt.Print("Tanggal Baru (format YYYY-MM-DD): ")
	fmt.Scan(&data[posisi].tanggal)

	if data[posisi].tanggal != "" {

	fmt.Print("Progress Baru: ")
	fmt.Scan(&data[posisi].progress)

	fmt.Print("Skor Stress Baru (1-10): ")
	fmt.Scan(&data[posisi].stress)

	fmt.Print("Skor Mood Baru (1-10): ")
	fmt.Scan(&data[posisi].mood)	

	fmt.Print("Tingkat Kepentingan Baru (1-10): ")
	fmt.Scan(&data[posisi].kepetingan)

	fmt.Print("Status Baru (Selesai/Belum Selesai): ")
	fmt.Scan(&data[posisi].status)

	fmt.Println("Data berhasil diubah.")
}
 }
func hapusData(data *arrTarget, n *int) {
	var idCari int
	var posisi int = -1

	fmt.Print("Masukkan ID target yang ingin dihapus: ")
	fmt.Scan(&idCari)

	for i := 0; i < *n; i++ {
		if data[i].id == idCari {
			posisi = i
		}
	}

	if posisi == -1 {
		fmt.Println("Data tidak ditemukan.")
		return
	}

	for i := posisi; i < *n-1; i++ {
		data[i] = data[i+1]
	}
	*n--

	fmt.Println("Data berhasil dihapus.")
}

func cariDataSequential(data arrTarget, n int) {
	var namaCari string
	var ditemukan bool = false	

	fmt.Print("Masukkan Nama Tugas yang ingin dicari: ")
	fmt.Scan(&namaCari)

	for i := 0; i < n; i++ {
		if data[i].namaTugas == namaCari {
			fmt.Printf("Data ditemukan:\n")
			fmt.Printf("ID: %d\n", data[i].id)
			fmt.Printf("Tanggal: %s\n", data[i].tanggal)
			fmt.Printf("Progress: %s\n", data[i].progress)
			fmt.Printf("Skor Stress: %d\n", data[i].stress)
			fmt.Printf("Skor Mood: %d\n", data[i].mood)
			fmt.Printf("Tingkat Kepentingan: %d\n", data[i].kepetingan)
			fmt.Printf("Status: %s\n", data[i].status)
			ditemukan = true
		}
	}

	if !ditemukan {
		fmt.Println("Data tidak ditemukan.")
	}
}

func InsertionSortTanggal(data *arrTarget, n int) {
	var i, j int
	var temp target

	for i = 1; i < n; i++ {
		temp = data[i]
		j = i - 1

		for j >= 0 && data[j].tanggal > temp.tanggal {
			data[j+1] = data[j]
			j--
		}
		data[j+1] = temp
	}
}

func BinarySearchTanggal(data arrTarget, n int, tanggalCari string) int {
   var kiri, kanan, tengah int

   kiri = 0
   kanan = n - 1

   for kiri <= kanan {
	  tengah = (kiri + kanan) / 2
	  
	  if data[tengah].tanggal == tanggalCari {
		return tengah
	  } else if tanggalCari < data[tengah].tanggal {
		kanan = tengah - 1
	  } else {
		kiri = tengah + 1
	  }

	}
	 return -1
}


func cariDataBinary(data *arrTarget, n int) {
	var tanggalCari string
	var posisi int

	if n == 0 {
		fmt.Println("Tidak ada data untuk dicari.")
		return
	}

	InsertionSortTanggal(data, n)

	fmt.Print("Masukkan Tanggal yang ingin dicari (format YYYY-MM-DD): ")
	fmt.Scan(&tanggalCari)

	posisi = BinarySearchTanggal(*data, n, tanggalCari)

	if posisi == -1 {
		fmt.Println("Data tidak ditemukan.")
	} else {
		fmt.Println("Data ditemukan:")
		fmt.Printf("ID: %d\n", data[posisi].id)
		fmt.Printf("Nama Tugas: %s\n", data[posisi].namaTugas)
		fmt.Printf("Tanggal: %s\n", data[posisi].tanggal)
		fmt.Printf("Progress: %s\n", data[posisi].progress)
		fmt.Printf("Skor Stress: %d\n", data[posisi].stress)
		fmt.Printf("Skor Mood: %d\n", data[posisi].mood)
		fmt.Printf("Tingkat Kepentingan: %d\n", data[posisi].kepetingan)
		fmt.Printf("Status: %s\n", data[posisi].status)
	}
}

func SelectionSortKepentingan(data *arrTarget, n int) {
	var i, j, idxMax int
	var temp target

	for i = 0; i < n-1; i++ {
		idxMax = i

		for j = i + 1; j < n; j++ {
			if data[j].kepetingan > data[idxMax].kepetingan {
				idxMax = j
			}
		}

		temp = data[i]
		data[i] = data[idxMax]
		data[idxMax] = temp
	}
}

func InsertionSortMood(data *arrTarget, n int) {
	var i, j int
	var temp target

	for i = 1; i < n; i++ {
		temp = data[i]
		j = i - 1

		for j >= 0 && data[j].mood > temp.mood {
			data[j+1] = data[j]
			j--
		}

		data[j+1] = temp
	}
}

func tampilkanStatistik(data arrTarget, n int) {
	var totalStress int
	var jumlahSelesai int
	var rataStress float64
	var persenSelesai float64

	if n == 0 {
		fmt.Println("Tidak ada data untuk dihitung.")
		return
	}

	for i := 0; i < n; i++ {
		totalStress = totalStress + data[i].stress

		if data[i].status == "Selesai" {
			jumlahSelesai++
		}
	}

	rataStress = float64(totalStress) / float64(n)
	persenSelesai = float64(jumlahSelesai) / float64(n) * 100

	fmt.Printf("Rata-rata tingkat stress: %.2f\n", rataStress)
	fmt.Printf("Persentase target selesai: %.2f%%\n", persenSelesai)
}

func validTanggal(tanggal string) bool {
	if len(tanggal) != 10 {
		return false
	}

	if tanggal[4] != '-' || tanggal[7] != '-' {
		return false
	}

	for i := 0; i < len(tanggal); i++ {
		if i != 4 && i != 7 {
			if tanggal[i] < '0' || tanggal[i] > '9' {
				return false
			}
		}
	}

	return true
}