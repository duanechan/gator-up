package command

import (
	"context"
	"fmt"
	"time"

	"github.com/duanechan/gator/internal/config"
	"github.com/duanechan/gator/internal/database"
	"github.com/google/uuid"
)

func HandlerFollow(s *config.State, cmd Command, user database.User) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	url := cmd.Args[0]

	var feedId uuid.UUID
	feeds, err := s.DB.GetFeeds(context.Background())
	for _, f := range feeds {
		if f.Url == url {
			feedId = f.ID
		}
	}

	row, err := s.DB.CreateFeedFollow(ctx, database.CreateFeedFollowParams{
		UserID: user.ID,
		FeedID: feedId,
	})
	if err != nil {
		return err
	}

	fmt.Println(row)

	return nil
}
