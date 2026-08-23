package console

import (
	"embed"
	"io/fs"
	"net/http"
)

//go:embed pages
var pagesFS embed.FS

func servePage(w http.ResponseWriter, name string) {
	data, err := fs.ReadFile(pagesFS, "pages/"+name)
	if err != nil {
		http.Error(w, "page not found", http.StatusNotFound)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = w.Write(data)
}

func (s *Server) pageStrings(w http.ResponseWriter, _ *http.Request) {
	servePage(w, "strings.html")
}

func (s *Server) pageInverters(w http.ResponseWriter, _ *http.Request) {
	servePage(w, "inverters.html")
}

func (s *Server) pageAlerts(w http.ResponseWriter, _ *http.Request) {
	servePage(w, "alerts.html")
}

func (s *Server) pageAudit(w http.ResponseWriter, _ *http.Request) {
	servePage(w, "audit.html")
}
