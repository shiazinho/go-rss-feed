package main

import (
	"time"

	"github.com/google/uuid"

	"github.com/shiazinho/go-rss-feed/internal/database"
)

type User struct {
	ID        uuid.UUID	`json:"id"`
	CreatedAt time.Time	`json:"created_at"`
	UpdatedAt time.Time	`json:"updated_at"`
	Name      string	`json:"name"`
	ApiKey    string	`json:"api_key"`
}

func databaseUserToUser(item database.User) User {
	return User{
		ID: item.ID,
		CreatedAt: item.CreatedAt,
		UpdatedAt: item.UpdatedAt,
		Name: item.Name,
		ApiKey: item.ApiKey,
	}
}

type Feed struct {
	ID        uuid.UUID	`json:"id"`
	CreatedAt time.Time	`json:"created_at"`
	UpdatedAt time.Time	`json:"updated_at"`
	Name      string	`json:"name"`
	Url       string	`json:"url"`
	UserID    uuid.UUID `json:"user_id"`
}

func databaseFeedToFeed(item database.Feed) Feed {
	return Feed{
		ID: item.ID,
		CreatedAt: item.CreatedAt,
		UpdatedAt: item.UpdatedAt,
		Name: item.Name,
		Url: item.Url,
		UserID: item.UserID,
	}
}

type FeedFollow struct {
	ID        uuid.UUID	`json:"id"`
	CreatedAt time.Time	`json:"created_at"`
	UpdatedAt time.Time	`json:"updated_at"`
	UserID    uuid.UUID `json:"user_id"`
	FeedID    uuid.UUID `json:"feed_id"`
}

func databaseFeedFollowToFeedFollow(item database.FeedFollow) FeedFollow {
	return FeedFollow{
		ID: item.ID,
		CreatedAt: item.CreatedAt,
		UpdatedAt: item.UpdatedAt,
		UserID: item.UserID,
		FeedID: item.FeedID,
	}
}

func databaseListToList[T any, V any](dbList []T, convert func(T) V) []V {
	list := []V{}
	for _, item := range dbList {
		list = append(list, convert(item))
	}

	return list
}