package models

import (
	"database/sql/driver"
	"encoding/json"
	"fmt"
)

const prefix = ""

func scan(dst, value interface{}) error {
	data, ok := value.([]byte)
	if !ok {
		return fmt.Errorf("Failed to unmarshal JSON value %v", value)
	}
	return json.Unmarshal(data, dst)
}

func value(value interface{}) (driver.Value, error) {
	return json.Marshal(value)
}
