package services

import (
	"context"
	"errors"
	"net/mail"
	"regexp"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/jackc/pgx/v5"
	"golang.org/x/crypto/bcrypt"

	"cadastre/internal/config"
	"cadastre/internal/dto"
	"cadastre/internal/models"
	"cadastre/internal/repository"
)

type Service struct {
	repository.Store
	Config config.Config
}

type Claims struct {
	UID     int64 `json:"uid"`
	Version int64 `json:"ver"`
	jwt.RegisteredClaims
}

func (s Service) Register(ctx context.Context, r dto.Register) (any, error) {
	r.Login = strings.TrimSpace(r.Login)
	r.Email = strings.TrimSpace(r.Email)
	m, e := mail.ParseAddress(r.Email)
	if !regexp.MustCompile(`^[a-zA-Z0-9_.-]{3,32}$`).MatchString(r.Login) || e != nil || m.Address != r.Email || len(r.Email) > 254 || len(r.Password) < 8 || len(r.Password) > 72 {
		return nil, models.Bad("Логин 3-32 латинских символа, корректная почта и пароль 8-72 байта")
	}
	h, e := bcrypt.GenerateFromPassword([]byte(r.Password), bcrypt.DefaultCost)
	if e != nil {
		return nil, e
	}
	id, e := repository.ID(ctx, s.Pool, repository.CreateAccount, r.Login, r.Email, string(h))
	return ref(id), e
}

func (s Service) Login(ctx context.Context, r dto.Login) (any, error) {
	if len(r.Password) > 72 || len(r.Password) < 8 {
		return nil, models.Unauthorized
	}
	u, e := s.User(ctx, 0, strings.TrimSpace(r.Login))
	if e != nil && !errors.Is(e, pgx.ErrNoRows) {
		return nil, e
	}
	if e != nil || bcrypt.CompareHashAndPassword([]byte(u.Hash), []byte(r.Password)) != nil {
		return nil, models.Unauthorized
	}
	if u.Blocked {
		return nil, models.Denied
	}
	now := time.Now()
	c := Claims{u.ID, u.Version, jwt.RegisteredClaims{Issuer: "cadastre", IssuedAt: jwt.NewNumericDate(now), ExpiresAt: jwt.NewNumericDate(now.Add(s.Config.TTL))}}
	token, e := jwt.NewWithClaims(jwt.SigningMethodHS256, c).SignedString([]byte(s.Config.Secret))
	return dto.Session{Token: token, User: u}, e
}

func (s Service) Verify(ctx context.Context, raw string) (models.User, error) {
	c := new(Claims)
	_, e := jwt.ParseWithClaims(raw, c, func(t *jwt.Token) (any, error) { return []byte(s.Config.Secret), nil }, jwt.WithValidMethods([]string{"HS256"}), jwt.WithExpirationRequired(), jwt.WithIssuer("cadastre"))
	if e != nil || c.UID < 1 {
		return models.User{}, models.Unauthorized
	}
	u, e := s.User(ctx, c.UID, "")
	if e != nil && !errors.Is(e, pgx.ErrNoRows) {
		return models.User{}, e
	}
	if errors.Is(e, pgx.ErrNoRows) || u.Version != c.Version || u.Blocked {
		return models.User{}, models.Unauthorized
	}
	u.Hash = ""
	return u, e
}

func (s Service) Logout(ctx context.Context, u models.User) error {
	_, e := s.Pool.Exec(ctx, repository.InvalidateSessions, u.ID, u.Version)
	return e
}

func ref(id int64) map[string]int64 { return map[string]int64{"id": id} }

func (s Service) Change(ctx context.Context, u models.User, event string, f func(pgx.Tx) (int64, error)) (any, error) {
	var id int64
	err := s.Write(ctx, u, event, func(tx pgx.Tx) error { var e error; id, e = f(tx); return e })
	return ref(id), err
}

func (s Service) Access(ctx context.Context, u models.User, id int64, r dto.Access) (any, error) {
	if u.ID == id || r.Blocked == nil || !(r.Role == "admin" || r.Role == "registrar" || r.Role == "user") {
		return nil, models.Bad("Укажите роль и блокировку другого аккаунта")
	}
	return s.Change(ctx, u, "access", func(tx pgx.Tx) (int64, error) {
		return repository.ID(ctx, tx, repository.SetAccess, r.Role, *r.Blocked, id)
	})
}
