package main

/*
contents: 
RSSFeed struct
fetchFeed func
scrapeFeeds func
handlerAgg func
*/

import (
	"context"
	"encoding/xml"
	"html"
	"io"
	"net/http"
	"fmt"
	"log"
	"strings"
	"time"

	"database/sql"
	"github.com/google/uuid"
	"github.com/suzupala/gator/internal/database"

)


type RSSFeed struct {
	Channel struct {
		Title       string    `xml:"title"`
		Link        string    `xml:"link"`
		Description string    `xml:"description"`
		Item        []RSSItem `xml:"item"`
	} `xml:"channel"`
}

type RSSItem struct {
	Title       string `xml:"title"`
	Link        string `xml:"link"`
	Description string `xml:"description"`
	PubDate     string `xml:"pubDate"`
}

func fetchFeed(ctx context.Context, feedURL string) (*RSSFeed, error) {
	req, err := http.NewRequestWithContext(ctx, "GET", feedURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "gator")
	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	var newFeed RSSFeed

	err = xml.Unmarshal(data, &newFeed)
	if err != nil {
		return nil, err
	}

	newFeed.Channel.Title = html.UnescapeString(newFeed.Channel.Title)
	newFeed.Channel.Description = html.UnescapeString(newFeed.Channel.Description)

	for i := range newFeed.Channel.Item {
		newFeed.Channel.Item[i].Title = html.UnescapeString(newFeed.Channel.Item[i].Title)
		newFeed.Channel.Item[i].Description = html.UnescapeString(newFeed.Channel.Item[i].Description)
	}
	return &newFeed, nil
}

func scrapeFeeds(s *state) error {
	nextFeed, err := s.db.GetNextFeedToFetch(context.Background())
	if err != nil {
		fmt.Printf("no feeds in database\n")
		return err
	}
	currentTime := sql.NullTime{
		Time:  time.Now(),
		Valid: true,
	}

	markFeedFetchedParams := database.MarkFeedFetchedParams{
		LastFetchedAt: currentTime,
		ID:            nextFeed.ID,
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
		nullDesc := sql.NullString{
			String: feed.Channel.Item[i].Description,
			Valid:  true,
		}
		parsed, err := time.Parse(time.RFC1123Z, feed.Channel.Item[i].PubDate)
		var parsedTime sql.NullTime
		if err == nil {
			parsedTime = sql.NullTime{
				Time:  parsed,
				Valid: true,
			}
		} else {
			parsedTime = sql.NullTime{
				Time:  time.Time{},
				Valid: false,
			}
		}
		postParams := database.CreatePostParams{
			ID:          uuid.New(),
			CreatedAt:   nowTime,
			UpdatedAt:   nowTime,
			Title:       feed.Channel.Item[i].Title,
			Url:         feed.Channel.Item[i].Link,
			Description: nullDesc,
			PublishedAt: parsedTime,
			FeedID:      nextFeed.ID,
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
}
