package middleware

import (
	"crypto/rand"
	"encoding/hex"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/rs/zerolog/log"

	"cadastre/internal/models"
	"cadastre/internal/services"
)

func Fail(c *gin.Context, status int, msg string) {
	c.AbortWithStatusJSON(status, gin.H{"error": msg, "request_id": c.GetString("request_id")})
}

func Log() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		b := make([]byte, 12)
		rand.Read(b)
		id := hex.EncodeToString(b)
		c.Set("request_id", id)
		c.Header("X-Request-ID", id)
		c.Header("X-Content-Type-Options", "nosniff")
		c.Header("X-Frame-Options", "DENY")
		if strings.HasPrefix(c.Request.URL.Path, "/api/") {
			c.Header("Cache-Control", "no-store")
		}
		c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 2<<20)
		c.Next()
		log.Info().Str("request_id", id).Str("method", c.Request.Method).Str("route", c.FullPath()).Int("status", c.Writer.Status()).Dur("duration_ms", time.Since(start)).Msg("HTTP")
	}
}

func Recover() gin.HandlerFunc {
	return func(c *gin.Context) {
		defer func() {
			if recover() != nil {
				log.Error().Str("request_id", c.GetString("request_id")).Msg("Паника обработчика")
				Fail(c, 500, "Внутренняя ошибка")
			}
		}()
		c.Next()
	}
}

func Auth(s services.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		raw, ok := strings.CutPrefix(c.GetHeader("Authorization"), "Bearer ")
		if !ok {
			Fail(c, 401, "Требуется Bearer JWT")
			return
		}
		u, e := s.Verify(c.Request.Context(), raw)
		if e != nil {
			if e == models.Unauthorized {
				Fail(c, 401, e.Error())
			} else {
				log.Error().Str("request_id", c.GetString("request_id")).Msg("Ошибка проверки аккаунта")
				Fail(c, 500, "Ошибка проверки аккаунта")
			}
			return
		}
		c.Set("user", u)
		c.Next()
	}
}

func Roles(roles ...string) gin.HandlerFunc {
	return func(c *gin.Context) {
		if !slices.Contains(roles, c.MustGet("user").(models.User).Role) {
			Fail(c, 403, "Недостаточно прав")
			return
		}
		c.Next()
	}
}
