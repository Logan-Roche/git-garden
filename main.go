package main

import (
	"embed"
	"flag"
	"io/fs"
	"log"
	"mime"
	"net/http"

	"github.com/Logan-Roche/git-garden/internal/api"
	"github.com/Logan-Roche/git-garden/internal/db"
)

// The frontend is compiled into the binary, so the whole app ships as one file.
//
//go:embed static
var staticFiles embed.FS

func main() {
	addr := flag.String("addr", "127.0.0.1:5000", "address to listen on")
	dbPath := flag.String("db", "gitgarden.db", "SQLite database file")
	flag.Parse()

	// Some Windows machines map .js to text/plain in the registry, which
	// browsers refuse for module scripts. Pin the right types.
	_ = mime.AddExtensionType(".js", "text/javascript; charset=utf-8")
	_ = mime.AddExtensionType(".css", "text/css; charset=utf-8")

	conn, err := db.Open(*dbPath)
	if err != nil {
		log.Fatal(err)
	}
	defer conn.Close()

	frontend, err := fs.Sub(staticFiles, "static")
	if err != nil {
		log.Fatal(err)
	}

	mux := http.NewServeMux()
	api.New(conn).Routes(mux)
	mux.Handle("/", http.FileServer(http.FS(frontend)))

	log.Printf("Git Garden running at http://%s", *addr)
	log.Fatal(http.ListenAndServe(*addr, mux))
}
