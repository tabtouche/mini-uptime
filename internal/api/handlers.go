package api

import (
	"encoding/json"
	"net/http"

	"github.com/tabtouche/mini-uptime/internal/store"
)

type Handler struct {
	store *store.MemoryStore
}

func NewHandler(s *store.MemoryStore) *Handler {
	return &Handler{store: s}
}

func (hand *Handler) PostSites(w http.ResponseWriter, req *http.Request) {
	var s struct {
		URL string `json:"url"`
	}

	if err := json.NewDecoder(req.Body).Decode(&s); err != nil {
		http.Error(w, "json invalide", http.StatusBadRequest)
		return
	}
	created := hand.store.RegisterSite(s.URL)

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(created)
}

func (hand *Handler) GetSites(w http.ResponseWriter, req *http.Request) {
	listedSites := hand.store.ListSites()
	json.NewEncoder(w).Encode(listedSites)
}

func (hand *Handler) GetHealthz(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("ok"))
}
