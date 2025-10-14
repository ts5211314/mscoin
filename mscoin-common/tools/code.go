package tools

import (
	"math/rand"
	"strconv"
)

func Rand4Num() string {
	code := rand.Intn(9999)
	if code < 1000 {
		code = code + 1000
	}
	str := strconv.Itoa(code)
	return str
}
