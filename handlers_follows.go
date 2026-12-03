package main

/*
contents:
handlerFollow
handlerUnfollow
handlerFollowing
*/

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
	followParams := database.CreateFeedFollowParams{
		ID:        uuid.New(),
		CreatedAt: currentTime,
		UpdatedAt: currentTime,
		UserID:    user.ID,
		FeedID:    feedID,
	}
	newFollow, err := s.db.CreateFeedFollow(context.Background(), followParams)
	if err != nil {
		return err
	}
	fmt.Printf("user %s now follows feed %s\n", newFollow.UserName, newFollow.FeedName)
	return nil
}

func handlerUnfollow(s *state, cmd command, user database.User) error {
	if len(cmd.args) != 1 {
		fmt.Printf("too few or too many arguments, need exactly one url\n")
	}
	feedID, err := s.db.GetFeedIdByURL(context.Background(), cmd.args[0])
	if err != nil {
		fmt.Printf("invalid feed url\n")
		return err
	}
	unfollowParams := database.UnfollowParams{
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

func handlerFollowing(s *state, cmd command, user database.User) error {
	if len(cmd.args) != 0 {
		return fmt.Errorf("no arguments neede for 'following' command")
	}
	follows, err := s.db.GetFeedFollowsForUser(context.Background(), user.Name)
	if err != nil {
		return err
	}
	fmt.Printf("User %s is following the feeds listed below:\n", user.Name)
	for i := 0; i < len(follows); i++ {
		fmt.Printf("%s\n", follows[i].FeedName)
	}
	return nil
}
