package library

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/hex"
	"fmt"
	"net"
	"net/http"
	"os"
	"strings"
)

// MediaServer serves only imported videos, on loopback, behind a per-launch
// capability token. ServeContent supports byte ranges for seeking large files.
type MediaServer struct {
	server *http.Server
	base   string
}

func StartMedia(library *Library) (*MediaServer, error) {
	secret := make([]byte, 32)
	if _, err := rand.Read(secret); err != nil {
		return nil, err
	}
	token := hex.EncodeToString(secret)
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return nil, err
	}
	s := &MediaServer{base: "http://" + listener.Addr().String() + "/" + token + "/"}
	s.server = &http.Server{Handler: mediaHandler(library, token), ReadHeaderTimeout: 5e9}
	go s.server.Serve(listener)
	return s, nil
}

func mediaHandler(library *Library, token string) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		parts := strings.Split(strings.TrimPrefix(r.URL.Path, "/"), "/")
		if len(parts) != 2 || subtle.ConstantTimeCompare([]byte(parts[0]), []byte(token)) != 1 {
			http.NotFound(w, r)
			return
		}
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			w.Header().Set("Allow", "GET, HEAD")
			w.WriteHeader(http.StatusMethodNotAllowed)
			return
		}
		path, err := library.File(parts[1])
		if err != nil {
			http.NotFound(w, r)
			return
		}
		file, err := os.Open(path)
		if err != nil {
			http.Error(w, "Video is missing or cannot be read. Restore it to its original location.", http.StatusNotFound)
			return
		}
		defer file.Close()
		info, err := file.Stat()
		if err != nil || !info.Mode().IsRegular() {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("Referrer-Policy", "no-referrer")
		http.ServeContent(w, r, info.Name(), info.ModTime(), file)
	})
}

func (s *MediaServer) URL(id string) string { return fmt.Sprintf("%s%s", s.base, id) }
func (s *MediaServer) Close() error         { return s.server.Close() }
