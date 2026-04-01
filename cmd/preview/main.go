package main

import (
	"context"
	"flag"
	"fmt"
	"os"

	"launch-tui-macos/internal/launchd"
)

func main() {
	limit := flag.Int("limit", 30, "max number of services to print")
	flag.Parse()

	catalog, err := launchd.NewSystemCatalog()
	if err != nil {
		fmt.Fprintf(os.Stderr, "init catalog: %v\n", err)
		os.Exit(1)
	}

	services, err := catalog.ListServices(context.Background())
	if err != nil {
		fmt.Fprintf(os.Stderr, "list services: %v\n", err)
		os.Exit(1)
	}

	max := *limit
	if max <= 0 || max > len(services) {
		max = len(services)
	}

	fmt.Printf("services découverts: %d (affichage: %d)\n\n", len(services), max)
	for i := 0; i < max; i++ {
		s := services[i]
		fmt.Printf("%s %-42s %-8s %s\n", s.Status.Emoji(), s.Label, s.Type, s.PlistPath)
	}
}
