package main

import (
	"database/sql"
	"log"
	"os"

	_ "github.com/lib/pq"
	"github.com/pablosukaban/go-rss/internal/config"
	"github.com/pablosukaban/go-rss/internal/database"
)

// https://hnrss.org/newest
// https://www.wagslane.dev/index.xml

type state struct {
	cfg *config.Config
	db  *database.Queries
}

// psql 'postgres://ilya:@localhost:5432/gator'

func main() {
	cfg, err := config.Read()
	if err != nil {
		log.Fatalf("error reading config: %v", err)
	}

	commandsList := createCommands()
	commandsList.register("login", handlerLogin)
	commandsList.register("register", handlerRegister)
	commandsList.register("reset", handlerReset)
	commandsList.register("users", handlerUsers)
	commandsList.register("agg", handlerAgg)
	commandsList.register("addfeed", middlewareLoggedIn(handlerAddFeed))
	commandsList.register("feeds", handlerFeeds)
	commandsList.register("follow", middlewareLoggedIn(handlerFollow))
	commandsList.register("following", middlewareLoggedIn(handlerFollowing))
	commandsList.register("unfollow", middlewareLoggedIn(handlerUnfollow))

	db, err := sql.Open("postgres", cfg.DbUrl)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()
	stateDB := database.New(db)

	mainState := &state{
		cfg: &cfg,
		db:  stateDB,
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

	// fmt.Printf("Read config: %+v\n", cfg)
}
