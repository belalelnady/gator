package main

import (
	"context"
	"fmt"
	"time"
)

func handlerAgg(s *state, cmd command) error {
	// argument validation
	if len(cmd.args) != 1 {
		return fmt.Errorf("agg requires one duration argument")
	}

	timeBetweenRequests, err := time.ParseDuration(cmd.args[0])
	if err != nil {
		return fmt.Errorf("error missing or couldn't Parse the duration: %w", err)
	}
	// argument validation
	if timeBetweenRequests <= 0 {
		return fmt.Errorf("duration must be greater than zero")
	}

	ticker := time.NewTicker(timeBetweenRequests)
	defer ticker.Stop()

	fmt.Printf("Collecting feeds every %s\n", timeBetweenRequests)
	for ; ; <-ticker.C {
		err := scrapeFeeds(s)
		if err != nil {
			fmt.Printf("Error aggregating feeds: %v", err)
		}
	}

}

func scrapeFeeds(s *state) error {
	nextFeed, err := s.db.GetNextFeedToFetch(context.Background())
	if err != nil {
		return fmt.Errorf("couldn't get feed %s: %w", nextFeed.Url, err)
	}

	err = s.db.MarkFeedFetched(context.Background(), nextFeed.ID)
	if err != nil {
		return fmt.Errorf("error couldn't  Mark feed as fetched: %w", err)
	}
	fmt.Printf("Fetching feed %s\n", nextFeed.Url)

	feed, err := fetchFeed(context.Background(), nextFeed.Url)
	
	if err != nil {
    return fmt.Errorf("couldn't fetch feed %s: %w", nextFeed.Url, err)
	}

	for _, data := range feed.Channel.Item {
		fmt.Printf("* Title:     %s\n", data.Title)
	}
	return nil
}