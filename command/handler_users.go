package command

import (
	"context"
	"fmt"

	"github.com/duanechan/gator/internal/config"
)

func HandlerUsers(s *config.State, cmd Command) error {
	rows, err := s.DB.GetUsers(context.Background())
	if err != nil {
		return err
	}

	current := s.Config.CurrentUsername

	for _, r := range rows {
		fmt.Print("* ", r)
		if r.Name == current {
			fmt.Print(" (current)")
		}
		fmt.Println()
	}

	return nil
}
