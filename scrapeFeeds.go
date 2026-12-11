package main

import (
	"context"
	"fmt"
	"log"
)

func scrapeFeeds(s *state) {
	feed, err := s.db.GetNextFeedToFetch(context.Background())
	if err != nil {
		log.Println("Couldn't get next feeds to fetch", err)
		return
	}

	_, err = s.db.MarkFeedFetched(context.Background(),
		feed.ID,
	)
	if err != nil {
		log.Printf("Couldn't mark feed %s fetched: %v", feed.Name, err)
		return
	}

	feedResponse, err := fetchFeed(context.Background(), feed.Url)
	if err != nil {
		log.Printf("Couldn't collect feed %s: %v", feed.Name, err)
		return
	}

	for i, f := range feedResponse.Channel.Item {
		fmt.Printf("%d - %s\n", i+1, f.Title)
	}
	log.Printf("Feed %s collected, %v posts found", feed.Name, len(feedResponse.Channel.Item))
}
