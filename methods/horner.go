package methods

import (
	"num/log"
	"num/vector"
)

func Horner(t, coefs vector.Vector2) vector.Vector2 {
	if len(t) == 0 || len(coefs) == 0 {
		log.Err("Nil values are not supported.")
		return nil
	}

	res := make(vector.Vector2, len(t))
	for i := range t {
		acc := coefs[len(coefs)-1]
		for j := len(coefs) - 2; j >= 0; j-- {
			acc = acc*t[i] + coefs[j]
		}
		res[i] = acc
	}
	return res
}
