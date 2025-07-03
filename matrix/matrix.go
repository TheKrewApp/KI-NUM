package matrix

import (
	"num/vector"

	"github.com/kopytkg/golog"
)

type Matrix [][]float64

func NewMatrix(s int) Matrix {
	x := make(Matrix, s)
	for i := 0; i < s; i++ {
		x[i] = make(vector.Vector2, s)
	}
	return x
}

func Mul(A, B Matrix) Matrix {
	if len(A) == 0 || len(B) == 0 || len(A[0]) != len(B) {
		golog.Error("dimension mismatch in Mul")
		return nil
	}
	rows := len(A)
	cols := len(B[0])
	inner := len(B)
	C := NewMatrix(rows)
	for i := 0; i < rows; i++ {
		for j := 0; j < cols; j++ {
			sum := 0.0
			for k := 0; k < inner; k++ {
				sum += A[i][k] * B[k][j]
			}
			C[i][j] = sum
		}
	}
	return C
}

func MulVec(A Matrix, v vector.Vector2) vector.Vector2 {
	lA := len(A)
	lv := len(v)
	if lA == 0 || len(A[0]) != lv {
		golog.Error("dimension mismatch in MulVec")
		return nil
	}
	Av := make(vector.Vector2, lA)
	for i := 0; i < lA; i++ {
		sum := 0.0
		for j := 0; j < lv; j++ {
			sum += A[i][j] * v[j]
		}
		Av[i] = sum
	}

	return Av
}

func Transpose(A Matrix) Matrix {
	if len(A) == 0 {
		return Matrix{}
	}
	rows := len(A)
	cols := len(A[0])
	T := NewMatrix(cols)
	for i := 0; i < rows; i++ {
		for j := 0; j < cols; j++ {
			T[j][i] = A[i][j]
		}
	}
	return T
}

/*
	----------------------------------------------
		Class Methods
	----------------------------------------------
*/

func (m *Matrix) Fill(n float64) {
	for i := 0; i < len(*m); i++ {
		for k := 0; k < len((*m)[i]); k++ {
			(*m)[i][k] = n
		}
	}
}

func (m Matrix) Bind(b vector.Vector2) Matrix {
	if len(m) == 0 || len(m) != len(b) {
		golog.Error("dimension mismatch in Bind")
		return nil
	}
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

func (m *Matrix) LUDecompose() {
	n := len(*m)
	for k := 0; k < n; k++ {
		for i := k + 1; i < n; i++ {
			x := (*m)[i][k] / (*m)[k][k]
			for j := k; j < n; j++ {
				(*m)[i][j], (*m)[i][k] = (*m)[i][j]-x*(*m)[k][j], x
			}
		}
	}
}

func (m *Matrix) FromLU() {
	L := m.LowerTri()
	U := m.UpperTri()
	n := len(*m)
	for i := 0; i < n; i++ {
		for j := 0; j < n; j++ {
			sum := 0.0
			for k := 0; k < n; k++ {
				sum += L[i][k] * U[k][j]
			}
			(*m)[i][j] = sum
		}
	}
}

func (m Matrix) Copy() Matrix {
	n := make(Matrix, len(m))
	for i, row := range m {
		n[i] = make([]float64, len(row))
		copy(n[i], row)
	}
	return n
}
