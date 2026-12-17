package main

import (
	"encoding/csv"
	"fmt"
	"html/template"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"
)

type Destinasi struct {
	PlaceID     string
	PlaceName   string
	Category    string
	City        string
	Price       int
	Rating      string
	TimeMinutes int
}

type JadwalSampel struct {
	Nomor       int
	UrutanRute  string
	TotalHarga  int
	TotalDurasi int
}

type HasilUji struct {
	Kota             string
	ModeUji          string
	UkuranInput      int
	TotalPermutasi   int64
	WaktuIteratifNs  int64
	WaktuRekursifNs  int64
	WaktuIteratifMs  string
	WaktuRekursifMs  string
	PersenIteratif   float64
	PersenRekursif   float64
}

type PageData struct {
	KotaDipilih      string
	ModeDipilih      string
	UkuranDipilih    int
	RiwayatUji       []HasilUji
	DestinasiTerpilih []Destinasi
	DaftarSampel     []JadwalSampel
	AdaHasil         bool
	TotalPermutasiAkhir int64
}

var datasetGlobal []Destinasi
var riwayatGlobal []HasilUji

func muatDataset(namaFile string) {
	var file *os.File
	var err error
	file, err = os.Open(namaFile)
	if err != nil {
		fmt.Println("Gagal membuka file dataset:", err)
		return
	}
	defer file.Close()

	var reader *csv.Reader = csv.NewReader(file)
	var records [][]string
	records, err = reader.ReadAll()
	if err != nil {
		fmt.Println("Gagal membaca isi CSV:", err)
		return
	}

	var i int = 1
	for i < len(records) {
		if len(records[i]) >= 8 {
			var harga int
			harga, _ = strconv.Atoi(strings.TrimSpace(records[i][5]))

			var durasiFloat float64
			durasiFloat, _ = strconv.ParseFloat(strings.TrimSpace(records[i][7]), 64)
			var durasi int = int(durasiFloat)
			if durasi <= 0 {
				durasi = 60
			}

			var item Destinasi
			item.PlaceID = strings.TrimSpace(records[i][0])
			item.PlaceName = strings.TrimSpace(records[i][1])
			item.Category = strings.TrimSpace(records[i][3])
			item.City = strings.TrimSpace(records[i][4])
			item.Price = harga
			item.Rating = strings.TrimSpace(records[i][6])
			item.TimeMinutes = durasi
			datasetGlobal = append(datasetGlobal, item)
		}
		i = i + 1
	}
}

func ambilDestinasiUji(kota string, jumlahN int) []Destinasi {
	var kandidat []Destinasi
	var i int = 0
	for i < len(datasetGlobal) {
		if kota == "Semua" || strings.EqualFold(datasetGlobal[i].City, kota) == true {
			kandidat = append(kandidat, datasetGlobal[i])
		}
		i = i + 1
	}

	if len(kandidat) == 0 {
		kandidat = datasetGlobal
	}

	var hasil []Destinasi
	var k int = 0
	for k < jumlahN && len(kandidat) > 0 {
		hasil = append(hasil, kandidat[k%len(kandidat)])
		k = k + 1
	}
	return hasil
}

func permutasiIteratif(arr []Destinasi, n int, batasSampel int) (int64, [][]Destinasi) {
	var hitung int64 = 0
	var sampel [][]Destinasi

	if n <= 0 {
		return hitung, sampel
	}

	var c []int = make([]int, n)
	var i int = 0
	for i < n {
		c[i] = 0
		i = i + 1
	}

	hitung = hitung + 1
	if len(sampel) < batasSampel {
		var salinanAwal []Destinasi = make([]Destinasi, n)
		copy(salinanAwal, arr)
		sampel = append(sampel, salinanAwal)
	}

	i = 0
	for i < n {
		if c[i] < i {
			var temp Destinasi
			if i%2 == 0 {
				temp = arr[0]
				arr[0] = arr[i]
				arr[i] = temp
			} else {
				temp = arr[c[i]]
				arr[c[i]] = arr[i]
				arr[i] = temp
			}

			hitung = hitung + 1
			if len(sampel) < batasSampel {
				var salinan []Destinasi = make([]Destinasi, n)
				copy(salinan, arr)
				sampel = append(sampel, salinan)
			}

			c[i] = c[i] + 1
			i = 0
		} else {
			c[i] = 0
			i = i + 1
		}
	}

	return hitung, sampel
}

func permutasiRekursif(arr []Destinasi, ukuran int, n int, hitung *int64, sampel *[][]Destinasi, batasSampel int) {
	if ukuran == 1 {
		*hitung = *hitung + 1
		if len(*sampel) < batasSampel {
			var salinan []Destinasi = make([]Destinasi, n)
			copy(salinan, arr)
			*sampel = append(*sampel, salinan)
		}
		return
	}

	var i int = 0
	for i < ukuran {
		permutasiRekursif(arr, ukuran-1, n, hitung, sampel, batasSampel)

		var temp Destinasi
		if ukuran%2 == 1 {
			temp = arr[0]
			arr[0] = arr[ukuran-1]
			arr[ukuran-1] = temp
		} else {
			temp = arr[i]
			arr[i] = arr[ukuran-1]
			arr[ukuran-1] = temp
		}
		i = i + 1
	}
}

func formatSampelJadwal(rawSampel [][]Destinasi) []JadwalSampel {
	var hasil []JadwalSampel
	var i int = 0
	for i < len(rawSampel) {
		var namaTempat []string
		var totalHarga int = 0
		var totalDurasi int = 0
		var j int = 0
		for j < len(rawSampel[i]) {
			namaTempat = append(namaTempat, rawSampel[i][j].PlaceName)
			totalHarga = totalHarga + rawSampel[i][j].Price
			totalDurasi = totalDurasi + rawSampel[i][j].TimeMinutes
			j = j + 1
		}

		var item JadwalSampel
		item.Nomor = i + 1
		item.UrutanRute = strings.Join(namaTempat, " -> ")
		item.TotalHarga = totalHarga
		item.TotalDurasi = totalDurasi
		hasil = append(hasil, item)
		i = i + 1
	}
	return hasil
}

func perbaruiSkalaGrafik() {
	var maksWaktu int64 = 1
	var i int = 0
	for i < len(riwayatGlobal) {
		if riwayatGlobal[i].WaktuIteratifNs > maksWaktu {
			maksWaktu = riwayatGlobal[i].WaktuIteratifNs
		}
		if riwayatGlobal[i].WaktuRekursifNs > maksWaktu {
			maksWaktu = riwayatGlobal[i].WaktuRekursifNs
		}
		i = i + 1
	}

	var j int = 0
	for j < len(riwayatGlobal) {
		if riwayatGlobal[j].WaktuIteratifNs > 0 {
			riwayatGlobal[j].PersenIteratif = (float64(riwayatGlobal[j].WaktuIteratifNs) / float64(maksWaktu)) * 100.0
			if riwayatGlobal[j].PersenIteratif < 3.0 {
				riwayatGlobal[j].PersenIteratif = 3.0
			}
		} else {
			riwayatGlobal