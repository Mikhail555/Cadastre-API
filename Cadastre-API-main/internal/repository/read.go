package repository

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"cadastre/internal/dto"
)

type Filter struct {
	Terms []string
	Args  []any
}

func (f *Filter) Add(term string, value any) {
	f.Args = append(f.Args, value)
	f.Terms = append(f.Terms, strings.ReplaceAll(term, "?", fmt.Sprintf("$%d", len(f.Args))))
}

func (f Filter) Where() string {
	if len(f.Terms) == 0 {
		return ""
	}
	return " WHERE " + strings.Join(f.Terms, " AND ")
}

func Projection(private bool) string {
	if private {
		return "to_jsonb(p)"
	}
	return "to_jsonb(p)-'{owner_id,owner_name,created_by,updated_by,archive_reason,previous_status,archive_kind,archived_at}'::text[]"
}

func (s Store) Plots(ctx context.Context, f Filter, order string, private bool, page, size int) (dto.Page, error) {
	from := " FROM plot_details p" + f.Where()
	limit := ""
	if size > 0 {
		limit = fmt.Sprintf(" LIMIT %d OFFSET %d", size, (page-1)*size)
	}
	q := "SELECT (SELECT count(*)" + from + "),coalesce(jsonb_agg(x.v),'[]') FROM (SELECT " + Projection(private) + " v" + from + " ORDER BY " + order + ", id" + limit + ") x"
	var rows json.RawMessage
	var n int64
	e := s.Pool.QueryRow(ctx, q, f.Args...).Scan(&n, &rows)
	return dto.Page{Items: rows, Total: n, Page: page, Size: size}, e
}

func (s Store) Plot(ctx context.Context, id int64, private bool) (any, error) {
	if !private {
		return JSON(ctx, s.Pool, "SELECT "+Projection(false)+" FROM plot_details p WHERE id=$1 AND status='registered'", id)
	}
	return JSON(ctx, s.Pool, `SELECT to_jsonb(p)||jsonb_build_object(
 'documents',coalesce((SELECT jsonb_agg(d ORDER BY d.id) FROM documents d WHERE plot_id=p.id),'[]'),
 'encumbrances',coalesce((SELECT jsonb_agg(e ORDER BY e.id) FROM restrictions e WHERE plot_id=p.id),'[]'),
 'operations',coalesce((SELECT jsonb_agg(jsonb_build_object('id',o.id,'kind',o.kind,'sources',(SELECT jsonb_agg(plot_id) FROM land_plot_operation_sources WHERE operation_id=o.id),'results',(SELECT jsonb_agg(plot_id) FROM land_plot_operation_results WHERE operation_id=o.id))) FROM land_plot_operations o WHERE o.id IN (SELECT operation_id FROM land_plot_operation_sources WHERE plot_id=p.id UNION SELECT operation_id FROM land_plot_operation_results WHERE plot_id=p.id)),'[]'))
 FROM plot_details p WHERE p.id=$1`, id)
}

func (s Store) Stats(ctx context.Context) (any, error) {
	q := `WITH live AS (SELECT * FROM plot_details WHERE status='registered')
 SELECT jsonb_build_object('registered',count(*),'archived',(SELECT count(*) FROM land_plots WHERE status='archived'),'owners',(SELECT count(*) FROM owners),'area',coalesce(sum(area),0),'cost',coalesce(sum(cost),0),'encumbered',count(*) FILTER(WHERE encumbered)`
	for _, key := range []string{"category", "region", "ownership", "right_name"} {
		q += fmt.Sprintf(`,'%s',coalesce((SELECT jsonb_agg(g ORDER BY n DESC,name) FROM (SELECT %s name,count(*) n FROM live GROUP BY %s) g),'[]')`, key, key, key)
	}
	return JSON(ctx, s.Pool, q+") FROM live")
}

func (s Store) Owners(ctx context.Context, q string) (any, error) {
	return s.List(ctx, "SELECT * FROM owners WHERE name ILIKE $1 ORDER BY id", "%"+q+"%")
}
func (s Store) Linked(ctx context.Context, id int64) (any, error) {
	return s.List(ctx, "SELECT id,number,address,area,status FROM land_plots WHERE owner_id=$1 ORDER BY id", id)
}
func (s Store) Users(ctx context.Context) (any, error) {
	return s.List(ctx, "SELECT id,login,email,role,blocked,created_at FROM users ORDER BY id")
}
func (s Store) Records(ctx context.Context, table string, id int64) (any, error) {
	if table == "documents" {
		return s.List(ctx, "SELECT * FROM documents WHERE plot_id=$1 ORDER BY id", id)
	}
	return s.List(ctx, "SELECT * FROM restrictions WHERE plot_id=$1 ORDER BY id", id)
}
