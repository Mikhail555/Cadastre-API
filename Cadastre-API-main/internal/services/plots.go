package services

import (
	"context"

	"github.com/jackc/pgx/v5"

	"cadastre/internal/dto"
	"cadastre/internal/models"
	"cadastre/internal/repository"
)

func checkRefs(ctx context.Context, tx pgx.Tx, p dto.Plot) error {
	var temp bool
	e := tx.QueryRow(ctx, repository.CheckReferences, p.Region, p.District, p.Settlement, p.Category, p.Purpose, p.Ownership, p.Right, p.Owner).Scan(&temp)
	if e == pgx.ErrNoRows {
		return models.Bad("Проверьте справочники, их связи и владельца")
	}
	if e != nil {
		return e
	}
	if temp && (!date(p.Start) || !date(p.End) || p.End <= p.Start) || !temp && (p.Start != "" || p.End != "") {
		return models.Bad("Проверьте срок землепользования")
	}
	return nil
}

func (s Service) SavePlot(ctx context.Context, u models.User, id int64, p dto.Plot) (any, error) {
	if e := partOK(p.Part); e != nil {
		return nil, e
	}
	if !textOK(p.Address) || (p.Status != "registered" && p.Status != "draft") {
		return nil, models.Bad("Проверьте адрес и статус")
	}
	action := "create"
	if id != 0 {
		action = "edit"
	}
	return s.Change(ctx, u, action, func(tx pgx.Tx) (int64, error) {
		if id != 0 {
			old, e := repository.Lock(ctx, tx, id)
			if e != nil {
				return 0, e
			}
			if old.Status == "archived" {
				return 0, models.Conflict("Запись в архиве")
			}
			if old.Owner != p.Owner {
				return 0, models.Bad("Используйте отдельную смену правообладателя")
			}
		}
		if e := checkRefs(ctx, tx, p); e != nil {
			return 0, e
		}
		args := []any{p.Number, p.Region, p.District, p.Settlement, p.Address, p.Area, p.Category, p.Purpose, p.Ownership, p.Right, p.Owner, *p.Cost, p.Divisible, p.Start, p.End, encode(p.Geometry), p.Status, u.ID}
		if id == 0 {
			return repository.ID(ctx, tx, repository.InsertPlot, args...)
		}
		return repository.ID(ctx, tx, repository.UpdatePlot, append(args, id)...)
	})
}

func (s Service) Transfer(ctx context.Context, u models.User, id int64, v dto.Transfer) (any, error) {
	return s.Change(ctx, u, "transfer", func(tx pgx.Tx) (int64, error) {
		p, e := repository.Lock(ctx, tx, id)
		if e != nil {
			return 0, e
		}
		if p.Status == "archived" || p.Owner == v.Owner {
			return 0, models.Conflict("Нужен другой владелец и неархивный участок")
		}
		return repository.ID(ctx, tx, repository.TransferPlot, v.Owner, u.ID, id)
	})
}

func archive(ctx context.Context, tx pgx.Tx, id, uid int64, kind, reason string) (int64, error) {
	return repository.ID(ctx, tx, repository.ArchivePlot, kind, reason, uid, id)
}

func (s Service) Archive(ctx context.Context, u models.User, id int64, a dto.Archive, restore bool) (any, error) {
	action := "archive"
	if restore {
		action = "restore"
	} else if !textOK(a.Reason) {
		return nil, models.Bad("Укажите причину архивирования")
	}
	return s.Change(ctx, u, action, func(tx pgx.Tx) (int64, error) {
		p, e := repository.Lock(ctx, tx, id)
		if e != nil {
			return 0, e
		}
		if restore {
			key, e := repository.ID(ctx, tx, repository.RestorePlot, u.ID, id)
			if e == pgx.ErrNoRows {
				return 0, models.Conflict("Восстановление разрешено только из ручного архива")
			}
			return key, e
		}
		if p.Status == "archived" {
			return 0, models.Conflict("Уже в архиве")
		}
		return archive(ctx, tx, id, u.ID, "manual", a.Reason)
	})
}
