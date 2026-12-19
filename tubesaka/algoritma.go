package main

func ukuranPangkatDua(n int) int {
	var p int
	p = 1
	for p < n {
		p = p * 2
	}
	return p
}

func buatMatriks(n int) ([][]int, int) {
	var size, i, jumlahEdge int
	var M [][]int

	size = ukuranPangkatDua(n)
	M = make([][]int, size)
	for i = 0; i < size; i++ {
		M[i] = make([]int, size)
	}

	jumlahEdge = 0
	for _, e := range daftarEdge {
		if e.U < n && e.V < n && M[e.U][e.V] == 0 {
			M[e.U][e.V] = 1
			M[e.V][e.U] = 1
			jumlahEdge++
		}
	}
	return M, jumlahEdge
}

func kaliIteratif(A, B [][]int, n int) [][]int {
	var C [][]int
	var i, j, k, total int

	C = make([][]int, n)
	for i = 0; i < n; i++ {
		C[i] = make([]int, n)
		for j = 0; j < n; j++ {
			total = 0
			for k = 0; k < n; k++ {
				total += A[i][k] * B[k][j]
			}
			C[i][j] = total
		}
	}
	return C
}

func tambahKolom(A, B, C [][]int, i, j, n int) [][]int {
	if j == n {
		return C
	}
	C[i][j] = A[i][j] + B[i][j]
	return tambahKolom(A, B, C, i, j+1, n)
}

func tambahBaris(A, B, C [][]int, i, n int) [][]int {
	if i == n {
		return C
	}
	C[i] = make([]int, n)
	C = tambahKolom(A, B, C, i, 0, n)
	return tambahBaris(A, B, C, i+1, n)
}

func tambahMatriks(A, B [][]int, n int) [][]int {
	var C [][]int
	C = make([][]int, n)
	return tambahBaris(A, B, C, 0, n)
}

func kurangKolom(A, B, C [][]int, i, j, n int) [][]int {
	if j == n {
		return C
	}
	C[i][j] = A[i][j] - B[i][j]
	return kurangKolom(A, B, C, i, j+1, n)
}

func kurangBaris(A, B, C [][]int, i, n int) [][]int {
	if i == n {
		return C
	}
	C[i] = make([]int, n)
	C = kurangKolom(A, B, C, i, 0, n)
	return kurangBaris(A, B, C, i+1, n)
}

func kurangMatriks(A, B [][]int, n int) [][]int {
	var C [][]int
	C = make([][]int, n)
	return kurangBaris(A, B, C, 0, n)
}

func strassen(A, B [][]int, n int) [][]int {
	if n <= 32 {
		return kaliIteratif(A, B, n)
	}

	var mid, i int
	mid = n / 2

	var A11, A12, A21, A22 [][]int
	var B11, B12, B21, B22 [][]int

	A11 = make([][]int, mid)
	A12 = make([][]int, mid)
	A21 = make([][]int, mid)
	A22 = make([][]int, mid)

	B11 = make([][]int, mid)
	B12 = make([][]int, mid)
	B21 = make([][]int, mid)
	B22 = make([][]int, mid)

	for i = 0; i < mid; i++ {
		A11[i] = A[i][:mid]
		A12[i] = A[i][mid:]
		A21[i] = A[i+mid][:mid]
		A22[i] = A[i+mid][mid:]

		B11[i] = B[i][:mid]
		B12[i] = B[i][mid:]
		B21[i] = B[i+mid][:mid]
		B22[i] = B[i+mid][mid:]
	}

	var M1, M2, M3, M4, M5, M6, M7 [][]int
	M1 = strassen(tambahMatriks(A11, A22, mid), tambahMatriks(B11, B22, mid), mid)
	M2 = strassen(tambahMatriks(A21, A22, mid), B11, mid)
	M3 = strassen(A11, kurangMatriks(B12, B22, mid), mid)
	M4 = strassen(A22, kurangMatriks(B21, B11, mid), mid)
	M5 = strassen(tambahMatriks(A11, A12, mid), B22, mid)
	M6 = strassen(kurangMatriks(A21, A11, mid), tambahMatriks(B11, B12, mid), mid)
	M7 = strassen(kurangMatriks(A12, A22, mid), tambahMatriks(B21, B22, mid), mid)

	var C11, C12, C21, C22 [][]int
	C11 = tambahMatriks(kurangMatriks(tambahMatriks(M1, M4, mid), M5, mid), M7, mid)
	C12 = tambahMatriks(M3, M5, mid)
	C21 = tambahMatriks(M2, M4, mid)
	C22 = tambahMatriks(kurangMatriks(tambahMatriks(M1, M3, mid), M2, mid), M6, mid)

	var C [][]int
	C = make([][]int, n)
	for i = 0; i < mid; i++ {
		C[i] = append(append([]int{}, C11[i]...), C12[i]...)
		C[i+mid] = append(append([]int{}, C21[i]...), C22[i]...)
	}
	return C
}

func cekSama(A, B [][]int, n int) bool {
	var i, j int
	for i = 0; i < n; i++ {
		for j = 0; j < n; j++ {
			if A[i][j] != B[i][j] {
				return false
			}
		}
	}
	return true
}