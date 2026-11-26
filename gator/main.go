package main

import (
	"fmt"

	"database/sql"
	"log"
	"os"

	"github.com/belalelnady/gator/internal/config"
	"github.com/belalelnady/gator/internal/database"
	_ "github.com/lib/pq"
)

type state struct {
	cfg *config.Config
	db  *database.Queries
}

func main() {

	var st state
	cfg, err := config.Read()
	if err != nil {
		log.Fatal(err)
	}
	st.cfg = &cfg

	//open sql
	db, err := sql.Open("postgres", cfg.DbURL)
	if err != nil {
		log.Fatal(err)
	}
	st.db = database.New(db)

	//new instance of the commands struct with an initialized map
	cmds := commands{
		cmds: make(map[string]func(*state, command) error),
	}

	//Register a handler function for the login command.
	cmds.register("login", handlerLogin)
	cmds.register("register", handlerRegister)
	cmds.register("reset", handlerReset)
	cmds.register("users", handlerUsers)
	cmds.register("agg", handlerAgg)
	cmds.register("addfeed", middlewareLoggedIn(handlerAddfeed))
	cmds.register("feeds", handlerFeeds)
	cmds.register("follow", middlewareLoggedIn(handlerFollow))
	cmds.register("following", middlewareLoggedIn(handlerFollowing))
	cmds.register("unfollow", middlewareLoggedIn(handlerUnfollow))
	cmds.register("browse", middlewareLoggedIn(handlerBrowse))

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
