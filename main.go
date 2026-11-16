package main

import (
	"embed"
	"errors"
	"flag"
	"io/fs"
	"log"
	"mime"
	"net/http"
	"os"

	"github.com/Logan-Roche/git-garden/internal/api"
	"github.com/Logan-Roche/git-garden/internal/db"
)

// The React frontend is built into web/dist (`npm run build` in web/) and
// compiled into the binary, so the whole app ships as one file.
//
//go:embed web/dist
var staticFiles embed.FS

func main() {
	addr := flag.String("addr", "127.0.0.1:5000", "address to listen on")
	dbPath := flag.String("db", "gitgarden.db", "SQLite database file")
	seedDemo := flag.Bool("seed-demo", false, "fill an empty garden with example beds and history")
	reset := flag.Bool("reset", false, "delete the database before starting")
	flag.Parse()

	// Some Windows machines map .js to text/plain in the registry, which
	// browsers refuse for module scripts. Pin the right types.
	_ = mime.AddExtensionType(".js", "text/javascript; charset=utf-8")
	_ = mime.AddExtensionType(".css", "text/css; charset=utf-8")

	if *reset {
		if err := os.Remove(*dbPath); err != nil && !errors.Is(err, fs.ErrNotExist) {
			log.Fatal(err)
		}
	}

	conn, err := db.Open(*dbPath)
	if err != nil {
		log.Fatal(err)
	}
	defer conn.Close()

	server := api.New(conn)
	if *seedDemo {
		if err := server.SeedDemo(); err != nil {
			log.Fatal(err)
		}
		log.Print("Demo garden ready. Try planting tomatoes in the side yard, then in the herb box.")
	}

	frontend, err := fs.Sub(staticFiles, "web/dist")
	if err != nil {
		log.Fatal(err)
	}

	mux := http.NewServeMux()
	server.Routes(mux)
	mux.Handle("/", http.FileServer(http.FS(frontend)))

	log.Printf("Git Garden running at http://%s", *addr)
	log.Fatal(http.ListenAndServe(*addr, mux))
}
