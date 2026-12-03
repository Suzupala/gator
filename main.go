package main

import (
	"fmt"
	"os"

	"database/sql"
	_ "github.com/lib/pq"
	"github.com/suzupala/gator/internal/config"
	"github.com/suzupala/gator/internal/database"
)

type state struct {
	cfg *config.Config
	db  *database.Queries
}

func main() {
	c, err := config.Read()
	if err != nil {
		fmt.Printf("%s", err)
		os.Exit(1)
	}

	db, err := sql.Open("postgres", c.DbUrl)
	if err != nil {
		os.Exit(1)
	}
	defer db.Close()

	dbQueries := database.New(db)

	currentState := state{
		cfg: &c,
		db:  dbQueries,
	}

	currentCommands := commands{
		cmds: make(map[string]func(*state, command) error),
	}
	registerCommands(&currentCommands)

	if len(os.Args) < 2 {
		fmt.Printf("no argument provided\n")
		os.Exit(1)
	}
	comm := command{
		name: os.Args[1],
		args: os.Args[2:],
	}
	err = currentCommands.run(&currentState, comm)
	if err != nil {
		fmt.Printf("%s", err)
		os.Exit(1)
	}
}
