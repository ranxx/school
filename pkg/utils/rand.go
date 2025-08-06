package utils

import (
	"math/rand"
	"time"
)

var (
	source = rand.NewSource(time.Now().Unix())
)

// Intn int
func Intn() int {
	return int(source.Int63())
}
