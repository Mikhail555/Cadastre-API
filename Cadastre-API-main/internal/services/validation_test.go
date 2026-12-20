package services

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"

	"cadastre/internal/config"
	"cadastre/internal/dto"
	"cadastre/internal/models"
)

func TestPolygon(t *testing.T) {
	for _, c := range []struct {
		want bool
		ring [][]float64
	}{
		{true, [][]float64{{1, 1}, {1, 2}, {2, 1}, {1, 1}}},
		{false, [][]float64{{1, 1}, {1, 2}, {2, 1}}},
		{false, [][]float64{{1, 1}, {1, 2}, {2, 1}, {1, 0}}},
		{false, [][]float64{{1, 1}, {1, 2}, {181, 1}, {1, 1}}},
		{false, [][]float64{{1, 1}, {2, 2}, {3, 3}, {1, 1}}},
		{false, [][]float64{{1, 1}, {2, 91}, {3, 3}, {1, 1}}},
	} {
		if PolygonOK(models.Polygon{Type: "Polygon", Coordinates: [][][]float64{c.ring}}) != c.want {
			t.Error(c)
		}
	}
	var g models.Polygon
	if json.Unmarshal([]byte(`{"type":"Polygon","coordinates":[[[null,1]]]}`), &g) == nil {
		t.Fatal("null accepted")
	}
}

func TestPart(t *testing.T) {
	cost := 0.0
	p := dto.Part{Number: "20-101-001-123", Area: 1.15, Cost: &cost, Geometry: models.Polygon{Type: "Polygon", Coordinates: [][][]float64{{{1, 1}, {1, 2}, {2, 1}, {1, 1}}}}}
	if e := partOK(p); e != nil {
		t.Fatal(e)
	}
	for _, n := range []float64{0, -1, 1.001} {
		p.Area = n
		if partOK(p) == nil {
			t.Error(n)
		}
	}
	p.Area = 1
	cost = -1
	if partOK(p) == nil {
		t.Error("negative cost")
	}
	cost = 0
	p.Number = "wrong"
	if partOK(p) == nil {
		t.Error("number")
	}
}

func TestInvalidTokens(t *testing.T) {
	key := "unit-test-only-123456789123456789"
	s := Service{Config: config.Config{Secret: key}}
	for _, alg := range []*jwt.SigningMethodHMAC{jwt.SigningMethodHS256, jwt.SigningMethodHS384} {
		exp := time.Now().Add(-time.Hour)
		if alg == jwt.SigningMethodHS384 {
			exp = time.Now().Add(time.Hour)
		}
		token, e := jwt.NewWithClaims(alg, Claims{UID: 1, RegisteredClaims: jwt.RegisteredClaims{Issuer: "cadastre", ExpiresAt: jwt.NewNumericDate(exp)}}).SignedString([]byte(key))
		if e != nil {
			t.Fatal(e)
		}
		if _, e = s.Verify(context.Background(), token); e == nil {
			t.Fatal("accepted invalid JWT")
		}
	}
}

func TestCompatibility(t *testing.T) {
	a := models.Source{Owner: 1, Region: 2}
	b := a
	if !Compatible(a, b) {
		t.Fail()
	}
	b.Owner++
	if Compatible(a, b) {
		t.Fail()
	}
}
