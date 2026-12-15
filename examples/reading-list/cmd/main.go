// Command reading-list starts the reading list app as a standalone HTTP
// server. The docs site mounts the same handler at /apps/reading-list/.
//
// Flags / environment:
//
//	PORT    listen port (default 8096)
//	LVT_DEV_MODE=true   alias for --dev
//	--dev   accept any localhost origin and load the client in dev mode
package main

import (
	"flag"
	"log"
	"net/http"
	"os"

	"github.com/livetemplate/livetemplate"

	readinglist "github.com/livetemplate/docs/examples/reading-list"
)

func main() {
	dev := flag.Bool("dev", false, "enable dev mode (permissive origin checks, dev-mode template assets)")
	flag.Parse()

	port := os.Getenv("PORT")
	if port == "" {
		port = "8096"
	}

	var opts []livetemplate.Option
	if *dev || os.Getenv("LVT_DEV_MODE") == "true" {
		opts = append(opts, livetemplate.WithDevMode(true))
	}

	log.Printf("reading-list listening on :%s", port)
	if err := http.ListenAndServe(":"+port, readinglist.Handler(opts...)); err != nil {
		log.Fatal(err)
	}
}
