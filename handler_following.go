package main

import (
	"context"
	"fmt"
	"github.com/belalelnady/gator/internal/database"
)

func handlerFollowing(s *state, cmd command, user database.User) error {

	if 0 != len(cmd.args) {
		return fmt.Errorf("no argument required \n")
	}

	// get current feeds for the user
	feedsFollowForUser, err := s.db.GetFeedFollowsForUser(context.Background(), user.ID)
	if err != nil {
		return fmt.Errorf("error getting user feeds: %w", err)
	}

	for _, feedFollow := range feedsFollowForUser {
		fmt.Printf("* Feed:        %s\n", feedFollow.FeedName)
	}
	return nil
}
