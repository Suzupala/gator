package main

import (
    "context"
    "fmt"
    "time"

    "github.com/google/uuid"
    "github.com/suzupala/gator/internal/database"
)

func handlerFollow(s *state, cmd command, user database.User) error {
    if len(cmd.args) != 1 {
        return fmt.Errorf("too few or too many arguments\n")
    }
    feedID, err := s.db.GetFeedIdByURL(context.Background(), cmd.args[0])
    if err != nil {
        return fmt.Errorf("invalid feed url\n")
    }
    currentTime := time.Now()
    followParams := database.CreateFeedFollowParams {
        ID: uuid.New(),
        CreatedAt: currentTime,
        UpdatedAt: currentTime,
        UserID: user.ID,
        FeedID: feedID,
    }
    newFollow, err := s.db.CreateFeedFollow(context.Background(), followParams)
    if err != nil {
        return err
    }
    fmt.Printf("user %s now follows feed %s\n", newFollow.UserName, newFollow.FeedName)
    return nil
}


