package handlers

import (
	"github.com/gin-gonic/gin"

	"cadastre/internal/dto"
	"cadastre/internal/models"
	"cadastre/internal/services"
)

type Handler struct{ Service services.Service }

func (h Handler) PostAuthRegister(c *gin.Context) {
	s := h.Service
	ctx := c.Request.Context()
	var b dto.Register
	if !decode(c, &b) {
		return
	}
	v, err := s.Register(ctx, b)
	respond(c, 201, v, err)
}

func (h Handler) PostAuthLogin(c *gin.Context) {
	s := h.Service
	ctx := c.Request.Context()
	var b dto.Login
	if !decode(c, &b) {
		return
	}
	v, err := s.Login(ctx, b)
	respond(c, 200, v, err)
}

func (h Handler) GetAuthMe(c *gin.Context) {
	u := c.MustGet("user").(models.User)
	respond(c, 200, u, nil)
}

func (h Handler) PostAuthLogout(c *gin.Context) {
	s := h.Service
	ctx := c.Request.Context()
	u := c.MustGet("user").(models.User)
	var v any
	err := s.Logout(ctx, u)
	respond(c, 204, v, err)
}

func (h Handler) GetDictionaries(c *gin.Context) {
	s := h.Service
	ctx := c.Request.Context()
	v, err := s.Dictionaries(ctx)
	respond(c, 200, v, err)
}

func (h Handler) PostDictionaries(c *gin.Context) {
	s := h.Service
	ctx := c.Request.Context()
	u := c.MustGet("user").(models.User)
	var b dto.Dictionary
	if !decode(c, &b) {
		return
	}
	v, err := s.Dictionary(ctx, u, c.Param("name"), 0, b)
	respond(c, 201, v, err)
}

func (h Handler) PutDictionaries(c *gin.Context) {
	s := h.Service
	ctx := c.Request.Context()
	u := c.MustGet("user").(models.User)
	id, ok := key(c)
	if !ok {
		return
	}
	var b dto.Dictionary
	if !decode(c, &b) {
		return
	}
	v, err := s.Dictionary(ctx, u, c.Param("name"), id, b)
	respond(c, 200, v, err)
}

func (h Handler) GetStatistics(c *gin.Context) {
	s := h.Service
	ctx := c.Request.Context()
	v, err := s.Stats(ctx)
	respond(c, 200, v, err)
}

func (h Handler) GetPlots(c *gin.Context) {
	s := h.Service
	ctx := c.Request.Context()
	u := c.MustGet("user").(models.User)
	q := c.Request.URL.Query()
	v, err := s.Search(ctx, u, q, false)
	respond(c, 200, v, err)
}

func (h Handler) GetPlotsGeojson(c *gin.Context) {
	s := h.Service
	ctx := c.Request.Context()
	u := c.MustGet("user").(models.User)
	q := c.Request.URL.Query()
	v, err := geo(ctx, s, u, q)
	respond(c, 200, v, err)
}

func (h Handler) GetPlotsExport(c *gin.Context) {
	s := h.Service
	u := c.MustGet("user").(models.User)
	v, err := export(c, s, u)
	respond(c, 200, v, err)
}

func (h Handler) GetPlot(c *gin.Context) {
	s := h.Service
	ctx := c.Request.Context()
	u := c.MustGet("user").(models.User)
	id, ok := key(c)
	if !ok {
		return
	}
	v, err := s.Plot(ctx, id, u.Role != "user")
	respond(c, 200, v, err)
}

func (h Handler) PostPlots(c *gin.Context) {
	s := h.Service
	ctx := c.Request.Context()
	u := c.MustGet("user").(models.User)
	var b dto.Plot
	if !decode(c, &b) {
		return
	}
	v, err := s.SavePlot(ctx, u, 0, b)
	respond(c, 201, v, err)
}

func (h Handler) PutPlots(c *gin.Context) {
	s := h.Service
	ctx := c.Request.Context()
	u := c.MustGet("user").(models.User)
	id, ok := key(c)
	if !ok {
		return
	}
	var b dto.Plot
	if !decode(c, &b) {
		return
	}
	v, err := s.SavePlot(ctx, u, id, b)
	respond(c, 200, v, err)
}

func (h Handler) PatchPlotsOwner(c *gin.Context) {
	s := h.Service
	ctx := c.Request.Context()
	u := c.MustGet("user").(models.User)
	id, ok := key(c)
	if !ok {
		return
	}
	var b dto.Transfer
	if !decode(c, &b) {
		return
	}
	v, err := s.Transfer(ctx, u, id, b)
	respond(c, 200, v, err)
}

func (h Handler) PostPlotsSplit(c *gin.Context) {
	s := h.Service
	ctx := c.Request.Context()
	u := c.MustGet("user").(models.User)
	id, ok := key(c)
	if !ok {
		return
	}
	var b dto.Split
	if !decode(c, &b) {
		return
	}
	v, err := s.Transform(ctx, u, "split", []int64{id}, b.Parts)
	respond(c, 201, v, err)
}

func (h Handler) PostPlotsMerge(c *gin.Context) {
	s := h.Service
	ctx := c.Request.Context()
	u := c.MustGet("user").(models.User)
	var b dto.Merge
	if !decode(c, &b) {
		return
	}
	v, err := s.Transform(ctx, u, "merge", b.IDs, []dto.Part{b.Result})
	respond(c, 201, v, err)
}

func (h Handler) DeletePlots(c *gin.Context) {
	s := h.Service
	ctx := c.Request.Context()
	u := c.MustGet("user").(models.User)
	id, ok := key(c)
	if !ok {
		return
	}
	var b dto.Archive
	if !decode(c, &b) {
		return
	}
	v, err := s.Archive(ctx, u, id, b, false)
	respond(c, 204, v, err)
}

func (h Handler) PostPlotsRestore(c *gin.Context) {
	s := h.Service
	ctx := c.Request.Context()
	u := c.MustGet("user").(models.User)
	id, ok := key(c)
	if !ok {
		return
	}
	v, err := s.Archive(ctx, u, id, dto.Archive{}, true)
	respond(c, 200, v, err)
}

func (h Handler) GetPlotsHistory(c *gin.Context) {
	s := h.Service
	ctx := c.Request.Context()
	q := c.Request.URL.Query()
	id, ok := key(c)
	if !ok {
		return
	}
	v, err := s.History(ctx, q, id)
	respond(c, 200, v, err)
}

func (h Handler) GetPlotsExtract(c *gin.Context) {
	s := h.Service
	ctx := c.Request.Context()
	id, ok := key(c)
	if !ok {
		return
	}
	v, err := s.Plot(ctx, id, true)
	respond(c, 200, v, err)
}

func (h Handler) GetOwners(c *gin.Context) {
	s := h.Service
	ctx := c.Request.Context()
	q := c.Request.URL.Query()
	v, err := s.Owners(ctx, q.Get("q"))
	respond(c, 200, v, err)
}

func (h Handler) PostOwners(c *gin.Context) {
	s := h.Service
	ctx := c.Request.Context()
	u := c.MustGet("user").(models.User)
	var b dto.Owner
	if !decode(c, &b) {
		return
	}
	v, err := s.Owner(ctx, u, 0, b)
	respond(c, 201, v, err)
}

func (h Handler) PutOwners(c *gin.Context) {
	s := h.Service
	ctx := c.Request.Context()
	u := c.MustGet("user").(models.User)
	id, ok := key(c)
	if !ok {
		return
	}
	var b dto.Owner
	if !decode(c, &b) {
		return
	}
	v, err := s.Owner(ctx, u, id, b)
	respond(c, 200, v, err)
}

func (h Handler) GetOwnersPlots(c *gin.Context) {
	s := h.Service
	ctx := c.Request.Context()
	id, ok := key(c)
	if !ok {
		return
	}
	v, err := s.Linked(ctx, id)
	respond(c, 200, v, err)
}

func (h Handler) GetDocuments(c *gin.Context) {
	s := h.Service
	ctx := c.Request.Context()
	q := c.Request.URL.Query()
	v, err := records(ctx, s, "documents", q)
	respond(c, 200, v, err)
}

func (h Handler) PostDocuments(c *gin.Context) {
	s := h.Service
	ctx := c.Request.Context()
	u := c.MustGet("user").(models.User)
	var b dto.Document
	if !decode(c, &b) {
		return
	}
	v, err := s.Document(ctx, u, 0, b)
	respond(c, 201, v, err)
}

func (h Handler) PutDocuments(c *gin.Context) {
	s := h.Service
	ctx := c.Request.Context()
	u := c.MustGet("user").(models.User)
	id, ok := key(c)
	if !ok {
		return
	}
	var b dto.Document
	if !decode(c, &b) {
		return
	}
	v, err := s.Document(ctx, u, id, b)
	respond(c, 200, v, err)
}

func (h Handler) GetEncumbrances(c *gin.Context) {
	s := h.Service
	ctx := c.Request.Context()
	q := c.Request.URL.Query()
	v, err := records(ctx, s, "restrictions", q)
	respond(c, 200, v, err)
}

func (h Handler) PostEncumbrances(c *gin.Context) {
	s := h.Service
	ctx := c.Request.Context()
	u := c.MustGet("user").(models.User)
	var b dto.Restriction
	if !decode(c, &b) {
		return
	}
	v, err := s.Restrict(ctx, u, b)
	respond(c, 201, v, err)
}

func (h Handler) PatchEncumbrancesRelease(c *gin.Context) {
	s := h.Service
	ctx := c.Request.Context()
	u := c.MustGet("user").(models.User)
	id, ok := key(c)
	if !ok {
		return
	}
	v, err := s.Release(ctx, u, id)
	respond(c, 200, v, err)
}

func (h Handler) GetAudit(c *gin.Context) {
	s := h.Service
	ctx := c.Request.Context()
	q := c.Request.URL.Query()
	v, err := s.History(ctx, q, 0)
	respond(c, 200, v, err)
}

func (h Handler) GetUsers(c *gin.Context) {
	s := h.Service
	ctx := c.Request.Context()
	v, err := s.Users(ctx)
	respond(c, 200, v, err)
}

func (h Handler) PatchUsers(c *gin.Context) {
	s := h.Service
	ctx := c.Request.Context()
	u := c.MustGet("user").(models.User)
	id, ok := key(c)
	if !ok {
		return
	}
	var b dto.Access
	if !decode(c, &b) {
		return
	}
	v, err := s.Access(ctx, u, id, b)
	respond(c, 200, v, err)
}
