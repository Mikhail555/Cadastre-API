package dto

import "cadastre/internal/models"

type Register struct {
	Login    string `json:"login"`
	Email    string `json:"email"`
	Password string `json:"password"`
}

type Login struct {
	Login    string `json:"login"`
	Password string `json:"password"`
}

type Access struct {
	Role    string `json:"role"`
	Blocked *bool  `json:"blocked"`
}

type Dictionary struct {
	Name      string `json:"name"`
	Parent    int64  `json:"parent_id"`
	Temporary bool   `json:"temporary"`
	Active    *bool  `json:"active"`
}

type Owner struct {
	Name string `json:"name"`
	Type int64  `json:"type_id"`
}

type Transfer struct {
	Owner int64 `json:"owner_id"`
}

type Archive struct {
	Reason string `json:"reason"`
}

type Part struct {
	Number   string         `json:"number"`
	Area     float64        `json:"area"`
	Cost     *float64       `json:"cost"`
	Geometry models.Polygon `json:"geometry"`
}

type Plot struct {
	Part
	Region     int64  `json:"region_id"`
	District   int64  `json:"district_id"`
	Settlement int64  `json:"settlement_id"`
	Address    string `json:"address"`
	Category   int64  `json:"category_id"`
	Purpose    int64  `json:"purpose_id"`
	Ownership  int64  `json:"ownership_id"`
	Right      int64  `json:"right_id"`
	Owner      int64  `json:"owner_id"`
	Divisible  bool   `json:"divisible"`
	Start      string `json:"start_date"`
	End        string `json:"end_date"`
	Status     string `json:"status"`
}

type Split struct {
	Parts []Part `json:"parts"`
}

type Merge struct {
	IDs    []int64 `json:"ids"`
	Result Part    `json:"result"`
}

type Document struct {
	Plot        int64  `json:"plot_id"`
	Type        int64  `json:"type_id"`
	Number      string `json:"number"`
	Issued      string `json:"issued"`
	Issuer      string `json:"issuer"`
	Description string `json:"description"`
}

type Restriction struct {
	Plot        int64  `json:"plot_id"`
	Type        int64  `json:"type_id"`
	Description string `json:"description"`
	Basis       string `json:"basis"`
	Start       string `json:"start_date"`
	End         string `json:"end_date"`
}

type Session struct {
	Token string      `json:"token"`
	User  models.User `json:"user"`
}

type Page struct {
	Items any   `json:"items"`
	Total int64 `json:"total"`
	Page  int   `json:"page"`
	Size  int   `json:"size"`
}
