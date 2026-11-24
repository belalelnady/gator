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

	// Get URl from the terminal
	feed, err := s.db.GetFeedByURL(context.Background(), cmd.args[0])
	if err != nil {
		return err
	}

	//current user
	currentUser, err := s.db.GetUser(context.Background(), s.cfg.CurrentUser)
	if err != nil {
		return err
	}

	//Create a struct for the follow
	followParam := database.CreateFeedFollowParams{ID: uuid.New(), CreatedAt: time.Now(), UpdatedAt: time.Now(), UserID: currentUser.ID, FeedID: feed.ID}

	//create new record
	follow, err := s.db.CreateFeedFollow(context.Background(), followParam)
	if err != nil {
		return fmt.Errorf("error Creating new follow: %w", err)
	}

	fmt.Printf("user %s is now following %s \n", follow.UserName, follow.FeedName)

	return nil
}
