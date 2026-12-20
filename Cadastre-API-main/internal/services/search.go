package services

import (
	"context"
	"fmt"
	"math"
	"net/url"
	"strconv"

	"cadastre/internal/dto"
	"cadastre/internal/models"
	"cadastre/internal/repository"
)

func parseInt(v string, def int) int {
	if v == "" {
		return def
	}
	i, err := strconv.Atoi(v)
	if err != nil {
		return 0
	}
	return i
}

func (s Service) Search(ctx context.Context, u models.User, q url.Values, all bool) (dto.Page, error) {
	var f repository.Filter
	var empty dto.Page
	private := u.Role != "user"
	status := q.Get("status")
	if !private {
		if status != "" && status != "registered" || q.Get("owner") != "" || q.Get("owner_id") != "" {
			return empty, models.Denied
		}
		status = "registered"
	}
	switch status {
	case "":
		f.Add("status<>?", "archived")
	case "registered", "draft", "archived":
		f.Add("status=?", status)
	default:
		return empty, models.Bad("Неверный статус")
	}
	if v := q.Get("q"); v != "" {
		f.Add("(number ILIKE ? OR address ILIKE ?)", "%"+v+"%")
	}
	if v := q.Get("owner"); v != "" {
		f.Add("owner_name ILIKE ?", "%"+v+"%")
	}
	for _, k := range []string{"region_id", "district_id", "settlement_id", "category_id", "purpose_id", "right_id", "ownership_id", "owner_id"} {
		if v := q.Get(k); v != "" {
			n := parseInt(v, 0)
			if n <= 0 {
				return empty, models.Bad("Некорректный ID")
			}
			f.Add(k+"=?", n)
		}
	}
	for _, k := range []string{"divisible", "encumbered"} {
		if v := q.Get(k); v != "" {
			if v != "true" && v != "false" {
				return empty, models.Bad("Ожидается true или false")
			}
			f.Add(k+"=?", v == "true")
		}
	}
	for k, term := range map[string]string{"min_area": "area>=?", "max_area": "area<=?", "min_cost": "cost>=?", "max_cost": "cost<=?"} {
		if v := q.Get(k); v != "" {
			n, e := strconv.ParseFloat(v, 64)
			if e != nil || math.IsInf(n, 0) || math.IsNaN(n) || n < 0 {
				return empty, models.Bad("Некорректный диапазон")
			}
			f.Add(term+"::text::numeric", strconv.FormatFloat(n, 'f', -1, 64))
		}
	}
	sort := q.Get("sort")
	switch sort {
	case "":
		sort = "number"
	case "number", "area", "cost", "registered_at":
	default:
		return empty, models.Bad("Неверная сортировка")
	}
	switch q.Get("order") {
	case "desc":
		sort += " DESC"
	case "", "asc":
		sort += " ASC"
	default:
		return empty, models.Bad("Неверное направление")
	}
	page, size := parseInt(q.Get("page"), 1), parseInt(q.Get("size"), 12)
	if page < 1 || page > 10000000 || size < 1 || size > 100 {
		return empty, models.Bad("Проверьте параметры страницы")
	}
	if all {
		size = 0
		page = 1
	}
	return s.Plots(ctx, f, sort+" NULLS LAST", private, page, size)
}

func (s Service) History(ctx context.Context, q url.Values, plot int64) (any, error) {
	var f repository.Filter
	if plot > 0 {
		f.Add("a.plot_id=?", plot)
	} else if v := q.Get("plot_id"); v != "" {
		f.Add("a.plot_id=?", parseInt(v, 0))
	}
	if v := q.Get("user_id"); v != "" {
		f.Add("a.user_id=?", parseInt(v, 0))
	}
	if v := q.Get("action"); v != "" {
		switch v {
		case "area", "cost", "geometry", "status":
			f.Add("a.entity='land_plots' AND a.old_data IS NOT NULL AND a.old_data->?::text IS DISTINCT FROM a.new_data->?::text", v)
		default:
			f.Add("a.action=?", v)
		}
	}
	if v := q.Get("date"); v != "" {
		if !date(v) {
			return nil, models.Bad("Неверная дата")
		}
		f.Add("a.created_at::date=?::text::date", v)
	}
	page := parseInt(q.Get("page"), 1)
	if page < 1 || page > 10000000 {
		return nil, models.Bad("Неверная страница")
	}
	return s.List(ctx, repository.AuditList+f.Where()+fmt.Sprintf(" ORDER BY a.id DESC LIMIT 50 OFFSET %d", (page-1)*50), f.Args...)
}
