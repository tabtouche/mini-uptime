package store

import (
	"sync"

	"github.com/tabtouche/mini-uptime/internal/site"
)

type MemoryStore struct {
	sites  map[int64]site.Site
	nextID int64
	mu     sync.Mutex
}

func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		sites: make(map[int64]site.Site),
	}
}

func (mem *MemoryStore) RegisterSite(URL string) site.Site {
	mem.mu.Lock()
	defer mem.mu.Unlock()
	mem.nextID++
	thisSite := site.Site{ID: mem.nextID, URL: URL}
	mem.sites[mem.nextID] = thisSite

	return thisSite
}

func (mem *MemoryStore) ListSites() []site.Site {
	mem.mu.Lock()
	defer mem.mu.Unlock()
	listedSites := []site.Site{}

	for _, s := range mem.sites {
		listedSites = append(listedSites, s)
	}

	return listedSites
}
