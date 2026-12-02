package main

import (
    "fmt"
    "context"
)

func handlerFeeds(s *state, cmd command) error {
    if len(cmd.args) != 0 {
        return fmt.Errorf("no arguments neede for 'feeds' command")
    }
    fds, err := s.db.GetFeeds(context.Background())
    if err != nil {
        return err
    }

    for i := 0; i < len(fds) ; i++ {
        fmt.Printf("\nFeed # %v:\n", i+1)
        fmt.Printf("Feed Name: %s\n", fds[i].Name)
        fmt.Printf("URL: %s\n", fds[i].Url)
        fmt.Printf("User Name: %s\n", fds[i].UserName)
        fmt.Printf("Created At: %s\n", fds[i].CreatedAt.Format("Jan 2, 2006 3:04 PM"))
        fmt.Printf("Last Fetched At: %s\n", fds[i].LastFetchedAt.Time.Format("Jan 2, 2006 3:04 PM"))
    }
    return nil
}

