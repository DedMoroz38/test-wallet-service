package httpapi

import (
	"net/http"
	"strings"

	"github.com/DedMoroz38/test-wallet-service/internal/apperr"
	"github.com/DedMoroz38/test-wallet-service/internal/service"
)

type API struct {
	handler http.Handler
	token   string
	svc     *service.Service
}

func New(token string, svc *service.Service) *API {
	a := &API{token: token, svc: svc}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /players/{id}/balance", a.getBalance)
	mux.HandleFunc("POST /transactions", a.applyTransaction)
	mux.HandleFunc("DELETE /transactions/{transactionId}", a.cancelTransaction)
	a.handler = a.auth(mux)
	return a
}

func (a *API) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	a.handler.ServeHTTP(w, r)
}

func (a *API) auth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw := r.Header.Get("Authorization")
		token, ok := strings.CutPrefix(raw, "Bearer ")
		if !ok || token != a.token {
			writeError(w, apperr.Unauthorized())
			return
		}
		next.ServeHTTP(w, r)
	})
}
