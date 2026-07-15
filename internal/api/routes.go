package api

import (
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

func (api *Api) BindRoutes() {

	api.Router.Use(
		middleware.Recoverer,
		middleware.Logger,
		middleware.RequestID,
	)

	api.Router.Route("/api", func(r chi.Router) {
		r.Route("/v1", func(r chi.Router) {
			r.Route("/conta", func(r chi.Router) {
				r.Post("/", api.handleCreatePFAccount)
				r.Post("/transferencia", api.handleCreatePFAccount)
				r.Get("/{account_type}/{account_id}/saldo", api.handleAccountBalance)
				r.Post("/{account_type}/{account_id}/deposito", api.handleDeposit)
				r.Post("/{account_type}/{account_id}/saque", api.handleWithdraw)
				r.Delete("/{account_type}/{account_id}", api.handleCreatePFAccount)
			})
		})
	})

}
