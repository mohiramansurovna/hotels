package controllers

import (
	"net/http"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/mohiramansurovna/hotels/backend/internal/interface/httputils"
)

type HealthController struct {
	pool *pgxpool.Pool
}

func NewHeealthController(pool *pgxpool.Pool) *HealthController {
	return &HealthController{pool: pool}
}

func (hc *HealthController) Routes(mux *http.ServeMux) {
	mux.HandleFunc("GET /health", hc.check)

}

func (hc *HealthController) check(w http.ResponseWriter, r *http.Request) {
	status, code := "ok", http.StatusOK
	if err := hc.pool.Ping(r.Context()); err != nil {
		status, code = "ping failed", http.StatusFailedDependency
	}
	httputils.WriteJson(w, code, map[string]string{"status": status})
}
