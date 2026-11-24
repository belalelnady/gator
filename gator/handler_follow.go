package main

import (
	"context"
	"fmt"
	"github.com/belalelnady/gator/internal/database"
	"github.com/google/uuid"
	"time"
)

func handlerFollow(s *state, cmd command) error {

	if 1 != len(cmd.args) {
		return fmt.Errorf("Missing Deed URl \n")
	}

	// Get feed by URl from the terminal
	feed, err := s.db.GetFeedByURL(context.Background(), cmd.args[0])
	if err != nil {
		return err
	}

	//current user
	currentUser, err := s.db.GetUser(context.Background(), s.cfg.CurrentUser)
	if err != nil {
		return err
	}

	//create new record
	follow, err := createFeedFollow(s , currentUser.ID, feed.ID)
	if err != nil {
		return fmt.Errorf("error Creating new follow: %w", err)
	}

	fmt.Printf("user %s is now following %s \n", follow.UserName, follow.FeedName)

	return nil
}

func createFeedFollow(s *state, userID uuid.UUID, feedID uuid.UUID) (database.CreateFeedFollowRow, error) {

	timeNow := time.Now()
	//create new record
	params := database.CreateFeedFollowParams{  
		ID: uuid.New(), 
		CreatedAt: timeNow, 
		UpdatedAt: timeNow, 
		UserID: userID, 
		FeedID: feedID}


	return s.db.CreateFeedFollow(context.Background(), params)
}
