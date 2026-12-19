package main
import "fmt"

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

var datasetGlobal = []Destinasi{
	{"1", "Monumen Nasional", "Budaya", "Jakarta", 20000, "4.6", 90},
	{"2", "Kota Tua", "Budaya", "Jakarta", 0, "4.5", 120},
	{"3", "Taman Impian Jaya Ancol", "Taman Hiburan", "Jakarta", 25000, "4.5", 180},
	{"4", "TMII", "Budaya", "Jakarta", 25000, "4.5", 180},
	{"5", "Ragunan", "Cagar Alam", "Jakarta", 4000, "4.5", 150},
}

func ambilDestinasiUji(kota string, jumlahN int) []Destinasi {
	var kandidat, hasil []Destinasi
	var i, k int

	for i = 0; i < len(datasetGlobal); i++ {
		if kota == "Semua" || datasetGlobal[i].City == kota {
			kandidat = append(kandidat, datasetGlobal[i])
		}
	}
	if len(kandidat) == 0 {
		kandidat = datasetGlobal
	}

	for k = 0; k < jumlahN && len(kandidat) > 0; k++ {
		hasil = append(hasil, kandidat[k%len(kandidat)])
	}
	return hasil
}

func permutasiIteratif(data []Destinasi, batasSampel int) (int64, int64, [][]Destinasi) {
	var n, i int
	var hitung, jumlahSwap int64
	var arr, salinan []Destinasi
	var c []int
	var sampel [][]Destinasi
	var simpan func()

	n = len(data)
	if n == 0 {
		return 0, 0, nil
	}

	arr = make([]Destinasi, n)
	copy(arr, data)
	c = make([]int, n)

	simpan = func() {
		hitung++
		if len(sampel) < batasSampel {
			salinan = make([]Destinasi, n)
			copy(salinan, arr)
			sampel = append(sampel, salinan)
		}
	}

	simpan()
	i = 0
	for i < n {
		if c[i] < i {
			if i%2 == 0 {
				arr[0], arr[i] = arr[i], arr[0]
			} else {
				arr[c[i]], arr[i] = arr[i], arr[c[i]]
			}
			jumlahSwap++
			simpan()
			c[i]++
			i = 0
		} else {
			c[i] = 0
			i++
		}
	}
	return hitung, jumlahSwap, sampel
}

func permutasiRekursif(data []Destinasi, batasSampel int) (int64, int64, [][]Destinasi) {
	var n int
	var hitung, jumlahSwap int64
	var arr []Destinasi
	var sampel [][]Destinasi
	var heap func(ukuran int)

	n = len(data)
	if n == 0 {
		return 0, 0, nil
	}

	arr = make([]Destinasi, n)
	copy(arr, data)

	heap = func(ukuran int) {
		var i int
		var salinan []Destinasi

		if ukuran == 1 {
			hitung++
			if len(sampel) < batasSampel {
				salinan = make([]Destinasi, n)
				copy(salinan, arr)
				sampel = append(sampel, salinan)
			}
			return
		}

		heap(ukuran - 1)
		for i = 0; i < ukuran-1; i++ {
			if ukuran%2 == 0 {
				arr[i], arr[ukuran-1] = arr[ukuran-1], arr[i]
			} else {
				arr[0], arr[ukuran-1] = arr[ukuran-1], arr[0]
			}
			jumlahSwap++
			heap(ukuran - 1)
		}
	}

	heap(n)
	return hitung, jumlahSwap, sampel
}

func formatSampelJadwal(raw [][]Destinasi) []JadwalSampel {
	var hasil []JadwalSampel
	var i, j, totalHarga, totalDurasi int
	var rute string
	var item JadwalSampel

	hasil = make([]JadwalSampel, 0, len(raw))
	for i = 0; i < len(raw); i++ {
		rute = ""
		totalHarga = 0
		totalDurasi = 0
		for j = 0; j < len(raw[i]); j++ {
			if j > 0 {
				rute += " -> "
			}
			rute += raw[i][j].PlaceName
			totalHarga += raw[i][j].Price
			totalDurasi += raw[i][j].TimeMinutes
		}
		item = JadwalSampel{
			Nomor:       i + 1,
			UrutanRute:  rute,
			TotalHarga:  totalHarga,
			TotalDurasi: totalDurasi,
		}
		hasil = append(hasil, item)
	}
	return hasil
}

func main() {
	var n, batasSampel, i int
	var data []Destinasi
	var totIter, swapIter, totRek, swapRek int64
	var rawIter [][]Destinasi
	var daftarSampel []JadwalSampel

	n = 4
	batasSampel = 5
	data = ambilDestinasiUji("Jakarta", n)

	totIter, swapIter, rawIter = permutasiIteratif(data, batasSampel)
	totRek, swapRek, _ = permutasiRekursif(data, batasSampel)

	fmt.Printf("Jumlah destinasi (n): %d\n", n)
	fmt.Printf("Iteratif -> %d permutasi, %d swap\n", totIter, swapIter)
	fmt.Printf("Rekursif -> %d permutasi, %d swap\n\n", totRek, swapRek)

	fmt.Println("Contoh urutan jadwal:")
	daftarSampel = formatSampelJadwal(rawIter)
	for i = 0; i < len(daftarSampel); i++ {
		fmt.Printf("%d. %s | Rp%d | %d menit\n",
			daftarSampel[i].Nomor,
			daftarSampel[i].UrutanRute,
			daftarSampel[i].TotalHarga,
			daftarSampel[i].TotalDurasi,
		)
	}
}
