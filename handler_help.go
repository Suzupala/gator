package main

import "fmt"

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
