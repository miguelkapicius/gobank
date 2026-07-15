package api

import (
	"github.com/go-chi/chi/v5"
	"github.com/miguelkapicius/gobank/internal/services"
)

type Api struct {
	Router         *chi.Mux
	AccountService services.AccountService
}
