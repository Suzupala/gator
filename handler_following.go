package main

import (
    "fmt"
    "context"

    "github.com/suzupala/gator/internal/database"
)

func handlerFollowing(s *state, cmd command, user database.User) error {
    if len(cmd.args) != 0 {
        return fmt.Errorf("no arguments neede for 'following' command")
    }
    follows, err := s.db.GetFeedFollowsForUser(context.Background(), user.Name)
    if err != nil {
        return err
    } 
    fmt.Printf("User %s is following the feeds listed below:\n", user.Name)
    for i := 0; i < len(follows) ; i++ {
        fmt.Printf("%s\n", follows[i].FeedName)
    }
    return nil
}

