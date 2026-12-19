package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"
)

type Edge struct {
	U, V int
}

type HasilUji struct {
	N      int     `json:"n"`
	Padded int     `json:"padded"`
	Edge   int     `json:"edge"`
	Iter   float64 `json:"iter"`
	Stras  float64 `json:"stras"`
	Status string  `json:"status"`
}

var daftarEdge []Edge

func loadDataset(namaFile string) error {
	var file *os.File
	var err error
	file, err = os.Open(namaFile)
	if err != nil {
		return err
	}
	defer file.Close()

	daftarEdge = nil
	var scanner *bufio.Scanner
	scanner = bufio.NewScanner(file)
	for scanner.Scan() {
		var baris string
		baris = strings.TrimSpace(scanner.Text())
		if baris == "" || strings.HasPrefix(baris, "#") {
			continue
		}
		var bagian []string
		bagian = strings.Fields(baris)
		if len(bagian) >= 2 {
			var u, v int
			var err1, err2 error
			u, err1 = strconv.Atoi(bagian[0])
			v, err2 = strconv.Atoi(bagian[1])
			if err1 == nil && err2 == nil {
				daftarEdge = append(daftarEdge, Edge{U: u, V: v})
			}
		}
	}
	return scanner.Err()
}

func handleHitung(w http.ResponseWriter, r *http.Request) {
	var n int
	var err error
	n, err = strconv.Atoi(r.URL.Query().Get("n"))
	if err != nil || n < 2 || n > 4039 {
		http.Error(w, "Ukuran n harus antara 2 sampai 4039", http.StatusBadRequest)
		return
	}
	var mode string
	mode = r.URL.Query().Get("mode")

	var A [][]int
	var jumlahEdge, sizePadded int
	A, jumlahEdge = buatMatriks(n)
	sizePadded = ukuranPangkatDua(n)

	var waktuIter, waktuStras float64
	var hasilIter, hasilStras [][]int
	var mulai time.Time

	if mode == "iteratif" || mode == "semua" {
		mulai = time.Now()
		hasilIter = kaliIteratif(A, A, n)
		waktuIter = float64(time.Since(mulai).Nanoseconds()) / 1e6
	}

	if mode == "strassen" || mode == "semua" {
		mulai = time.Now()
		hasilStras = strassen(A, A, sizePadded)
		waktuStras = float64(time.Since(mulai).Nanoseconds()) / 1e6
	}

	var status string
	status = "-"
	if hasilIter != nil && hasilStras != nil {
		if cekSama(hasilIter, hasilStras, n) {
			status = "Valid"
		} else {
			status = "Beda"
		}
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(HasilUji{
		N:      n,
		Padded: sizePadded,
		Edge:   jumlahEdge,
		Iter:   waktuIter,
		Stras:  waktuStras,
		Status: status,
	})
}

func main() {
	var err error
	err = loadDataset("facebook_combined.txt")
	if err != nil {
		fmt.Println("Gagal membaca facebook_combined.txt:", err)
		return
	}
	fmt.Printf("Dataset berhasil dimuat (%d edge).\n", len(daftarEdge))

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, "index.html")
	})
	http.HandleFunc("/hitung", handleHitung)

	fmt.Println("Server berjalan di http://localhost:8080")
	http.ListenAndServe(":8080", nil)
}