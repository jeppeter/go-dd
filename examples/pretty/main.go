package main

import (
	"fmt"
	"net/http"

	"github.com/alecthomas/chroma/styles"
	"github.com/jeppeter/go-dd"
	"github.com/jeppeter/go-dd/p"
)

func main() {
	srv := &http.Server{
		Addr:    ":8080",
		Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}),
	}
	fmt.Println("--- monokai")
	p.New(
		p.WithDumpOptions(dd.WithExportedOnly()),
	).P(srv)

	fmt.Println("--- doom-one")
	p.New(
		p.WithStyle(styles.DoomOne),
		p.WithDumpOptions(dd.WithExportedOnly()),
	).P(srv)
}
