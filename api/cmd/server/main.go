// Command server runs the Riichi Pro Trainer API.
//
//	DATA_DIR  content folder (default ../data, as when run from riichi-pro-trainer/api)
//	PORT      listen port (default 8080)
//	PROGRESS_STORE  off (default) | memory | file: where the server keeps learners' progress.
//	                "off" means the web app keeps it in the browser only.
//	PROGRESS_FILE   path of the JSON file for PROGRESS_STORE=file (default: the temp folder)
package main

import (
	"flag"
	"log"
	"net/http"
	"os"
	"time"

	"riichi-pro-trainer/api/auth"
	"riichi-pro-trainer/api/server"
	"riichi-pro-trainer/api/store"
)

func env(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

func main() {
	// -healthcheck: ask the running server for /api/health and exit 0 or 1.
	// Docker uses it because the distroless image has no curl.
	check := flag.Bool("healthcheck", false, "probe the local server and exit")
	flag.Parse()
	if *check {
		resp, err := http.Get("http://127.0.0.1:" + env("PORT", "8080") + "/api/health")
		if err != nil || resp.StatusCode != http.StatusOK {
			os.Exit(1)
		}
		return
	}
	s, err := server.New(env("DATA_DIR", "../data"))
	if err != nil {
		log.Fatalf("loading content: %v", err)
	}
	progress, err := store.Open(env("PROGRESS_STORE", "off"), os.Getenv("PROGRESS_FILE"))
	if err != nil {
		log.Fatalf("progress store: %v", err)
	}
	if progress != nil {
		// To use real accounts later, pass a different Authenticator here (see auth/login_stub.go).
		s.UseProgress(progress, auth.ClientID{})
		log.Printf("progress store: %s (%s)", progress.Kind(), auth.ClientID{}.Kind())
	}
	srv := &http.Server{
		Addr:              ":" + env("PORT", "8080"),
		Handler:           s.Handler(),
		ReadHeaderTimeout: 5 * time.Second, // guards against slow-header clients
	}
	log.Printf("listening on %s", srv.Addr)
	log.Fatal(srv.ListenAndServe())
}
