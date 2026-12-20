package repository

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"cadastre/internal/models"
)

type DB interface {
	QueryRow(context.Context, string, ...any) pgx.Row
	Exec(context.Context, string, ...any) (pgconn.CommandTag, error)
}

type Store struct{ Pool *pgxpool.Pool }

func (s Store) Write(ctx context.Context, u models.User, action string, fn func(pgx.Tx) error) error {
	tx, e := s.Pool.Begin(ctx)
	if e != nil {
		return e
	}
	defer tx.Rollback(ctx)
	var valid bool
	if e = tx.QueryRow(ctx, "SELECT NOT blocked AND role=$2 AND version=$3 FROM users WHERE id=$1 FOR SHARE", u.ID, u.Role, u.Version).Scan(&valid); e != nil {
		return e
	}
	if !valid {
		return models.Denied
	}
	if _, e = tx.Exec(ctx, "SELECT set_config('cad.actor',$1,true),set_config('cad.action',$2,true)", fmt.Sprint(u.ID), action); e != nil {
		return e
	}
	if e = fn(tx); e != nil {
		return e
	}
	return tx.Commit(ctx)
}

func ID(ctx context.Context, d DB, q string, args ...any) (int64, error) {
	var id int64
	e := d.QueryRow(ctx, q+" RETURNING id", args...).Scan(&id)
	return id, e
}

func JSON(ctx context.Context, d DB, q string, args ...any) (json.RawMessage, error) {
	var v json.RawMessage
	e := d.QueryRow(ctx, q, args...).Scan(&v)
	return v, e
}

func (s Store) List(ctx context.Context, q string, args ...any) (json.RawMessage, error) {
	return JSON(ctx, s.Pool, "SELECT coalesce(jsonb_agg(to_jsonb(x)),'[]') FROM ("+q+") x", args...)
}

func (s Store) User(ctx context.Context, id int64, login string) (models.User, error) {
	var u models.User
	e := s.Pool.QueryRow(ctx, `SELECT id,login,email,role,blocked,version,password_hash FROM users WHERE id=$1 OR ($1=0 AND (lower(login)=lower($2) OR lower(email)=lower($2)))`, id, login).Scan(&u.ID, &u.Login, &u.Email, &u.Role, &u.Blocked, &u.Version, &u.Hash)
	return u, e
}

func Lock(ctx context.Context, tx pgx.Tx, id int64) (models.Source, error) {
	var p models.Source
	e := tx.QueryRow(ctx, `SELECT id,(area*100)::bigint,owner_id,region_id,district_id,settlement_id,category_id,purpose_id,ownership_id,right_id,concat(to_char(start_date,'YYYY-MM-DD'),'/',to_char(end_date,'YYYY-MM-DD')),status,divisible FROM land_plots WHERE id=$1 FOR UPDATE`, id).Scan(&p.ID, &p.Area, &p.Owner, &p.Region, &p.District, &p.Settlement, &p.Category, &p.Purpose, &p.Ownership, &p.Right, &p.Term, &p.Status, &p.Divisible)
	if e == nil {
		e = tx.QueryRow(ctx, "SELECT EXISTS(SELECT FROM restrictions WHERE plot_id=$1 AND status IN ('active','scheduled'))", id).Scan(&p.Restricted)
	}
	return p, e
}
