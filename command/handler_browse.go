package command

import (
	"context"
	"fmt"
	"strconv"
	"time"

	"github.com/duanechan/gator/internal/config"
	"github.com/duanechan/gator/internal/database"
)

func HandlerBrowse(s *config.State, cmd Command, user database.User) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	var limit int
	if len(cmd.Args) == 0 {
		limit = 2
	} else {
		var err error
		limit, err = strconv.Atoi(cmd.Args[0])
		if err != nil {
			return err
		}
	}

	if limit < 0 {
		limit = 50
	}

	posts, err := s.DB.GetPostsForUser(ctx, database.GetPostsForUserParams{
		UserID: user.ID,
		Limit:  int32(limit),
	})
	if err != nil {
		return err
	}

	for _, post := range posts {
		fmt.Printf("ID: %d\nTitle: %s\nDescription: %s\nCreatedAt: %s\n\n", post.ID, post.Title, post.Description, post.CreatedAt)
	}

	return nil
}
