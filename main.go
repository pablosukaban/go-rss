package main

import (
	"fmt"
	"log"
	"os"

	"github.com/pablosukaban/go-rss/internal/config"
)

type state struct {
	cfg *config.Config
}

// psql 'postgres://ilya:@localhost:5432/gator'

func main() {
	cfg, err := config.Read()
	if err != nil {
		log.Fatalf("error reading config: %v", err)
	}

	commandsList := createCommands()
	commandsList.register("login", handlerLogin)

	mainState := &state{
		cfg: &cfg,
	}

	if len(os.Args) < 2 {
		log.Fatal("Usage: cli <command> [args...]")
	}

	cmdName := os.Args[1]
	cmdArgs := os.Args[2:]

	err = commandsList.run(mainState, command{
		Name: cmdName,
		Args: cmdArgs,
	})

	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("Read config: %+v\n", cfg)
}
