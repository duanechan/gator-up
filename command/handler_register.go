package command

import (
	"context"
	"errors"
	"fmt"

	"github.com/duanechan/gator/internal/config"
	"github.com/lib/pq"
)

func HandlerRegister(s *config.State, cmd Command) error {
	username := cmd.Args[0]
	user, err := s.DB.CreateUser(context.Background(), username)
	if err != nil {
		if pqErr, ok := err.(*pq.Error); ok && pqErr.Code == "23505" {
			return errors.New("user already exists")
		}
		return err
	}

	s.Config.SetUser(user.Name, user.ID)
	fmt.Println("User", username, "created:\n", user)

	return nil
}
