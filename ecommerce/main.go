package main

import (
	"log"
	"net"
	"os"
)

func main() {
	addr := os.Getenv("ADDR")
	if addr == "" {
		addr = "127.0.0.1:8080"
	}
	listener, err := net.Listen("tcp", addr)
	if err != nil {
		log.Fatal(err)
	}
	log.Printf("南巷 listening on http://%s", listener.Addr())
	if err := serve(listener); err != nil {
		log.Fatal(err)
	}
}
