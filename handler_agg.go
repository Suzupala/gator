package main

import (
    "fmt"
    "context"
    "log"
    "strings"
    "time"

    "database/sql"
    "github.com/google/uuid"
    "github.com/suzupala/gator/internal/database"
)

func scrapeFeeds(s *state) error {
    nextFeed, err := s.db.GetNextFeedToFetch(context.Background())
    if err != nil {
        fmt.Printf("no feeds in database\n")
        return err
    }
    currentTime := sql.NullTime {
        Time: time.Now(),
        Valid: true,
    }

    markFeedFetchedParams := database.MarkFeedFetchedParams {
        LastFetchedAt: currentTime,
        ID: nextFeed.ID,
    }
    err = s.db.MarkFeedFetched(context.Background(), markFeedFetchedParams)
    if err != nil {
        fmt.Printf("couldn't update feed fetch time\n")
        return err
    }
    feed, err := fetchFeed(context.Background(), nextFeed.Url)
    if err != nil {
        fmt.Printf("couldn't fetch feed:\n%v\n", err)
        return err
    }
    for i := range feed.Channel.Item {
        nowTime := time.Now()
        nullDesc := sql.NullString {
            String: feed.Channel.Item[i].Description,
            Valid: true,
        }
        parsed, err := time.Parse(time.RFC1123Z, feed.Channel.Item[i].PubDate)
        var parsedTime sql.NullTime
        if err == nil {
            parsedTime = sql.NullTime {
                Time: parsed,
                Valid: true,
            }
        } else {
            parsedTime = sql.NullTime {
                Time: time.Time{},
                Valid: false,
            }
        }
        postParams := database.CreatePostParams {
            ID: uuid.New(),
            CreatedAt: nowTime,
            UpdatedAt: nowTime,
            Title: feed.Channel.Item[i].Title,
            Url: feed.Channel.Item[i].Link,
            Description: nullDesc, 
            PublishedAt: parsedTime,
            FeedID: nextFeed.ID,
        }
        _, err = s.db.CreatePost(context.Background(), postParams)
        if err != nil {
            if !strings.Contains(err.Error(), "duplicate key value violates unique constraint") {
                log.Printf("failed to save post: %v", err)
            }
        }
    }
    fmt.Printf("Feed %s collected, %v posts found\n", feed.Channel.Title, len(feed.Channel.Item))
    return nil
}


func handlerAgg(s *state, cmd command, user database.User) error {
    if len(cmd.args) != 1 {
        fmt.Printf("too few or too many arguments for 'agg' command\n")
        return fmt.Errorf("need 1 argument\n")
    }
    time_between_reqs, err := time.ParseDuration(cmd.args[0])
    if err != nil {
        fmt.Printf("cannot parse duration\n")
        return err 
    }
    fmt.Printf("Collecting feeds every %s\n", time_between_reqs)
    ticker := time.NewTicker(time_between_reqs)
    defer ticker.Stop()
    for ; ; <-ticker.C {
        err = scrapeFeeds(s)
        if err != nil {
            fmt.Printf("error scraping feed\n")
        }
    }
    return nil
}

