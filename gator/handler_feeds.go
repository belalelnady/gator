package main

import (
	"context"
	"fmt"
)

func handlerFeeds(s *state, cmd command) error {

	if len(cmd.args) != 0 {
		return fmt.Errorf("No argumetns allowed")
	}
	
	// fetch Feeds row from database
	feeds, err := s.db.GetFeeds(context.Background())
	if err != nil {
		return  fmt.Errorf("error getting the feeds: %w", err)
	}
	
	if len(feeds) == 0 {
		fmt.Println("No feeds found.")
		return nil
	}


	for _, feed := range feeds {
		fmt.Printf("* ID:            %s\n", feed.ID)
		fmt.Printf("* Name:          %s\n", feed.FeedName)
		fmt.Printf("* URL:           %s\n", feed.Url)
		fmt.Printf("* UserName:      %s\n", feed.UserName)
		fmt.Printf("* UserID:        %s\n", feed.UserID)
		fmt.Println("=====================================")
	}

	return nil


}