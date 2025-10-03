package command

import (
	"context"

	"github.com/duanechan/gator/internal/config"
)

func HandlerReset(s *config.State, cmd Command) error {
	if err := s.DB.DeleteAll(context.Background()); err != nil {
		return err
	}

	return nil
}
