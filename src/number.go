package config

import (
	"errors"
	"math"
	"math/big"
	"strings"
)

type number struct {
	value *big.Rat
	scale int
}

func readNumber(text string) (number, error) {
	value, ok := new(big.Rat).SetString(text)
	if !ok {
		return number{}, errors.New("неверная запись числа")
	}
	_, fraction, _ := strings.Cut(text, ".")
	return checkNumber(value, len(fraction))
}

func checkNumber(value *big.Rat, scale int) (number, error) {
	if scale == 0 && !value.Num().IsInt64() {
		return number{}, errors.New("целое число вне диапазона int64")
	}
	if scale > 0 {
		approximation, _ := value.Float64()
		if math.IsInf(approximation, 0) || (approximation == 0 && value.Sign() != 0) {
			return number{}, errors.New("число вне диапазона float64")
		}
	}
	return number{value: value, scale: scale}, nil
}

func (n number) plus(other number) (number, error) {
	scale := max(n.scale, other.scale)
	return checkNumber(new(big.Rat).Add(n.value, other.value), scale)
}

func (n number) String() string {
	return n.value.FloatString(n.scale)
}
