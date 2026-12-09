package api

import (
	"net/http"

	"github.com/tabtouche/mini-uptime/internal/store"
)

func RegisterRoutes() *http.ServeMux {
	mux := http.NewServeMux()
	memStore := store.NewMemoryStore()
	handl := NewHandler(memStore)
	mux.HandleFunc("GET /healthz", handl.GetHealthz)
	mux.HandleFunc("GET /sites", handl.GetSites)
	mux.HandleFunc("POST /sites", handl.PostSites)
	return mux
}
