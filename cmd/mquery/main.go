package main

import (
	"context"
	"flag"
	"fmt"
	"os"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/ignacio/mquery/internal/app"
	"github.com/ignacio/mquery/internal/data"
)

func main() {
	uri := flag.String("uri", "", "MongoDB connection URI")
	flag.Parse()

	if *uri == "" {
		*uri = os.Getenv("MONGODB_URI")
	}

	cfg := app.DefaultConfig()
	connector := data.MongoConnector{}

	var store app.Store
	if *uri != "" {
		ctx, cancel := context.WithTimeout(context.Background(), cfg.ConnectTimeout)
		defer cancel()

		var err error
		store, err = connector.Connect(ctx, *uri)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Failed to connect: %v\n", err)
			os.Exit(1)
		}
	}

	model := app.NewModel(connector, store, *uri, cfg)
	p := tea.NewProgram(model, tea.WithAltScreen())
	if _, err := p.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}
