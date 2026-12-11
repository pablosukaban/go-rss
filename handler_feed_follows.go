package main

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/pablosukaban/go-rss/internal/database"
)

func handlerFollow(s *state, cmd command, user database.User) error {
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
		UserID:    user.ID,
		FeedID:    feedToFollow.ID,
	})
	if err != nil {
		return fmt.Errorf("error while following: %w", err)
	}

	fmt.Println("Feed follow created:")
	printFeedFollow(feedFoolowItem.UserName, feedFoolowItem.FeedName)

	return nil
}

func handlerFollowing(s *state, cmd command, user database.User) error {
	feeds, err := s.db.GetFeedFollowsForUser(context.Background(), user.ID)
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

func handlerUnfollow(s *state, cmd command, user database.User) error {
	if len(cmd.Args) != 1 {
		return fmt.Errorf("usage: %s <feed_url>", cmd.Name)
	}
	URL := cmd.Args[0]

	feed, err := s.db.GetFeedByURL(context.Background(), URL)
	if err != nil {
		return nil
	}

	err = s.db.DeleteFeedFollow(context.Background(), database.DeleteFeedFollowParams{UserID: user.ID, FeedID: feed.ID})
	if err != nil {
		return fmt.Errorf("couldn't unfollow: %w", err)
	}

	fmt.Printf("%s unfollowed successfully!\n", feed.Name)

	return nil
}

func printFeedFollow(username, feedname string) {
	fmt.Printf("* User:          %s\n", username)
	fmt.Printf("* Feed:          %s\n", feedname)
}
