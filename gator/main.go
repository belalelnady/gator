package main

import (
	"fmt"
	"github.com/belalelnady/gator/internal/config"
	"log"
	"os"
)

type state struct {
	cfg *config.Config
}

func main() {
	var st state
	cfg, err := config.Read()
	if err != nil {
		log.Fatal(err)
	}
	st.cfg = &cfg

	//new instance of the commands struct with an initialized map
	cmds := commands{
		cmds: make(map[string]func(*state, command) error),
	}

	//Register a handler function for the login command.
	cmds.register("login", handlerLogin)

	if len(os.Args) < 2 {
		fmt.Println("require a command name")
		os.Exit(1)
	}
	cliCmd := command{
		name: os.Args[1],
		args: os.Args[2:],
	}

	err = cmds.run(&st, cliCmd)
	if err != nil {
		log.Fatal(err)
	}
}
