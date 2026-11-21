package main

import (
	"flag"
	"log"
	"net"
	"net/http"
	"time"
)

const (
	defaultAddress    = "localhost:8088"
	readHeaderTimeout = 5 * time.Second
)

var seedTodos = []string{"Try rumble", "Read the README"}

func main() {
	addr := flag.String("addr", defaultAddress, "address to listen on")
	flag.Parse()

	listener, err := net.Listen("tcp", *addr)
	if err != nil {
		log.Fatal(err)
	}

	srv := &http.Server{
		Handler:           newServer(seedTodos...).routes(),
		ReadHeaderTimeout: readHeaderTimeout,
	}

	log.Printf("Listening on http://%s", *addr)
	log.Fatal(srv.Serve(listener))
}
