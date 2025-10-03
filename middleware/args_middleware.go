package middleware

import (
	"fmt"
	"strings"

	"github.com/duanechan/gator/command"
	"github.com/duanechan/gator/internal/config"
)

func MiddlewareValidArgs(handler func(*config.State, command.Command) error, minArgs int, maxArgs int) func(*config.State, command.Command) error {
	return func(s *config.State, c command.Command) error {
		_, exists := command.CommandList[c.Name]
		if !exists {
			return fmt.Errorf("unknown command '%s'", c.Name)
		}

		if len(c.Args) < minArgs {
			return fmt.Errorf("missing args: minimum of %d required for command '%s'", minArgs, c.Name)
		}

		if len(c.Args) > maxArgs {
			return fmt.Errorf("too many args: maximum of %d required for command '%s'", maxArgs, c.Name)
		}

		for _, arg := range c.Args {
			if strings.TrimSpace(arg) == "" {
				return fmt.Errorf("missing args: must not be empty or blank")
			}
		}

		if err := handler(s, c); err != nil {
			return err
		}

		return nil
	}
}
