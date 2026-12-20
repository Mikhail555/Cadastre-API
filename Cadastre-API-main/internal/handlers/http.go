package handlers

import (
	"bytes"
	"context"
	"encoding/csv"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/url"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/rs/zerolog/log"

	"cadastre/internal/middleware"
	"cadastre/internal/models"
	"cadastre/internal/services"
)

func key(c *gin.Context) (int64, bool) {
	id, e := strconv.ParseInt(c.Param("id"), 10, 64)
	if e != nil || id < 1 {
		middleware.Fail(c, 400, "Неверный ID")
		return 0, false
	}
	return id, true
}

func decode(c *gin.Context, v any) bool {
	raw, err := io.ReadAll(c.Request.Body)
	if err != nil || len(bytes.TrimSpace(raw)) == 0 || bytes.TrimSpace(raw)[0] != '{' {
		middleware.Fail(c, 400, "Нужен объект JSON размером не более 2 МиБ")
		return false
	}
	d := json.NewDecoder(bytes.NewReader(raw))
	d.DisallowUnknownFields()
	if d.Decode(v) != nil || d.Decode(new(any)) != io.EOF {
		middleware.Fail(c, 400, "Неверный JSON, лишние поля или слишком большой запрос")
		return false
	}
	return true
}

func respond(c *gin.Context, code int, v any, err error) {
	if err == nil {
		if c.Writer.Written() {
			return
		}
		if code == 204 {
			c.Status(204)
		} else {
			c.JSON(code, v)
		}
		return
	}
	var f models.Fault
	var db *pgconn.PgError
	switch {
	case errors.As(err, &f):
		middleware.Fail(c, f.Status, f.Text)
		return
	case errors.Is(err, pgx.ErrNoRows):
		middleware.Fail(c, 404, "Запись не найдена")
		return
	case errors.As(err, &db):
		switch db.Code {
		case "23505":
			middleware.Fail(c, 409, "Такой номер, логин, почта или значение уже существует")
			return
		case "40P01", "40001":
			middleware.Fail(c, 409, "Конкурирующее изменение, повторите запрос")
			return
		case "23503", "23514", "23502", "22003", "22007", "22008", "22P02":
			middleware.Fail(c, 400, "Недопустимое значение или связь записей")
			return
		}
	}
	event := log.Error().Str("request_id", c.GetString("request_id")).Str("type", fmt.Sprintf("%T", err))
	if db != nil {
		event.Str("sqlstate", db.Code)
	}
	event.Msg("Внутренняя ошибка")
	middleware.Fail(c, 500, "Внутренняя ошибка")
}

func records(ctx context.Context, s services.Service, table string, q url.Values) (any, error) {
	id, e := strconv.ParseInt(q.Get("plot_id"), 10, 64)
	if e != nil || id <= 0 {
		return nil, models.Bad("Нужен plot_id")
	}
	return s.Records(ctx, table, id)
}

func rows(ctx context.Context, s services.Service, u models.User, q url.Values) ([]map[string]any, error) {
	result, e := s.Search(ctx, u, q, true)
	if e != nil {
		return nil, e
	}
	var a []map[string]any
	d := json.NewDecoder(strings.NewReader(string(result.Items.(json.RawMessage))))
	d.UseNumber()
	e = d.Decode(&a)
	return a, e
}

func geo(ctx context.Context, s services.Service, u models.User, q url.Values) (any, error) {
	a, e := rows(ctx, s, u, q)
	if e != nil {
		return nil, e
	}
	features := []gin.H{}
	for _, p := range a {
		g := p["geometry"]
		delete(p, "geometry")
		features = append(features, gin.H{"type": "Feature", "geometry": g, "properties": p})
	}
	return gin.H{"type": "FeatureCollection", "features": features}, nil
}

func export(c *gin.Context, s services.Service, u models.User) (any, error) {
	a, e := rows(c.Request.Context(), s, u, c.Request.URL.Query())
	if e != nil {
		return nil, e
	}
	keys := strings.Fields("number region district settlement address area hectares cost category purpose ownership right_name divisible encumbered status")
	heads := strings.Split("Номер;Регион;Район;Населённый пункт;Адрес;м²;га;Тенге;Категория;Назначение;Собственность;Право;Делимость;Обременение;Статус", ";")
	if u.Role != "user" {
		keys = append(keys, "owner_name")
		heads = append(heads, "Правообладатель")
	}
	c.Header("Content-Disposition", "attachment; filename=plots.csv")
	c.Header("Content-Type", "text/csv; charset=utf-8")
	c.Writer.Write([]byte{239, 187, 191})
	w := csv.NewWriter(c.Writer)
	w.Comma = ';'
	w.Write(heads)
	for _, p := range a {
		line := []string{}
		for _, k := range keys {
			v := fmt.Sprint(p[k])
			if t := strings.TrimSpace(v); len(t) > 0 && strings.ContainsAny(t[:1], "=+-@") {
				v = "'" + v
			}
			line = append(line, v)
		}
		w.Write(line)
	}
	w.Flush()
	return nil, w.Error()
}
