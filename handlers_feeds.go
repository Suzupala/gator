package main

/*
contents:
handlerAddFeed
handlerFeeds
*/

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/suzupala/gator/internal/database"
)

func handlerAddFeed(s *state, cmd command, user database.User) error {
	if len(cmd.args) != 2 {
		return fmt.Errorf("need two arguments, 'name' and 'url'\n")
	}

	currentTime := time.Now()

	feedParams := database.CreateFeedParams{
		ID:        uuid.New(),
		CreatedAt: currentTime,
		UpdatedAt: currentTime,
		Name:      cmd.args[0],
		Url:       cmd.args[1],
		UserID:    user.ID,
	}

	feed, err := s.db.CreateFeed(context.Background(), feedParams)
	if err != nil {
		fmt.Printf("error creating or returning feed\n")
		return err
	}
	followParams := database.CreateFeedFollowParams{
		ID:        uuid.New(),
		CreatedAt: currentTime,
		UpdatedAt: currentTime,
		UserID:    feedParams.UserID,
		FeedID:    feedParams.ID,
	}
	_, err = s.db.CreateFeedFollow(context.Background(), followParams)
	if err != nil {
		fmt.Printf("couldn't follow created feed\n")
	}
	fmt.Printf("\n%+v\n", feed)
	fmt.Printf("successfully added feed to database\n")
	return nil
}

func handlerFeeds(s *state, cmd command) error {
	if len(cmd.args) != 0 {
		return fmt.Errorf("no arguments neede for 'feeds' command")
	}
	fds, err := s.db.GetFeeds(context.Background())
	if err != nil {
		return err
	}

	for i := 0; i < len(fds); i++ {
		fmt.Printf("\nFeed # %v:\n", i+1)
		fmt.Printf("Feed Name: %s\n", fds[i].Name)
		fmt.Printf("URL: %s\n", fds[i].Url)
		fmt.Printf("User Name: %s\n", fds[i].UserName)
		fmt.Printf("Created At: %s\n", fds[i].CreatedAt.Format("Jan 2, 2006 3:04 PM"))
		fmt.Printf("Last Fetched At: %s\n", fds[i].LastFetchedAt.Time.Format("Jan 2, 2006 3:04 PM"))
	}
	return nil
}
