package command

import (
	"context"
	"fmt"

	"github.com/duanechan/gator/internal/config"
	"github.com/duanechan/gator/internal/database"
)

func HandlerFollowing(s *config.State, cmd Command, user database.User) error {
	rows, err := s.DB.GetFeedFollowsForUser(context.Background(), user.ID)
	if err != nil {
		return err
	}

	for _, r := range rows {
		fmt.Println(r.FeedName)
	}

	return nil
}
