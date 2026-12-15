// kitdocs serves the kit's documentation page: every component, rendered by the kit, with its code.
//
//	go run ./cmd/kitdocs            # http://localhost:8080/
//	PORT=8091 BASE_PATH=/kit go run ./cmd/kitdocs
package main

import (
	"log"

	"github.com/evilclub-org/kit/docs"
	"github.com/evilclub-org/kit/evil"
)

func main() {
	h, err := docs.Handler(evil.Base())
	if err != nil {
		log.Fatal(err)
	}
	evil.Run(h)
}
