package main

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/pablosukaban/go-rss/internal/database"
)

func handlerFollow(s *state, cmd command) error {
	currentUser, err := s.db.GetUser(context.Background(), s.cfg.CurrentUserName)
	if err != nil {
		return err
	}

	if len(cmd.Args) != 1 {
		return fmt.Errorf("usage: %s <feed_url>", cmd.Name)
	}
	url := cmd.Args[0]

	feedToFollow, err := s.db.GetFeedByURL(context.Background(), url)
	if err != nil {
		return fmt.Errorf("couldn't find feed with url: %s, %w", url, err)
	}

	feedFoolowItem, err := s.db.CreateFeedFollow(context.Background(), database.CreateFeedFollowParams{
		ID:        uuid.New(),
		CreatedAt: time.Now().UTC(),
		UpdatedAt: time.Now().UTC(),
		UserID:    currentUser.ID,
		FeedID:    feedToFollow.ID,
	})
	if err != nil {
		return fmt.Errorf("error while following: %w", err)
	}

	fmt.Println("Feed follow created:")
	printFeedFollow(feedFoolowItem.UserName, feedFoolowItem.FeedName)

	return nil
}

func handlerFollowing(s *state, cmd command) error {
	currentUser, err := s.db.GetUser(context.Background(), s.cfg.CurrentUserName)
	if err != nil {
		return fmt.Errorf("couldn't get current user: %w", err)
	}

	feeds, err := s.db.GetFeedFollowsForUser(context.Background(), currentUser.ID)
	if err != nil {
		return fmt.Errorf("couldn't get feeds for user: %w", err)
	}

	if len(feeds) == 0 {
		fmt.Println("no feed follows found for this user.")
		return nil
	}

	for i, feed := range feeds {
		fmt.Printf("%d: %s\n", i+1, feed.FeedName)
	}

	return nil
}

func printFeedFollow(username, feedname string) {
	fmt.Printf("* User:          %s\n", username)
	fmt.Printf("* Feed:          %s\n", feedname)
}
