package main

import (
	"errors"
	"fmt"
)

func handlerLogin(s *state, cmd command) error {

	if 1 != len(cmd.args) {
		return errors.New("username is required")
	}

	err := s.cfg.SetUser(cmd.args[0])
	if err != nil {
		return err
	}
	fmt.Printf("user: %s has been set\n", cmd.args[0])
	return nil
}
