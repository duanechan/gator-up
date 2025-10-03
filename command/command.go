package command

import (
	"errors"

	"github.com/duanechan/gator/internal/config"
	"github.com/duanechan/gator/internal/database"
)

type Command struct {
	Name string
	Args []string
}

type Commands struct {
	CommandMap map[string]func(*config.State, Command) error
}

type CmdDef struct {
	MinArgs      int
	MaxArgs      int
	Name         string
	Description  string
	Usage        string
	Callback     func(*config.State, Command) error
	AuthCallback func(*config.State, Command, database.User) error
}

func (c CmdDef) GetUsage() string {
	return c.Usage
}

var CommandList = map[string]CmdDef{
	"login": {
		MinArgs:     1,
		MaxArgs:     1,
		Name:        "login",
		Description: "Login to Gator",
		Usage:       "login <username>",
		Callback:    HandlerLogin,
	},
	"register": {
		MinArgs:     1,
		MaxArgs:     1,
		Name:        "register",
		Description: "Register to Gator",
		Usage:       "register <username>",
		Callback:    HandlerRegister,
	},
	"reset": {
		Name:        "reset",
		Description: "Reset the database",
		Usage:       "reset",
		Callback:    HandlerReset,
	},
	"users": {
		Name:        "users",
		Description: "List all users",
		Usage:       "users",
		Callback:    HandlerUsers,
	},
	"agg": {
		MinArgs:     1,
		MaxArgs:     1,
		Name:        "agg",
		Description: "Aggregate feeds",
		Usage:       "agg",
		Callback:    HandlerAggregate,
	},
	"addfeed": {
		MinArgs:      2,
		MaxArgs:      2,
		Name:         "addfeed",
		Description:  "Add a feed",
		Usage:        "addfeed <name> <url>",
		AuthCallback: HandlerAddFeed,
	},
	"feeds": {
		Name:        "feeds",
		Description: "List all feeds",
		Usage:       "feeds",
		Callback:    HandlerFeeds,
	},
	"follow": {
		MinArgs:      1,
		MaxArgs:      1,
		Name:         "follow",
		Description:  "Follow a feed",
		Usage:        "follow <feed_id>",
		AuthCallback: HandlerFollow,
	},
	"following": {
		Name:         "following",
		Description:  "List all followed feeds",
		Usage:        "following",
		AuthCallback: HandlerFollowing,
	},
	"unfollow": {
		MinArgs:      1,
		MaxArgs:      1,
		Name:         "unfollow",
		AuthCallback: HandlerUnfollow,
	},
	"browse": {
		MinArgs:      0,
		MaxArgs:      1,
		Name:         "browse",
		Description:  "Browse posts",
		Usage:        "browse <limit>",
		AuthCallback: HandlerBrowse,
	},
}

func (c *Commands) Run(s *config.State, cmd Command) error {
	command, ok := c.CommandMap[cmd.Name]
	if !ok {
		return errors.New("command not found.")
	}

	if err := command(s, cmd); err != nil {
		return err
	}
	return nil
}

func (c *Commands) Register(name string, f func(*config.State, Command) error) {
	c.CommandMap[name] = f
}
