package main

import (
	"database/sql"
	"fmt"
	"os"

	"github.com/duanechan/gator/command"
	"github.com/duanechan/gator/internal/config"
	"github.com/duanechan/gator/internal/database"
	"github.com/duanechan/gator/middleware"
	_ "github.com/lib/pq"
)

var commands []struct {
	name     string
	callback func(*config.State, command.Command) error
}

func main() {
	cfg, err := config.Read()
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}

	db, err := sql.Open("postgres", cfg.DBUrl)
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}

	s := config.State{
		DB:     database.New(db),
		Config: cfg,
	}

	commands := command.Commands{
		CommandMap: make(map[string]func(*config.State, command.Command) error),
	}

	for _, c := range command.CommandList {
		if c.AuthCallback != nil {
			commands.Register(c.Name, middleware.MiddlewareValidArgs(middleware.MiddlewareLoggedIn(c.AuthCallback), c.MinArgs, c.MaxArgs))
		} else {
			commands.Register(c.Name, middleware.MiddlewareValidArgs(c.Callback, c.MinArgs, c.MaxArgs))
		}
	}

	if len(os.Args) < 2 {
		fmt.Println("not enough arguments")
		os.Exit(1)
	}
	cmd := command.Command{
		Name: os.Args[1],
		Args: os.Args[2:],
	}

	if err = commands.Run(&s, cmd); err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
}
