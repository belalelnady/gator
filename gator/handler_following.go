package main

import (
	"context"
	"fmt"
)

func handlerFollowing(s *state, cmd command) error {

	if 0 != len(cmd.args) {
		return fmt.Errorf("no argument required \n")
	}

	//current user
	currentUser, err := s.db.GetUser(context.Background(), s.cfg.CurrentUser)
	if err != nil {
		return err
	}

	// get current feeds for the user
	feedsFollowForUser, err := s.db.GetFeedFollowsForUser(context.Background(), currentUser.ID)
	if err != nil {
		return fmt.Errorf("error getting user feeds: %w", err)
	}

	for _, feedFollow := range feedsFollowForUser {
		fmt.Printf("* Feed:        %s\n", feedFollow.FeedName)
	}
	return nil
}
