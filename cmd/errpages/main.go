// errpages writes the kit's error pages as self-contained HTML files (stylesheet inline, no
// scripts), for Caddy to serve when an app is down or a path doesn't exist:
//
//	go run github.com/evilclub-org/kit/cmd/errpages -out ../infra/caddy/errors
//
// It writes 404.html, 500.html, 502.html, 503.html and 410.html (archived events).
package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"path/filepath"

	"github.com/evilclub-org/kit/ui"
)

func main() {
	out := flag.String("out", "errors", "folder to write the pages into")
	flag.Parse()

	site, err := ui.New(ui.Config{}, nil, "")
	if err != nil {
		log.Fatal(err)
	}
	if err := os.MkdirAll(*out, 0o755); err != nil {
		log.Fatal(err)
	}
	for _, code := range []int{404, 410, 500, 502, 503} {
		b, err := site.StaticError(code, ui.ErrorInfo{})
		if err != nil {
			log.Fatal(err)
		}
		f := filepath.Join(*out, fmt.Sprintf("%d.html", code))
		if err := os.WriteFile(f, b, 0o644); err != nil {
			log.Fatal(err)
		}
		fmt.Println("wrote", f)
	}
}
