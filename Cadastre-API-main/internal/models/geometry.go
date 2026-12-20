package models

import (
	"bytes"
	"encoding/json"
	"errors"
)

func (g *Polygon) UnmarshalJSON(data []byte) error {
	type plain Polygon
	d := json.NewDecoder(bytes.NewReader(data))
	d.DisallowUnknownFields()
	if bytes.Contains(data, []byte("null")) {
		return errors.New("null coordinate")
	}
	return d.Decode((*plain)(g))
}
