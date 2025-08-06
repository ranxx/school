package utils

import (
	"os"
	"strconv"
	"strings"
)

// GetEnvSyncCallTimeOut get
func GetEnvSyncCallTimeOut() int64 {
	val := os.Getenv("SYNC_CALL_TIMEOUT")
	val = strings.TrimSpace(val)
	if len(val) <= 0 {
		return -1
	}
	i, _ := strconv.ParseInt(val, 10, 64)
	return i
}

// GetEnvAutoReturn get
func GetEnvAutoReturn() bool {
	return os.Getenv("AUTO_RETURN") == "true"
}
