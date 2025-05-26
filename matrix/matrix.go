package matrix

import "num/vector"

type Matrix [][]float64

func (m Matrix) Bind(b vector.Vector2) Matrix {
	n := len(b)
	Ab := make(Matrix, n)
	for i := 0; i < n; i++ {
		rowCopy := make([]float64, len(m[i])+1)
		copy(rowCopy, m[i])
		rowCopy[len(m[i])] = b[i]
		Ab[i] = rowCopy
	}
	return Ab
}

func (m Matrix) LowerTri() Matrix {
	n := len(m)
	L := make(Matrix, n)
	for i := 0; i < n; i++ {
		L[i] = make([]float64, n)
		for j := 0; j < n; j++ {
			if i > j {
				L[i][j] = m[i][j] // below diagonal
			} else if i == j {
				L[i][j] = 1 // diagonal
			} else {
				L[i][j] = 0 // above diagonal
			}
		}
	}
	return L
}

func (m Matrix) UpperTri() Matrix {
	n := len(m)
	U := make(Matrix, n)
	for i := 0; i < n; i++ {
		U[i] = make([]float64, n)
		for j := 0; j < n; j++ {
			if i <= j {
				U[i][j] = m[i][j] // on or above diagonal
			} else {
				U[i][j] = 0 // below diagonal
			}
		}
	}
	return U
}

func (m Matrix) LU() Matrix {
	L := m.LowerTri()
	U := m.UpperTri()
	n := len(m)
	result := make(Matrix, n)
	for i := 0; i < n; i++ {
		result[i] = make([]float64, n)
		for j := 0; j < n; j++ {
			sum := 0.0
			for k := 0; k < n; k++ {
				sum += L[i][k] * U[k][j]
			}
			result[i][j] = sum
		}
	}
	return result
}

func (m Matrix) Copy() Matrix {
	n := make(Matrix, len(m))
	for i, row := range m {
		n[i] = make([]float64, len(row))
		copy(n[i], row)
	}
	return n
}

func (m Matrix) MulVec(v vector.Vector2) vector.Vector2 {
	lm := len(m)
	lv := len(v)

	Mv := make(vector.Vector2, lm)
	for i := 0; i < lm; i++ {
		sum := 0.0
		for j := 0; j < lv; j++ {
			sum += m[i][j] * v[j]
		}
		Mv[i] = sum
	}

	return Mv
}
