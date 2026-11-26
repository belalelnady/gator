package main

import (
	"context"
	"fmt"
	"github.com/belalelnady/gator/internal/database"
	"strconv"
)

func handlerBrowse(s *state, cmd command, user database.User) error {

	limit := 2

	if len(cmd.args) > 1 {
		return fmt.Errorf("browse accepts ONLY one argument")
	}

	if len(cmd.args) == 1 {
		parsedLimit, err := strconv.Atoi(cmd.args[0])

		//Todo : handle validation for parsedLimit

		if err != nil {
			return fmt.Errorf("invalid limit: %w", err)
		}

		limit = parsedLimit
	}

	// Select POSTS FOR the CURRENT USER
	posts, err := s.db.GetPostsForUser(context.Background(),
		database.GetPostsForUserParams{
			UserID: user.ID,
			Limit:  int32(limit),
		})

	if err != nil {
		return fmt.Errorf("error getting the posts: %w", err)
	}

	if len(posts) == 0 {
		fmt.Println("No posts found.")
		return nil
	}

	for _, post := range posts {

		fmt.Printf("* ID:            %s\n", post.ID)
		fmt.Printf("* Feed:          %s\n", post.FeedName)

		if post.Title.Valid {
			fmt.Printf("* Title:          %s\n", post.Title.String)
		}

		if post.Description.Valid {
			fmt.Printf("* Description:          %v\n", post.Description.String)
		}

		fmt.Printf("* CreatedAt:          %s\n", post.CreatedAt)

		if post.PublishedAt.Valid {
			fmt.Printf("* Published At:          %v\n", post.PublishedAt.Time)
		}

		fmt.Println("=====================================")
	}

	return nil

}
