package main

import (
	"context"
	"fmt"
	"github.com/belalelnady/gator/internal/database"
	"github.com/google/uuid"
	"time"
)

func handlerAddfeed(s *state, cmd command) error {

	if len(cmd.args) != 2 {
		return fmt.Errorf("error Must enter name and url of the feed ")
	}

	// get the current user fro mthe state
	currentStateUser := s.cfg.CurrentUser

	// fetch the user row from database
	currentUser, err := s.db.GetUser(context.Background(), currentStateUser)
	if err != nil {
		return fmt.Errorf("error getting current user from database when adding a new feed : %w", err)
	}

	// Create feed parameters
	feedParam := database.CreateFeedParams{ID: uuid.New(), Name: cmd.args[0], CreatedAt: time.Now(), UpdatedAt: time.Now(), Url: cmd.args[1], UserID: currentUser.ID}

	// Create new feed
	feed, err := s.db.CreateFeed(context.Background(), feedParam)
	if err != nil {
		return fmt.Errorf("error getting feed  from database: %w", err)
	}

	// Create a struct for the new follow of current suer and the feed
	followParam := database.CreateFeedFollowParams{ID: uuid.New(), CreatedAt: time.Now(), UpdatedAt: time.Now(), UserID: currentUser.ID, FeedID: feed.ID}

	//create new follow feed record
	_ , err = s.db.CreateFeedFollow(context.Background(), followParam)
	if err != nil {
		return fmt.Errorf("error Creating new follow: %w", err)
	}

	fmt.Printf("Created Feed Record : %+v\n", feed)
	return nil

}
