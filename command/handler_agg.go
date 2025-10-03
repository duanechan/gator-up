package command

import (
	"context"
	"fmt"
	"html"
	"time"

	"github.com/duanechan/gator/internal/config"
	"github.com/duanechan/gator/internal/database"
	"github.com/duanechan/gator/internal/rss"
)

var (
	feedUrl = "https://techcrunch.com/feed/"
)

func HandlerAggregate(s *config.State, cmd Command) error {
	interval, err := time.ParseDuration(cmd.Args[0])
	if err != nil {
		return err
	}

	ticker := time.NewTicker(interval)
	for ; ; <-ticker.C {
		if err := scrapeFeeds(s); err != nil {
			return err
		}
	}
}

func scrapeFeeds(s *config.State) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	next, err := s.DB.GetNextFeedToFetch(ctx)
	if err != nil {
		return err
	}

	if err = s.DB.MarkFeedFetched(ctx, next.ID); err != nil {
		return err
	}

	feed, err := rss.FetchFeed(ctx, next.Url)
	if err != nil {
		return err
	}

	feed.Channel.Title = html.UnescapeString(feed.Channel.Title)
	feed.Channel.Description = html.UnescapeString(feed.Channel.Description)

	fmt.Println("\nFrom", next.Url)
	for _, item := range feed.Channel.Item {
		if item.Title == "" {
			continue
		}

		title := html.UnescapeString(item.Title)
		description := html.UnescapeString(item.Description)
		var publishedAt time.Time
		var perr error
		for _, layout := range []string{
			time.RFC1123Z, time.RFC1123, time.RFC822Z, time.RFC822,
			time.RFC3339, time.RFC3339Nano, time.ANSIC,
		} {
			if t, e := time.Parse(layout, item.PubDate); e == nil {
				publishedAt = t
				perr = nil
				break
			} else {
				perr = e
			}
		}
		if perr != nil {
			return perr
		}

		_, err = s.DB.CreatePost(ctx, database.CreatePostParams{
			Title:       title,
			Url:         item.Link,
			Description: description,
			PublishedAt: publishedAt,
			FeedID:      next.ID,
		})
		if err != nil {
			continue
		}

		fmt.Println(" - saved:", item.Title)
	}
	fmt.Println()

	return nil
}
