// shortlink is a small URL shortener with click counts and a JSON API.
package main

import (
	"flag"
	"log"
	"net/http"
	"time"
)

func main() {
	addr := flag.String("addr", ":8080", "address to listen on")
	data := flag.String("data", "data/links.json", "file to keep links in")
	base := flag.String("base", "", "public address for short URLs (default http://localhost<addr>)")
	flag.Parse()

	if *base == "" {
		*base = "http://localhost" + *addr
	}
	store, err := OpenStore(*data)
	if err != nil {
		log.Fatalf("could not open %s: %v", *data, err)
	}
	srv := &http.Server{
		Addr:              *addr,
		Handler:           (&Server{store: store, base: *base}).Routes(),
		ReadHeaderTimeout: 5 * time.Second,
	}
	log.Printf("shortlink listening on %s, saving to %s", *base, *data)
	log.Fatal(srv.ListenAndServe())
}
