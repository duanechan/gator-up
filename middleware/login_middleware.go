package middleware

import (
	"context"
	"errors"

	"github.com/duanechan/gator/command"
	"github.com/duanechan/gator/internal/config"
	"github.com/duanechan/gator/internal/database"
	"github.com/google/uuid"
)

func MiddlewareLoggedIn(handler func(s *config.State, cmd command.Command, user database.User) error) func(*config.State, command.Command) error {
	return func(s *config.State, c command.Command) error {
		if s.Config.CurrentUsername == "" || s.Config.CurrentUserID == uuid.Nil {
			return errors.New("you must login first.")
		}

		u, err := s.DB.GetUser(context.Background(), s.Config.CurrentUsername)
		if err != nil {
			return err
		}

		err = handler(s, c, database.User{ID: u.ID, Name: u.Name})
		if err != nil {
			return err
		}

		return nil
	}
}
