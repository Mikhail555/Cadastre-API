package services

import (
	"context"
	"math"
	"sort"
	"strings"

	"github.com/jackc/pgx/v5"

	"cadastre/internal/dto"
	"cadastre/internal/models"
	"cadastre/internal/repository"
)

func Compatible(a, b models.Source) bool {
	return a.Owner == b.Owner && a.Region == b.Region && a.District == b.District && a.Settlement == b.Settlement && a.Category == b.Category && a.Purpose == b.Purpose && a.Right == b.Right && a.Ownership == b.Ownership && a.Term == b.Term
}

func (s Service) Transform(ctx context.Context, u models.User, kind string, ids []int64, parts []dto.Part) (any, error) {
	split := kind == "split"
	if (split && (len(ids) != 1 || len(parts) < 2)) || (!split && (len(ids) < 2 || len(parts) != 1)) || len(ids) > 100 || len(parts) > 100 {
		return nil, models.Bad("Выберите от 2 до 100 участков или частей")
	}
	sort.Slice(ids, func(i, j int) bool { return ids[i] < ids[j] })
	for i, id := range ids {
		if id < 1 || i > 0 && id == ids[i-1] {
			return nil, models.Bad("Повтор или неверный ID участка")
		}
	}
	results := []int64{}
	var op int64
	err := s.Write(ctx, u, kind, func(tx pgx.Tx) error {
		var first models.Source
		var total int64
		for i, id := range ids {
			p, e := repository.Lock(ctx, tx, id)
			if e != nil {
				return e
			}
			if p.Status != "registered" || p.Restricted || split && !p.Divisible {
				return models.Conflict("Проверьте регистрацию, обременения и делимость")
			}
			if i == 0 {
				first = p
			} else if !Compatible(first, p) {
				return models.Conflict("Участки несовместимы по владельцу, месту, назначению или праву")
			}
			total += p.Area
		}
		if !split {
			parts[0].Area = float64(total) / 100
		}
		var sum int64
		seen := map[string]bool{}
		for _, p := range parts {
			if e := partOK(p); e != nil {
				return e
			}
			if seen[p.Number] {
				return models.Bad("Повтор номера")
			}
			seen[p.Number] = true
			sum += int64(math.Round(p.Area * 100))
		}
		if sum != total {
			return models.Bad("Сумма площадей не равна исходной площади")
		}
		var e error
		start, end, _ := strings.Cut(first.Term, "/")
		inherited := dto.Plot{
			Region: first.Region, District: first.District, Settlement: first.Settlement,
			Category: first.Category, Purpose: first.Purpose, Ownership: first.Ownership,
			Right: first.Right, Owner: first.Owner, Start: start, End: end,
		}
		if e = checkRefs(ctx, tx, inherited); e != nil {
			return e
		}
		op, e = repository.ID(ctx, tx, repository.NewOperation, kind, u.ID)
		if e != nil {
			return e
		}
		for _, id := range ids {
			if _, e = archive(ctx, tx, id, u.ID, kind, map[bool]string{true: "Разделение", false: "Объединение"}[split]); e != nil {
				return e
			}
			if _, e = tx.Exec(ctx, repository.LinkSource, op, id); e != nil {
				return e
			}
		}
		for _, p := range parts {
			id, e := repository.ID(ctx, tx, repository.InsertResult, p.Number, p.Area, *p.Cost, encode(p.Geometry), u.ID, first.ID)
			if e != nil {
				return e
			}
			if _, e = tx.Exec(ctx, repository.LinkResult, op, id); e != nil {
				return e
			}
			results = append(results, id)
		}
		return nil
	})
	return map[string]any{"operation_id": op, "ids": results}, err
}
