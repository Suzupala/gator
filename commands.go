package main

import (
	"context"
	"fmt"

	"github.com/suzupala/gator/internal/database"
)

/*
contents:
commands and command structs and methods
registerCommands
handlerHelp
middlewareLoggedIn
*/

type commands struct {
	cmds map[string]func(*state, command) error
}

type command struct {
	name string
	args []string
}

func (c *commands) run(s *state, cmd command) error {
	call, ok := c.cmds[cmd.name]
	if !ok {
		return fmt.Errorf("command not found")
	}
	err := call(s, cmd)
	return err
}

func (c *commands) register(name string, f func(*state, command) error) {
	c.cmds[name] = f
}

func registerCommands(c *commands) {

	c.register("login", handlerLogin)
	c.register("register", handlerRegister)
	c.register("reset", handlerReset)
	c.register("users", handlerGetUsers)
	c.register("agg", middlewareLoggedIn(handlerAgg))
	c.register("addfeed", middlewareLoggedIn(handlerAddFeed))
	c.register("feeds", handlerFeeds)
	c.register("follow", middlewareLoggedIn(handlerFollow))
	c.register("following", middlewareLoggedIn(handlerFollowing))
	c.register("unfollow", middlewareLoggedIn(handlerUnfollow))
	c.register("browse", middlewareLoggedIn(handlerBrowse))
	c.register("help", handlerHelp)
}

func handlerHelp(s *state, cmd command) error {
	fmt.Println("Usage: gator <command> [args]")
	fmt.Println()
	fmt.Println("Commands:")
	fmt.Printf("%-26s %s\n", " login <name>", "switch to an existing user")
	fmt.Printf("%-26s %s\n", " register <name>", "create a new user and log in")
	fmt.Printf("%-26s %s\n", " reset", "delete all users")
	fmt.Printf("%-26s %s\n", " users", "list of all users")
	fmt.Printf("%-26s %s\n", " agg <interval>", "scrape feeds e.g. 5s")
	fmt.Printf("%-26s %s\n", " addfeed <feed name> <url>", "add a feed and follow it")
	fmt.Printf("%-26s %s\n", " feeds", "list of all feeds")
	fmt.Printf("%-26s %s\n", " follow <url>", "follow an existing feed")
	fmt.Printf("%-26s %s\n", " following", "list the feeds you follow")
	fmt.Printf("%-26s %s\n", " unfollow <url>", "unfollow a feed")
	fmt.Printf("%-26s %s\n", " browse [limit]", "browse recent posts (default 2)")
	return nil
}

func middlewareLoggedIn(handler func(s *state, cmd command, user database.User) error) func(*state, command) error {
	return func(s *state, cmd command) error {
		currentUser, err := s.db.GetUser(context.Background(), s.cfg.CurrentUserName)
		if err != nil {
			fmt.Printf("invalid user\n")
			return err
		}
		return handler(s, cmd, currentUser)
	}

}
