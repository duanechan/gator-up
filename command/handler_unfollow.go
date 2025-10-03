package command

import (
	"context"
	"time"

	"github.com/duanechan/gator/internal/config"
	"github.com/duanechan/gator/internal/database"
	"github.com/google/uuid"
)

func HandlerUnfollow(s *config.State, cmd Command, user database.User) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	rows, err := s.DB.GetFeeds(ctx)
	if err != nil {

	}

	url := cmd.Args[0]
	var feedId uuid.UUID
	for _, r := range rows {
		if r.Url == url {
			feedId = r.ID
		}
	}

	err = s.DB.DeleteFeedFollow(context.Background(), database.DeleteFeedFollowParams{
		UserID: user.ID,
		FeedID: feedId,
	})
	if err != nil {
		return err
	}

	return nil
}
