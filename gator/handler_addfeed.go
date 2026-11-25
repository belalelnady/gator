package main

import (
	"context"
	"fmt"
	"github.com/belalelnady/gator/internal/database"
	"github.com/google/uuid"
	"time"
)

func handlerAddfeed(s *state, cmd command, user database.User) error {

	if len(cmd.args) != 2 {
		return fmt.Errorf("error Must enter name and url of the feed ")
	}

	// Create feed parameters
	feedParam := database.CreateFeedParams{ID: uuid.New(), Name: cmd.args[0], CreatedAt: time.Now(), UpdatedAt: time.Now(), Url: cmd.args[1], UserID: user.ID}

	// Create new feed
	feed, err := s.db.CreateFeed(context.Background(), feedParam)
	if err != nil {
		return fmt.Errorf("error getting feed  from database: %w", err)
	}

	//create new follow feed record
	_, err = createFeedFollow(s , user.ID, feed.ID)

	fmt.Printf("Created Feed Record : %+v\n", feed)
	return nil

}
