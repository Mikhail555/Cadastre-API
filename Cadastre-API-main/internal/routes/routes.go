package routes

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"cadastre/frontend"
	"cadastre/internal/handlers"
	"cadastre/internal/middleware"
	"cadastre/internal/services"
)

func New(s services.Service) *gin.Engine {
	gin.SetMode(s.Config.Mode)
	r := gin.New()
	r.SetTrustedProxies(nil)
	r.Use(middleware.Log(), middleware.Recover())
	h := handlers.Handler{Service: s}
	pub := r.Group("/api")
	user := pub.Group("", middleware.Auth(s))
	staff := user.Group("", middleware.Roles("registrar", "admin"))
	admin := user.Group("", middleware.Roles("admin"))
	pub.POST("/auth/register", h.PostAuthRegister)
	pub.POST("/auth/login", h.PostAuthLogin)
	user.GET("/auth/me", h.GetAuthMe)
	user.POST("/auth/logout", h.PostAuthLogout)
	user.GET("/dictionaries", h.GetDictionaries)
	admin.POST("/dictionaries/:name", h.PostDictionaries)
	admin.PUT("/dictionaries/:name/:id", h.PutDictionaries)
	user.GET("/statistics", h.GetStatistics)
	user.GET("/plots", h.GetPlots)
	user.GET("/plots/geojson", h.GetPlotsGeojson)
	user.GET("/plots/export", h.GetPlotsExport)
	user.GET("/plots/:id", h.GetPlot)
	staff.POST("/plots", h.PostPlots)
	staff.PUT("/plots/:id", h.PutPlots)
	staff.PATCH("/plots/:id/owner", h.PatchPlotsOwner)
	staff.POST("/plots/:id/split", h.PostPlotsSplit)
	staff.POST("/plots/merge", h.PostPlotsMerge)
	admin.DELETE("/plots/:id", h.DeletePlots)
	admin.POST("/plots/:id/restore", h.PostPlotsRestore)
	staff.GET("/plots/:id/history", h.GetPlotsHistory)
	staff.GET("/plots/:id/extract", h.GetPlotsExtract)
	staff.GET("/owners", h.GetOwners)
	staff.POST("/owners", h.PostOwners)
	staff.PUT("/owners/:id", h.PutOwners)
	staff.GET("/owners/:id/plots", h.GetOwnersPlots)
	staff.GET("/documents", h.GetDocuments)
	staff.POST("/documents", h.PostDocuments)
	staff.PUT("/documents/:id", h.PutDocuments)
	staff.GET("/encumbrances", h.GetEncumbrances)
	staff.POST("/encumbrances", h.PostEncumbrances)
	staff.PATCH("/encumbrances/:id/release", h.PatchEncumbrancesRelease)
	admin.GET("/audit", h.GetAudit)
	admin.GET("/users", h.GetUsers)
	admin.PATCH("/users/:id", h.PatchUsers)

	fs := http.FS(frontend.Files)
	r.StaticFS("/assets", fs)
	for path, file := range map[string]string{"/": "index.html", "/swagger": "swagger.html", "/openapi.json": "openapi.json"} {
		r.GET(path, func(c *gin.Context) {
			b, _ := frontend.Files.ReadFile(file)
			typ := "text/html; charset=utf-8"
			if file == "openapi.json" {
				typ = "application/json"
			}
			c.Data(200, typ, b)
		})
	}
	r.NoRoute(func(c *gin.Context) { middleware.Fail(c, 404, "Маршрут не найден") })
	return r
}
