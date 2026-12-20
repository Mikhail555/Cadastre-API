package services

import (
	"encoding/json"
	"math"
	"regexp"
	"strings"
	"time"

	"cadastre/internal/dto"
	"cadastre/internal/models"
)

var number = regexp.MustCompile(`^[0-9]{2}-[0-9]{3}-[0-9]{3}-[0-9]{3,6}$`)

func textOK(s string) bool {
	return strings.TrimSpace(s) != "" && len(s) <= 2000 && !strings.ContainsRune(s, 0)
}

func date(s string) bool { t, e := time.Parse("2006-01-02", s); return e == nil && t.Year() > 0 }

func PolygonOK(g models.Polygon) bool {
	if g.Type != "Polygon" || len(g.Coordinates) != 1 {
		return false
	}
	ring := g.Coordinates[0]
	if len(ring) < 4 || len(ring) > 2001 {
		return false
	}
	seen := map[[2]float64]bool{}
	var twice float64
	for i, p := range ring {
		if len(p) != 2 || math.Abs(p[0]) > 180 || math.Abs(p[1]) > 90 {
			return false
		}
		key := [2]float64{p[0], p[1]}
		if i < len(ring)-1 {
			if seen[key] {
				return false
			}
			seen[key] = true
		}
		if i > 0 {
			a := ring[i-1]
			twice += (a[0]-ring[0][0])*(p[1]-ring[0][1]) - (a[1]-ring[0][1])*(p[0]-ring[0][0])
		}
	}
	last := ring[len(ring)-1]
	return math.Abs(twice) > 1e-14 && last[0] == ring[0][0] && last[1] == ring[0][1]
}

func partOK(p dto.Part) error {
	if !number.MatchString(p.Number) {
		return models.Bad("Номер в формате 20-101-001-001 (последняя группа 3-6 цифр)")
	}
	if p.Area <= 0 || p.Area >= 1e12 || math.Round(p.Area*100)/100 != p.Area || p.Cost == nil || *p.Cost < 0 || *p.Cost >= 1e13 || math.Round(*p.Cost*100)/100 != *p.Cost {
		return models.Bad("Проверьте площадь и стоимость, допустимо два знака после запятой")
	}
	if !PolygonOK(p.Geometry) {
		return models.Bad("Нужен замкнутый полигон с разными вершинами и ненулевой площадью")
	}
	return nil
}

func encode(g models.Polygon) string { b, _ := json.Marshal(g); return string(b) }
