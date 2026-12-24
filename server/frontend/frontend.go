package frontend

import (
	"embed"
	"io/fs"
	"net/http"

	"github.com/thetnaingtn/sentai-fanatic/internal/config"
	"github.com/thetnaingtn/sentai-fanatic/store"
)

//go:embed dist/*
var embedFiles embed.FS

// Assets returns the built React application for desktop and server use.
func Assets() (fs.FS, error) {
	return fs.Sub(embedFiles, "dist")
}

type FrontendService struct {
	Store  *store.Store
	Config *config.Config
}

func NewFrontendService(store *store.Store, config *config.Config) *FrontendService {
	return &FrontendService{
		Store:  store,
		Config: config,
	}
}

func (*FrontendService) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	distFS, err := fs.Sub(embedFiles, "dist")
	if err != nil {
		panic(err)
	}

	http.FileServer(http.FS(distFS)).ServeHTTP(w, r)
}
