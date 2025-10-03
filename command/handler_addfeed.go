package command

import (
	"context"
	"fmt"
	"time"

	"github.com/duanechan/gator/internal/config"
	"github.com/duanechan/gator/internal/database"
)

func HandlerAddFeed(s *config.State, cmd Command, user database.User) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	feed, err := s.DB.CreateFeed(ctx, database.CreateFeedParams{
		Name:   cmd.Args[0],
		Url:    cmd.Args[1],
		UserID: user.ID,
	})
	if err != nil {
		return err
	}

	s.DB.CreateFeedFollow(context.Background(), database.CreateFeedFollowParams{
		UserID: user.ID,
		FeedID: feed.ID,
	})

	fmt.Println(feed)

	return nil
}
