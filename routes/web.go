package routes

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/graphnodes"
	"app/handlers/sessions"
	"app/handlers/simulations"
	"app/handlers/tickets"
	"app/handlers/triagenotes"
)

func Web(route *routing.Router, cfg *config.Config) {
	route.Redirect("/", "/tickets")

	route.Middleware(auth.RedirectIfAuthenticated{}).Group(func(route *routing.Router) {
		route.Get("/login", sessions.Create).Name("login")
		route.Post("/login", sessions.Store)
	})

	route.Middleware(auth.Authenticate{}).Group(func(route *routing.Router) {
		route.Post("/logout", sessions.Destroy).Name("logout")

		route.Get("/tickets", tickets.Index).Name("tickets.index")
		route.Post("/tickets/{ticket}/notes", triagenotes.Store).Name("tickets.notes.store")
		route.Get("/graph/{kind}/{id}", graphnodes.Show).Name("graph.show")
		route.Get("/simulation", simulations.Show).Name("simulation.show")
		route.Post("/simulation", simulations.Store).Name("simulation.store")
	})

	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}
