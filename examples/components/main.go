//go:generate go run github.com/metruzanca/gothic/cmd/gothic generate .

package main

import (
	"log"
	"os"

	cathedral "github.com/metruzanca/cathedral"

	"github.com/metruzanca/gothic"
)

func main() {
	addr := ":8080"
	if port := os.Getenv("PORT"); port != "" {
		addr = ":" + port
	}
	s := cathedral.NewServer()
	s.MountApp("/", gothic.NewApp(NewModel()),
		gothic.WithDocument(gothic.Document{
			Title:       "Gothic components",
			Description: "Stateful components and client-side actions in gothic.",
		}),
	)
	log.Fatal(s.ListenAndServe(addr))
}
