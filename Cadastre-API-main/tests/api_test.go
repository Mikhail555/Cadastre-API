package tests

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"

	"cadastre/internal/config"
	"cadastre/internal/database"
	"cadastre/internal/repository"
	"cadastre/internal/routes"
	"cadastre/internal/services"
)

type obj = map[string]any

func TestAPI(t *testing.T) {
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("TEST_DATABASE_URL not set")
	}
	ctx := context.Background()
	cfg, e := pgxpool.ParseConfig(url)
	if e != nil {
		t.Fatal(e)
	}
	schema := fmt.Sprintf("cad_test_%d", time.Now().UnixNano())
	cfg.ConnConfig.RuntimeParams["search_path"] = schema
	cfg.ConnConfig.RuntimeParams["timezone"] = "Asia/Almaty"
	db, e := pgxpool.NewWithConfig(ctx, cfg)
	if e != nil {
		t.Fatal(e)
	}
	defer db.Close()
	if _, e = db.Exec(ctx, "CREATE SCHEMA "+schema); e != nil {
		t.Fatal(e)
	}
	defer db.Exec(ctx, "DROP SCHEMA "+schema+" CASCADE")
	for i := 0; i < 2; i++ {
		if e = database.Migrate(ctx, db, true); e != nil {
			t.Fatal(e)
		}
	}
	log.Logger = zerolog.Nop()
	h := routes.New(services.Service{Store: repository.Store{Pool: db}, Config: config.Config{Secret: strings.Repeat("x", 40), TTL: time.Hour, Mode: "release"}})
	call := func(token, method, path string, v any, want int) string {
		t.Helper()
		b, _ := json.Marshal(v)
		req := httptest.NewRequest(method, "/api/"+path, bytes.NewReader(b))
		req.Header.Set("Content-Type", "application/json")
		if token != "" {
			req.Header.Set("Authorization", "Bearer "+token)
		}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, req)
		if w.Code != want {
			t.Fatalf("%s %s got %d want %d: %.300s", method, path, w.Code, want, w.Body.String())
		}
		if strings.Contains(w.Body.String(), "password_hash") {
			t.Fatal("hash exposed")
		}
		return w.Body.String()
	}
	read := func(s string) obj {
		t.Helper()
		var v obj
		if e := json.Unmarshal([]byte(s), &v); e != nil {
			t.Fatal(e)
		}
		return v
	}
	login := func(name, pw string) string {
		return read(call("", "POST", "auth/login", obj{"login": name, "password": pw}, 200))["token"].(string)
	}
	a := login("admin", "Admin123!")
	r := login("registrar@example.test", "Registrar123!")
	u := login("user", "User123!")
	t.Log("auth, RBAC, registration, blocking, logout")
	call("", "GET", "plots", nil, 401)
	call(u+"x", "GET", "plots", nil, 401)
	call(u, "GET", "owners", nil, 403)
	call(r, "GET", "audit", nil, 403)
	call(u, "POST", "plots", obj{}, 403)
	call(r, "DELETE", "plots/1", obj{}, 403)
	reg := obj{"login": "student", "email": "test@example.test", "password": "Lesson123!", "role": "admin"}
	call("", "POST", "auth/register", reg, 400)
	delete(reg, "role")
	userID := fmt.Sprint(read(call("", "POST", "auth/register", reg, 201))["id"])
	call("", "POST", "auth/register", reg, 409)
	tkn := login("student", "Lesson123!")
	if read(call(tkn, "GET", "auth/me", nil, 200))["role"] != "user" {
		t.Fail()
	}
	call(a, "PATCH", "users/"+userID, obj{"role": "user", "blocked": true}, 200)
	call(tkn, "GET", "auth/me", nil, 401)
	call("", "POST", "auth/login", obj{"login": "student", "password": "Lesson123!"}, 403)
	call(a, "PATCH", "users/"+userID, obj{"role": "registrar", "blocked": false}, 200)
	tkn = login("student", "Lesson123!")
	call(tkn, "GET", "owners", nil, 200)
	call(tkn, "POST", "auth/logout", nil, 204)
	call(tkn, "GET", "auth/me", nil, 401)
	t.Log("filters, privacy, CSV, GeoJSON, statistics")
	if read(call(u, "GET", "statistics", nil, 200))["registered"] != float64(53) {
		t.Fail()
	}
	for _, path := range []string{"plots/1", "plots", "plots/geojson", "plots/export"} {
		s := call(u, "GET", path, nil, 200)
		if strings.Contains(s, "owner_") || strings.Contains(s, "Владелец") || strings.Contains(s, "documents") {
			t.Fatal(path)
		}
	}
	call(u, "GET", "plots/54", nil, 404)
	call(u, "GET", "plots/1/extract", nil, 403)
	call(u, "GET", "plots?owner=test", nil, 403)
	call(u, "GET", "plots?status=archived", nil, 403)
	if read(call(r, "GET", "plots?region_id=1&district_id=1&settlement_id=1&category_id=2&purpose_id=2&right_id=1&ownership_id=1&divisible=true&encumbered=false&min_area=1000&max_area=1000&min_cost=1&max_cost=99999999&q=001-001&owner=1", nil, 200))["total"] != float64(1) {
		t.Fatal("filter")
	}
	page := read(call(u, "GET", "plots?sort=area&order=desc&page=2&size=2", nil, 200))["items"].([]any)
	if len(page) != 2 || page[0].(obj)["area"].(float64) < page[1].(obj)["area"].(float64) {
		t.Fail()
	}
	call(u, "GET", "plots?sort=invalid", nil, 400)
	call(r, "GET", "plots/export?q=001", nil, 200)
	call(r, "POST", "plots", obj{"address": strings.Repeat("x", 2100000)}, 400)
	call(r, "GET", "audit", nil, 403)
	call(u, "GET", "documents?plot_id=1", nil, 403)
	call(u, "GET", "plots/1/history", nil, 403)
	call(a, "POST", "dictionaries/unknown", obj{"name": "X"}, 400)
	t.Log("dictionaries, owners and plot CRUD")
	call(a, "GET", "dictionaries", nil, 200)
	call(r, "POST", "dictionaries/regions", obj{"name": "Test"}, 403)
	call(a, "POST", "dictionaries/regions", obj{"name": "Тест"}, 201)
	call(a, "PUT", "dictionaries/regions/7", obj{"name": "Демо", "active": false}, 200)
	call(r, "POST", "owners", obj{"name": "Пример", "type_id": 1}, 201)
	call(r, "PUT", "owners/19", obj{"name": "Пример 2", "type_id": 2}, 200)
	call(r, "GET", "owners?q=2", nil, 200)
	part := func(num string, area float64, x float64) obj {
		return obj{"number": num, "area": area, "cost": 450000, "geometry": obj{"type": "Polygon", "coordinates": [][][]float64{{{x, 43}, {x + 0.01, 43}, {x, 43.01}, {x, 43}}}}}
	}
	p := part("20-555-000-111", 123.45, 76)
	for k, v := range (obj{"region_id": 1, "district_id": 1, "settlement_id": 1, "address": "Учебный дом", "category_id": 2, "purpose_id": 2, "ownership_id": 1, "right_id": 1, "owner_id": 1, "divisible": true, "status": "registered"}) {
		p[k] = v
	}
	p["district_id"] = 2
	call(r, "POST", "plots", p, 400)
	p["district_id"] = 1
	p["right_id"] = 3
	call(r, "POST", "plots", p, 400)
	p["right_id"] = 1
	key := "plots/" + fmt.Sprint(read(call(r, "POST", "plots", p, 201))["id"])
	call(r, "POST", "plots", p, 409)
	p["area"] = 550.25
	p["cost"] = 600000
	p["geometry"] = part("", 1, 78)["geometry"]
	call(r, "PUT", key, p, 200)
	if read(call(r, "GET", key, nil, 200))["hectares"] != 0.055025 {
		t.Fatal("hectares")
	}
	call(r, "PATCH", key+"/owner", obj{"owner_id": 19}, 200)
	call(a, "GET", "owners/19/plots", nil, 200)
	pid := read(call(r, "GET", key, nil, 200))["id"]
	doc := obj{"plot_id": pid, "type_id": 1, "number": "X", "issuer": "Тест", "issued": "2026-01-01"}
	did := fmt.Sprint(read(call(r, "POST", "documents", doc, 201))["id"])
	doc["number"] = "Y"
	call(r, "PUT", "documents/"+did, doc, 200)
	eid := fmt.Sprint(read(call(r, "POST", "encumbrances", obj{"plot_id": pid, "type_id": 1, "description": "Тест", "basis": "X", "start_date": "2020-01-01"}, 201))["id"])
	call(r, "GET", fmt.Sprint("documents?plot_id=", pid), nil, 200)
	call(r, "GET", fmt.Sprint("encumbrances?plot_id=", pid), nil, 200)
	call(r, "PATCH", "encumbrances/"+eid+"/release", nil, 200)
	ext := read(call(r, "GET", key+"/extract", nil, 200))
	if ext["documents"].([]any)[0].(obj)["number"] != "Y" || ext["encumbrances"].([]any)[0].(obj)["status"] != "released" {
		t.Fail()
	}
	call(a, "DELETE", key, obj{"reason": "Тест"}, 204)
	call(r, "PUT", key, p, 409)
	call(a, "POST", key+"/restore", nil, 200)
	call(r, "GET", key+"/history?action=transfer", nil, 200)
	call(a, "GET", "audit?user_id=2&plot_id=1", nil, 200)
	call(a, "GET", "users", nil, 200)
	for _, keyName := range []string{"area", "cost", "geometry"} {
		if call(r, "GET", key+"/history?action="+keyName, nil, 200) == "[]" {
			t.Fatal(keyName)
		}
	}
	t.Log("split, merge, database rollback, lineage, restore guard")
	left, right := part("20-555-001-201", 400, 76), part("20-101-001-002", 600, 77)
	split := obj{"parts": []obj{left, right}}
	call(r, "POST", "plots/4/split", split, 409)
	call(r, "POST", "plots/5/split", split, 409)
	call(r, "POST", "plots/1/split", split, 409)
	var count int
	if e := db.QueryRow(ctx, "SELECT (SELECT count(*) FROM land_plot_operations)+(SELECT count(*) FROM audit_logs WHERE action='split')+(SELECT count(*) FROM land_plots WHERE number='20-555-001-201')").Scan(&count); e != nil || count != 0 {
		t.Fatal("rollback", count, e)
	}
	if read(call(r, "GET", "plots/1", nil, 200))["status"] != "registered" {
		t.Fatal("archive survived rollback")
	}
	right["number"] = "20-555-001-202"
	right["area"] = 590
	call(r, "POST", "plots/1/split", split, 400)
	right["area"] = 600
	ids := read(call(r, "POST", "plots/1/split", split, 201))["ids"].([]any)
	if len(ids) != 2 {
		t.Fail()
	}
	call(a, "POST", "plots/1/restore", nil, 409)
	merge := obj{"ids": []int{2, 2}, "result": part("20-101-001-003", 55, 76)}
	call(r, "POST", "plots/merge", merge, 400)
	merge["ids"] = []int{2, 8}
	call(r, "POST", "plots/merge", merge, 409)
	merge["ids"] = []int{2, 3}
	call(r, "POST", "plots/merge", merge, 409)
	merge["result"] = part("20-555-001-203", 55, 76)
	result := read(call(r, "POST", "plots/merge", merge, 201))["ids"].([]any)[0]
	merged := read(call(r, "GET", fmt.Sprint("plots/", result), nil, 200))
	if merged["area"] != float64(1000) || len(merged["operations"].([]any)) != 1 || len(merged["documents"].([]any)) != 0 {
		t.Fail()
	}
	call(a, "POST", "plots/2/restore", nil, 409)

	t.Log("concurrent attempts on one plot")
	codes := make(chan int, 2)
	start := make(chan struct{})
	for i := 0; i < 2; i++ {
		go func(n int) {
			<-start
			data, _ := json.Marshal(obj{"parts": []obj{part(fmt.Sprintf("20-444-111-%03d", n*2), 250, 76), part(fmt.Sprintf("20-444-111-%03d", n*2+1), 750, 77)}})
			req := httptest.NewRequest("POST", fmt.Sprint("/api/plots/", result, "/split"), bytes.NewReader(data))
			req.Header.Set("Authorization", "Bearer "+r)
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, req)
			codes <- rec.Code
		}(i)
	}
	close(start)
	x, y := <-codes, <-codes
	if !(x == 201 && y == 409 || x == 409 && y == 201) {
		t.Fatalf("concurrency: %d %d", x, y)
	}
	for _, path := range []string{"/", "/swagger", "/openapi.json", "/assets/app.js"} {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest("GET", path, nil))
		if w.Code != 200 || w.Body.Len() == 0 {
			t.Error(path)
		}
	}
}
