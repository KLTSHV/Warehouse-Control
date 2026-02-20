package httpapi

import (
	"encoding/csv"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strings"
	"time"
	"warehousecontrol/internal/auth"
	"warehousecontrol/internal/domain"
	"warehousecontrol/internal/repo"
	"warehousecontrol/internal/service"

	"github.com/go-chi/chi/v5"
)

type App struct {
	svc    *service.Service
	secret []byte
	debug  bool
}

func New(svc *service.Service, secret []byte, debug bool) *App {
	return &App{svc: svc, secret: secret, debug: debug}
}

func (a *App) Router() http.Handler {
	r := chi.NewRouter()

	// UI
	r.Get("/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write([]byte(uiHTML))
	})

	// auth
	r.Post("/auth/login", a.handleLogin)

	// protected
	r.Group(func(pr chi.Router) {
		pr.Use(auth.Middleware(a.secret))

		pr.Get("/items", a.handleListItems)
		pr.Post("/items", a.handleCreateItem)
		pr.Put("/items/{id}", a.handleUpdateItem)
		pr.Delete("/items/{id}", a.handleDeleteItem)

		pr.Get("/items/{id}/history", a.handleHistory)
		pr.Get("/items/{id}/history.csv", a.handleHistoryCSV)
	})

	return r
}

func (a *App) handleLogin(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Name string `json:"name"`
		Role string `json:"role"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSONErr(w, 400, "bad json")
		return
	}
	req.Name = strings.TrimSpace(req.Name)
	req.Role = strings.TrimSpace(req.Role)

	if req.Name == "" {
		req.Name = req.Role
	}
	if req.Role != "admin" && req.Role != "manager" && req.Role != "viewer" {
		writeJSONErr(w, 400, "bad role")
		return
	}

	tok, err := auth.Sign(a.secret, req.Name, req.Role, 24*time.Hour)
	if err != nil {
		writeJSONErr(w, 500, "sign error")
		return
	}
	writeJSON(w, 200, map[string]any{"token": tok, "role": req.Role, "name": req.Name})
}

func (a *App) handleListItems(w http.ResponseWriter, r *http.Request) {
	role := auth.RoleFrom(r.Context())
	items, err := a.svc.ListItems(r.Context(), role)
	if err != nil {
		a.fail(w, err)
		return
	}
	writeJSON(w, 200, items)
}

func (a *App) handleCreateItem(w http.ResponseWriter, r *http.Request) {
	role := auth.RoleFrom(r.Context())
	name := auth.NameFrom(r.Context()) // actor

	var it domain.Item
	if err := json.NewDecoder(r.Body).Decode(&it); err != nil {
		writeJSONErr(w, 400, "bad json")
		return
	}

	out, err := a.svc.CreateItem(r.Context(), name+"("+role+")", role, it)
	if err != nil {
		a.fail(w, err)
		return
	}
	writeJSON(w, 201, out)
}

func (a *App) handleUpdateItem(w http.ResponseWriter, r *http.Request) {
	role := auth.RoleFrom(r.Context())
	name := auth.NameFrom(r.Context())
	id := chi.URLParam(r, "id")

	var it domain.Item
	if err := json.NewDecoder(r.Body).Decode(&it); err != nil {
		writeJSONErr(w, 400, "bad json")
		return
	}

	out, err := a.svc.UpdateItem(r.Context(), name+"("+role+")", role, id, it)
	if err != nil {
		a.fail(w, err)
		return
	}
	writeJSON(w, 200, out)
}

func (a *App) handleDeleteItem(w http.ResponseWriter, r *http.Request) {
	role := auth.RoleFrom(r.Context())
	name := auth.NameFrom(r.Context())
	id := chi.URLParam(r, "id")

	if err := a.svc.DeleteItem(r.Context(), name+"("+role+")", role, id); err != nil {
		a.fail(w, err)
		return
	}
	w.WriteHeader(204)
}

func (a *App) handleHistory(w http.ResponseWriter, r *http.Request) {
	role := auth.RoleFrom(r.Context())
	itemID := chi.URLParam(r, "id")

	q := r.URL.Query()
	f := repo.HistoryFilter{
		From:   q.Get("from"),
		To:     q.Get("to"),
		Actor:  q.Get("actor"),
		Action: q.Get("action"),
		Limit:  200,
	}
	out, err := a.svc.History(r.Context(), role, itemID, f)
	if err != nil {
		a.fail(w, err)
		return
	}
	writeJSON(w, 200, out)
}

func (a *App) handleHistoryCSV(w http.ResponseWriter, r *http.Request) {
	role := auth.RoleFrom(r.Context())
	itemID := chi.URLParam(r, "id")

	q := r.URL.Query()
	f := repo.HistoryFilter{
		From:   q.Get("from"),
		To:     q.Get("to"),
		Actor:  q.Get("actor"),
		Action: q.Get("action"),
		Limit:  500,
	}
	rows, err := a.svc.History(r.Context(), role, itemID, f)
	if err != nil {
		a.fail(w, err)
		return
	}

	w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	w.Header().Set("Content-Disposition", `attachment; filename="history.csv"`)
	w.WriteHeader(200)

	cw := csv.NewWriter(w)
	_ = cw.Write([]string{"id", "item_id", "action", "changed_at", "changed_by"})
	for _, hr := range rows {
		_ = cw.Write([]string{
			itoa64(hr.ID),
			hr.ItemID,
			hr.Action,
			hr.ChangedAt.Format(time.RFC3339),
			hr.ChangedBy,
		})
	}
	cw.Flush()
}

func (a *App) fail(w http.ResponseWriter, err error) {
	log.Printf("api error: %v", err)

	code := 500
	msg := "internal error"

	switch {
	case errors.Is(err, domain.ErrBadInput):
		code = 400
		msg = "bad input"
	case errors.Is(err, domain.ErrNotFound):
		code = 404
		msg = "not found"
	case errors.Is(err, domain.ErrForbidden):
		code = 403
		msg = "forbidden"
	}

	if a.debug {
		msg = msg + ": " + err.Error()
	}
	writeJSONErr(w, code, msg)
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}

func writeJSONErr(w http.ResponseWriter, code int, msg string) {
	writeJSON(w, code, map[string]any{"error": msg})
}

func itoa64(n int64) string {
	if n == 0 {
		return "0"
	}
	sign := ""
	if n < 0 {
		sign = "-"
		n = -n
	}
	var b [32]byte
	i := len(b)
	for n > 0 {
		i--
		b[i] = byte('0' + n%10)
		n /= 10
	}
	return sign + string(b[i:])
}
