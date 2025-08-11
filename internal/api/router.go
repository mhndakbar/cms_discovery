package api

import (
	"net/http"

	"github.com/go-chi/chi/v5"
)

type RouterDeps struct {
	AuthMW    *AuthMiddleware
	CMS       *CMSHandler
	Users     *UserHandler
	Discovery *DiscoveryHandler
}

func NewRouter(d RouterDeps) http.Handler {
	r := chi.NewRouter()

	r.Get("/healthz", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("ok"))
	})

	r.Route("/v1", func(r chi.Router) {
		r.Route("/discovery", func(r chi.Router) {
			r.Get("/shows", d.Discovery.ListShows)
		})

		r.Route("/cms", func(r chi.Router) {
			r.Post("/login", d.Users.Login)
			r.Post("/register", d.Users.Register)

			r.Group(func(r chi.Router) {
				r.Use(d.AuthMW.Require)

				r.Post("/shows", d.CMS.CreateShow)
				r.Get("/shows/{id}", d.CMS.GetShow)
				r.Patch("/shows/{id}", d.CMS.UpdateShow)
				r.Delete("/shows/{id}", d.CMS.DeleteShow)
			})
		})
	})

	return r
}
