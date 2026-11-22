package main

import (
	"context"
	"fmt"
	"time"
	"github.com/google/uuid"
	"github.com/belalelnady/gator/internal/database"
)



func handlerAddfeed(s *state, cmd command) error {

	if len(cmd.args) != 2{
		return  fmt.Errorf("error Must enter name and url of the feed ")
	}
	// get the current user fro mthe state
	currentStateUser := s.cfg.CurrentUser

	// fetch the user row from database
	currentUser, err := s.db.GetUser(context.Background(), currentStateUser)
	if err != nil {
		return  fmt.Errorf("error getting current user from database when adding a new feed : %w", err)
	}
	

	feedParam := database.CreateFeedParams{ID: uuid.New(), Name: cmd.args[0], CreatedAt: time.Now(), UpdatedAt: time.Now(), Url : cmd.args[1], UserID: currentUser.ID}

	feed, err := s.db.CreateFeed(context.Background(), feedParam)
	if err != nil {
		return  fmt.Errorf("error getting feed  from database: %w", err)
	}

	fmt.Printf("Created Feed Record : %+v\n", feed)
	return nil

}