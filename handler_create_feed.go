package main

import (
    "context"
    "fmt"
    "time"

  	"github.com/suzupala/gator/internal/database"
    "github.com/google/uuid"
)

func handlerAddFeed(s *state, cmd command, user database.User) error {
    if len(cmd.args) != 2 {
        return fmt.Errorf("need two arguments, 'name' and 'url'\n")
    }
    
    currentTime := time.Now()

    feedParams := database.CreateFeedParams{
        ID: uuid.New(),
        CreatedAt: currentTime,
        UpdatedAt: currentTime,
        Name: cmd.args[0],
        Url: cmd.args[1],
        UserID: user.ID,
    }

    feed, err := s.db.CreateFeed(context.Background(), feedParams)
    if err != nil {
        fmt.Printf("error creating or returning feed\n")
        return err
    }
    followParams := database.CreateFeedFollowParams {
        ID: uuid.New(),
        CreatedAt: currentTime,
        UpdatedAt: currentTime,
        UserID: feedParams.UserID,
        FeedID: feedParams.ID,
    }
    _, err = s.db.CreateFeedFollow(context.Background(), followParams)
    if err != nil {
        fmt.Printf("couldn't follow created feed\n")
    }
    fmt.Printf("\n%+v\n", feed)
    fmt.Printf("successfully added feed to database\n")
    return nil
}



