package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
	"time"
)

// Definisi Tarif (Konstanta)
const (
	TarifMotorAwal = 2000
	TarifMotorNext = 1000
	TarifMobilAwal = 5000
	TarifMobilNext = 3000
)

// Struct untuk menyimpan data tiket
type Tiket struct {
	PlatNomor  string
	Jenis      string // "motor" atau "mobil"
	WaktuMasuk time.Time
}

// Map sebagai penyimpanan data sementara (In-Memory Database)
// Key: Plat Nomor (string), Value: Object Tiket
var dataParkir = make(map[string]Tiket)

// Reader untuk input user
var reader = bufio.NewReader(os.Stdin)

func main() {
	for {
		fmt.Println("\n=== PARKIR TELKOM UNIVERSITY SURABAYA ===")
		fmt.Println("1. Kendaraan Masuk")
		fmt.Println("2. Kendaraan Keluar")
		fmt.Println("3. Keluar Program")
		fmt.Print("Pilihan: ")

		pilihan := inputString()

		switch pilihan {
		case "1":
			prosesMasuk()
		case "2":
			prosesKeluar()
		case "3":
			fmt.Println("Program selesai. Sampai jumpa!")
			return
		default:
			fmt.Println("Pilihan tidak valid!")
		}
	}
}

func prosesMasuk() {
	fmt.Print("\nMasukkan Plat Nomor: ")
	plat := strings.ToUpper(inputString())

	// Cek apakah kendaraan sudah ada di dalam
	if _, ada := dataParkir[plat]; ada {
		fmt.Println("Error: Kendaraan dengan plat tersebut masih tercatat parkir!")
		return
	}

	fmt.Print("Jenis Kendaraan (motor/mobil): ")
	jenis := strings.ToLower(inputString())

	if jenis != "motor" && jenis != "mobil" {
		fmt.Println("Jenis kendaraan tidak valid!")
		return
	}

	// Simpan ke map
	tiketBaru := Tiket{
		PlatNomor:  plat,
		Jenis:      jenis,
		WaktuMasuk: time.Now(),
	}
	dataParkir[plat] = tiketBaru

	fmt.Println("--- TIKET DICETAK ---")
	fmt.Printf("Plat: %s | Jenis: %s | Masuk: %s\n", plat, jenis, tiketBaru.WaktuMasuk.Format("15:04:05"))
}

func prosesKeluar() {
	fmt.Print("\nMasukkan Plat Nomor Keluar: ")
	plat := strings.ToUpper(inputString())

	// Cek ketersediaan data di map
	tiket, ada := dataParkir[plat]
	if !ada {
		fmt.Println("Data kendaraan tidak ditemukan!")
		return
	}

	// Simulasi Durasi (Input Manual agar mudah dites)
	// Jika ingin real-time: time.Since(tiket.WaktuMasuk).Hours()
	var durasi int
	fmt.Print("Masukkan Durasi Parkir (jam): ")
	fmt.Scanln(&durasi)

	if durasi < 1 {
		durasi = 1
	}

	// Hitung Biaya
	totalBiaya := hitungBiaya(tiket.Jenis, durasi)

	// Cetak Struk
	cetakStruk(tiket, durasi, totalBiaya)

	// Hapus dari map (Mobil sudah keluar)
	delete(dataParkir, plat)
}

func hitungBiaya(jenis string, durasi int) int {
	biaya := 0
	if jenis == "motor" {
		biaya = TarifMotorAwal + ((durasi - 1) * TarifMotorNext)
	} else if jenis == "mobil" {
		biaya = TarifMobilAwal + ((durasi - 1) * TarifMobilNext)
	}
	return biaya
}

func cetakStruk(t Tiket, durasi int, biaya int) {
	fmt.Println("\n==========================")
	fmt.Println("      STRUK PARKIR")
	fmt.Println("==========================")
	fmt.Printf("Plat Nomor  : %s\n", t.PlatNomor)
	fmt.Printf("Jenis       : %s\n", strings.Title(t.Jenis))
	fmt.Printf("Jam Masuk   : %s\n", t.WaktuMasuk.Format("15:04"))
	fmt.Printf("Durasi      : %d Jam\n", durasi)
	fmt.Println("--------------------------")
	fmt.Printf("TOTAL BAYAR : Rp %d\n", biaya)
	fmt.Println("==========================")
}

// Fungsi helper untuk input string bersih (tanpa newline)
func inputString() string {
	text, _ := reader.ReadString('\n')
	return strings.TrimSpace(text)
}
