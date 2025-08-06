package utils

import (
	"encoding/base64"
	"fmt"
	"strconv"
)

// EncodeShareByID ...
func EncodeShareByID(id int64) string {
	return base64.StdEncoding.EncodeToString([]byte(fmt.Sprintf("%v", (id*11)+5)))
}

// DecodeShareID ...
func DecodeShareID(share string) int64 {
	data, err := base64.StdEncoding.DecodeString(share)
	if err != nil {
		return -1
	}
	id, err := strconv.ParseInt(string(data), 10, 64)
	if err != nil {
		return -1
	}
	if (id-5)/11 <= 0 {
		return -1
	}
	return (id - 5) / 11
}
