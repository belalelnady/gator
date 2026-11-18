package main

import (
	"errors"
	"fmt"
)
type command struct {
	name      string
	args []string
}

type commands struct {
	cmds map[string]func(*state, command) error
}

func (c *commands) run(s *state, cmd command) error{
	cmdHandler , ok := c.cmds[cmd.name]
	if !ok {
		return errors.New("command not found, user register to add a command")
	}
	
	return  cmdHandler(s, cmd)
		
}

func (c *commands) register(name string, f func(*state, command) error){
	if _ , ok := c.cmds[name]; !ok {
		c.cmds[name] = f
		fmt.Printf("\nCommand %s has been added", name)
		return
	}
	fmt.Printf("\nCommand %s already exist",name)
	
}