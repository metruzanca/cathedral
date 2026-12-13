//go:generate go run github.com/metruzanca/gothic/cmd/gothic generate .

package main

import (
	_ "embed"
	"log"
	"net/http"
	"os"

	cathedral "github.com/metruzanca/cathedral"

	"github.com/metruzanca/gothic"
)

//go:embed style.css
var pageCSS []byte

func main() {
	addr := ":8080"
	if port := os.Getenv("PORT"); port != "" {
		addr = ":" + port
	}
	s := cathedral.NewServer()
	mountApp(s)
	log.Fatal(s.ListenAndServe(addr))
}

func mountApp(s *cathedral.Server) {
	s.Asset("/style.css", pageCSS)
	s.MountApp("/", gothic.NewAppFunc(func(r *http.Request) Model {
		return NewModel(r.URL.Path)
	}),
		gothic.WithDocument(gothic.Document{
			Title:       "Gothic router",
			Description: "Client-side routing and server-rendered deep links in gothic.",
		}),
	)
}
