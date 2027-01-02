package decimal

import (
	"encoding/json"
	"regexp"

	"github.com/cockroachdb/apd/v3"
)

func ToDecimal(str string) (*apd.Decimal, error) {
	numericStr := regexp.MustCompile("[^0-9.]").ReplaceAllString(str, "")
	numeric, _, err := apd.NewFromString(numericStr)
	if err != nil {
		return nil, err
	}
	return numeric, nil
}

// ToJSONNumber turns a nullable decimal into a JSON number, or nil (JSON null) when d is nil.
// Use it in MarshalJSON: apd.Decimal's own MarshalText would otherwise emit a string, or panic on nil.
func ToJSONNumber(d *apd.Decimal) *json.Number {
	if d == nil {
		return nil
	}
	n := json.Number(d.String())
	return &n
}
