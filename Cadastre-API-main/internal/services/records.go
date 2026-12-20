package services

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5"

	"cadastre/internal/dto"
	"cadastre/internal/models"
	"cadastre/internal/repository"
)

var parents = map[string]string{"regions": "", "districts": "regions", "settlements": "districts", "land_categories": "", "land_purposes": "land_categories", "ownership_types": "", "right_types": "", "owner_types": "", "encumbrance_types": "", "document_types": ""}

func (s Service) Dictionaries(ctx context.Context) (any, error) {
	result := map[string]json.RawMessage{}
	for name := range parents {
		rows, e := s.List(ctx, fmt.Sprintf(repository.ListDictionary, name))
		if e != nil {
			return nil, e
		}
		result[name] = rows
	}
	return result, nil
}

func active(ctx context.Context, tx pgx.Tx, name string, id int64) error {
	_, ok := parents[name]
	if !ok {
		return models.Bad("Неверный справочник")
	}
	var n int64
	e := tx.QueryRow(ctx, fmt.Sprintf(repository.ActiveEntry, name), id).Scan(&n)
	if e == pgx.ErrNoRows {
		return models.Bad("Справочное значение недоступно")
	}
	return e
}

func (s Service) Dictionary(ctx context.Context, u models.User, name string, id int64, d dto.Dictionary) (any, error) {
	parent, ok := parents[name]
	if !ok || !textOK(d.Name) {
		return nil, models.Bad("Проверьте название справочника и значения")
	}
	return s.Change(ctx, u, "dictionary", func(tx pgx.Tx) (int64, error) {
		on := d.Active == nil || *d.Active
		if id != 0 {
			return repository.ID(ctx, tx, fmt.Sprintf(repository.RenameEntry, name), strings.TrimSpace(d.Name), on, id)
		}
		if parent != "" {
			if e := active(ctx, tx, parent, d.Parent); e != nil {
				return 0, e
			}
			return repository.ID(ctx, tx, fmt.Sprintf(repository.AddChild, name), strings.TrimSpace(d.Name), on, d.Parent)
		}
		if name == "right_types" {
			return repository.ID(ctx, tx, repository.AddRight, strings.TrimSpace(d.Name), on, d.Temporary)
		}
		return repository.ID(ctx, tx, fmt.Sprintf(repository.AddEntry, name), strings.TrimSpace(d.Name), on)
	})
}

func (s Service) Owner(ctx context.Context, u models.User, id int64, r dto.Owner) (any, error) {
	if !textOK(r.Name) {
		return nil, models.Bad("Введите имя или название")
	}
	return s.Change(ctx, u, "owner", func(tx pgx.Tx) (int64, error) {
		if e := active(ctx, tx, "owner_types", r.Type); e != nil {
			return 0, e
		}
		if id == 0 {
			return repository.ID(ctx, tx, repository.InsertOwner, r.Name, r.Type)
		}
		return repository.ID(ctx, tx, repository.UpdateOwner, r.Name, r.Type, id)
	})
}

func touch(ctx context.Context, tx pgx.Tx, plot, uid int64) error {
	p, e := repository.Lock(ctx, tx, plot)
	if e != nil {
		return e
	}
	if p.Status == "archived" {
		return models.Conflict("Участок архивирован")
	}
	_, e = tx.Exec(ctx, repository.TouchPlot, uid, plot)
	return e
}

func (s Service) Document(ctx context.Context, u models.User, id int64, d dto.Document) (any, error) {
	if !textOK(d.Number) || !textOK(d.Issuer) || !date(d.Issued) || len(d.Description) > 4000 {
		return nil, models.Bad("Проверьте реквизиты документа")
	}
	event := "document_create"
	if id > 0 {
		event = "document_edit"
	}
	return s.Change(ctx, u, event, func(tx pgx.Tx) (int64, error) {
		if e := touch(ctx, tx, d.Plot, u.ID); e != nil {
			return 0, e
		}
		if e := active(ctx, tx, "document_types", d.Type); e != nil {
			return 0, e
		}
		if id == 0 {
			return repository.ID(ctx, tx, repository.InsertDocument, d.Plot, d.Type, d.Number, d.Issued, d.Issuer, d.Description)
		}
		return repository.ID(ctx, tx, repository.UpdateDocument, d.Plot, d.Type, d.Number, d.Issued, d.Issuer, d.Description, id)
	})
}

func (s Service) Restrict(ctx context.Context, u models.User, r dto.Restriction) (any, error) {
	if !textOK(r.Basis) || !textOK(r.Description) || !date(r.Start) || r.End != "" && (!date(r.End) || r.End < r.Start) {
		return nil, models.Bad("Проверьте даты, описание и основание")
	}
	return s.Change(ctx, u, "encumbrance_add", func(tx pgx.Tx) (int64, error) {
		if e := touch(ctx, tx, r.Plot, u.ID); e != nil {
			return 0, e
		}
		if e := active(ctx, tx, "encumbrance_types", r.Type); e != nil {
			return 0, e
		}
		return repository.ID(ctx, tx, repository.InsertRestriction, r.Plot, r.Type, r.Description, r.Basis, r.Start, r.End, u.ID)
	})
}

func (s Service) Release(ctx context.Context, u models.User, id int64) (any, error) {
	return s.Change(ctx, u, "encumbrance_release", func(tx pgx.Tx) (int64, error) {
		var plot int64
		if e := tx.QueryRow(ctx, repository.RestrictionPlot, id).Scan(&plot); e != nil {
			return 0, e
		}
		if e := touch(ctx, tx, plot, u.ID); e != nil {
			return 0, e
		}
		return repository.ID(ctx, tx, repository.ReleaseRestriction, u.ID, id)
	})
}
