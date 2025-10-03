package command

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/duanechan/gator/internal/config"
)

func HandlerLogin(s *config.State, cmd Command) error {
	row, err := s.DB.GetUser(context.Background(), cmd.Args[0])
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return errors.New("user not found")
		}
		return err
	}

	username, id := row.Name, row.ID

	if err = s.Config.SetUser(username, id); err != nil {
		return err
	}

	fmt.Println("Logged in as", username)

	return nil
}
