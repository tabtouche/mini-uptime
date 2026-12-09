package main

import (
	"net/http"

	"github.com/tabtouche/mini-uptime/internal/api"
)

func main() {
	mux := api.RegisterRoutes()
	http.ListenAndServe(":8080", mux)
}
