package main

import (
    "fmt"
    "context"
    "strconv"

    "github.com/suzupala/gator/internal/database"
)

func handlerBrowse(s *state, cmd command, user database.User) error {
    var limit int32
    if len(cmd.args) == 0 {
        limit = 2
    } else if len(cmd.args) == 1 {
        limit64, err := strconv.ParseInt(cmd.args[0], 10, 32)
        if err != nil {
            return fmt.Errorf("invalid limit value\n")
        }
        limit = int32(limit64)
    } else {
        return fmt.Errorf("too many arguments, a maximum of 1 argument accepted\n")
    }
    getPostParams := database.GetPostsForUserParams {
        UserID: user.ID,
        Limit: limit,
    }
    posts, err := s.db.GetPostsForUser(context.Background(), getPostParams)
    if err != nil {
        fmt.Printf("failed to get posts for user\n")
        return err
    }
    for i := range posts {
        fmt.Printf("\n\n")
        fmt.Printf("Feed Name: %s\n", posts[i].FeedName)
        fmt.Printf("Title: %s\n", posts[i].Title)
        fmt.Printf("Link: %s\n\n", posts[i].Url)
        fmt.Printf("Description: %s\n", posts[i].Description.String)
        fmt.Printf("Date Published: %s\n\n", posts[i].PublishedAt.Time.Format("Mon Jan 2, 2006"))
        fmt.Printf("==========================================\n")
    }
    return nil
}

