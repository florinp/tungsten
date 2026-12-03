package routes

import (
	"net/http"

	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/services/linkapi"
)

func API(route *routing.Router, cfg *config.Config) {
	route.Get("/version", version)

	// A stand-in for an external links API, which the admin's links
	// resource reads and writes over HTTP (admin/links.go).
	links := http.StripPrefix("/api/demo/links", linkapi.Handler(linkapi.Store()))
	route.Handle("/demo/links", links)
	route.Handle("/demo/links/{rest...}", links)
}

func version(*web.Request) *web.Response {
	return web.JSON(map[string]string{"laravel": laravel.Version})
}
