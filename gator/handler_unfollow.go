package main

import (
	"context"
	"fmt"
	"github.com/belalelnady/gator/internal/database"

)

func handlerUnfollow(s *state, cmd command, user database.User) error {

	if 1 != len(cmd.args) {
		return fmt.Errorf("Missing Feed URl \n")
	}

	// Get feed by URl from the terminal
	feed, err := s.db.GetFeedByURL(context.Background(), cmd.args[0])
	if err != nil {
		return err
	}

	//create new record
	err = s.db.DeleteFeedFollow(context.Background(), database.DeleteFeedFollowParams{UserID: user.ID, FeedID: feed.ID})
	if err != nil {
		return fmt.Errorf("error deleting a feed follow: %w", err)
	}

	fmt.Printf("user %s is has unflollowed feed :%s \n", user.Name, feed.Name)

	return nil
}

