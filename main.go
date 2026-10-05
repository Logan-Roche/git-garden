package main

import (
	"flag"
	"log"
	"net/http"

	"github.com/Logan-Roche/git-garden/internal/api"
	"github.com/Logan-Roche/git-garden/internal/db"
)

func main() {
	addr := flag.String("addr", "127.0.0.1:5000", "address to listen on")
	dbPath := flag.String("db", "gitgarden.db", "SQLite database file")
	flag.Parse()

	conn, err := db.Open(*dbPath)
	if err != nil {
		log.Fatal(err)
	}
	defer conn.Close()

	mux := http.NewServeMux()
	api.New(conn).Routes(mux)

	log.Printf("Git Garden running at http://%s", *addr)
	log.Fatal(http.ListenAndServe(*addr, mux))
}
