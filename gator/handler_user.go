package main

import (
	"context"
	"errors"
	"fmt"
	"github.com/belalelnady/gator/internal/database"
	"github.com/google/uuid"
	"time"
)

func handlerLogin(s *state, cmd command) error {

	if 1 != len(cmd.args) {
		return errors.New("username is required")
	}

	//check if the user already exits
	currentUser, err := s.db.GetUser(context.Background(), cmd.args[0])
	if err != nil {
		return err
	}

	err = s.cfg.SetUser(currentUser.Name)
	if err != nil {
		return err
	}
	fmt.Printf("user: %s has been set\n", cmd.args[0])
	return nil
}

func handlerRegister(s *state, cmd command) error {

	if 1 != len(cmd.args) {
		return errors.New("username is required")
	}
	userParam := database.CreateUserParams{ID: uuid.New(), Name: cmd.args[0], CreatedAt: time.Now(), UpdatedAt: time.Now()}

	dbUser, err := s.db.CreateUser(context.Background(), userParam)
	if err != nil {
		return err
	}
	err = s.cfg.SetUser(dbUser.Name)
	if err != nil {
		return err
	}
	fmt.Printf("user: %s has been Created and set to \n", cmd.args[0])
	return nil

}

func handlerReset(s *state, cmd command) error {

	err := s.db.DeleteUsers(context.Background())
	if err != nil {
		return fmt.Errorf("couldn't delete all users: %w", err)
	}

	fmt.Println("All USERS HAVE BEEN DELETED")
	return nil

}

func handlerUsers(s *state, cmd command) error {

	users, err := s.db.GetUsers(context.Background())
	if err != nil {
		return err
	}

	for _, user := range users {
		current := " (current)"

		if user.Name != s.cfg.CurrentUser {
			current = ""
		}

		fmt.Printf("* %s%s\n", user.Name, current)
	}

	return nil

}

func handlerAgg(s *state, cmd command) error {

	feed, err := fetchFeed(context.Background(), "https://www.wagslane.dev/index.xml")
	if err != nil {
		return fmt.Errorf("couldn't fetch feed: %w", err)
	}
	fmt.Printf("Feed: %+v\n", feed)

	return nil

}
