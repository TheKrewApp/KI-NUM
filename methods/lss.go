package methods

import (
	"num/matrix"
	"num/vector"
)

// LSS solves the least squares problem for A*x = y.
// Returns the least squares solution vector x.
func LSS(A matrix.Matrix, y vector.Vector2) vector.Vector2 {
	AT := matrix.Transpose(A)
	ATA := matrix.Mul(AT, A)
	ATy := matrix.MulVec(AT, y)
	return GaussPivot(ATA, ATy)
}
