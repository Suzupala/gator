package main

import (
    "context"
    "fmt"

    "github.com/suzupala/gator/internal/database"
)

func handlerUnfollow(s *state, cmd command, user database.User) error {
    if len(cmd.args) != 1 {
        fmt.Printf("too few or too many arguments, need exactly one url\n")
    }
    feedID, err := s.db.GetFeedIdByURL(context.Background(), cmd.args[0])
    if err != nil {
        fmt.Printf("invalid feed url\n")
        return err
    }
    unfollowParams := database.UnfollowParams {
        UserID: user.ID,
        FeedID: feedID,
    }
    err = s.db.Unfollow(context.Background(), unfollowParams)
    if err != nil {
        return err
    }
    fmt.Printf("user %s unfollowed feed %s\n", user.ID, feedID)
    return nil
}
