package models

type User struct {
	ID      int64  `json:"id"`
	Login   string `json:"login"`
	Email   string `json:"email"`
	Role    string `json:"role"`
	Blocked bool   `json:"blocked"`
	Version int64  `json:"-"`
	Hash    string `json:"-"`
}

type Polygon struct {
	Type        string        `json:"type"`
	Coordinates [][][]float64 `json:"coordinates"`
}

type Source struct {
	ID, Area, Owner, Region, District, Settlement, Category, Purpose, Ownership, Right int64
	Term, Status                                                                       string
	Divisible, Restricted                                                              bool
}

type Fault struct {
	Status int
	Text   string
}

func (f Fault) Error() string { return f.Text }

func Bad(s string) error { return Fault{400, s} }

func Conflict(s string) error { return Fault{409, s} }

var Denied = Fault{403, "Недостаточно прав"}
var Unauthorized = Fault{401, "Проверьте данные входа или войдите заново"}
