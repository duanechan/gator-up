package command

import (
	"context"
	"fmt"
	"time"

	"github.com/duanechan/gator/internal/config"
)

func HandlerFeeds(s *config.State, cmd Command) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	rows, err := s.DB.GetFeeds(ctx)
	if err != nil {
		return err
	}

	for _, r := range rows {
		fmt.Println(r.Name)
		fmt.Println(" by", r.Username)
		fmt.Println()
	}

	return nil
}
