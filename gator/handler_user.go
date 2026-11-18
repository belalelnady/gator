package main

import (
	"errors"
	"fmt"
)

func handlerLogin(s *state, cmd command) error{
	
	if 0 == len(cmd.args)  {
		return  errors.New("input a username")
	}

	err := s.cfg.SetUser(cmd.args[0])
	if err != nil {
		return err
	}
	fmt.Printf("user: %s has been set",cmd.args[0])
	return nil
}