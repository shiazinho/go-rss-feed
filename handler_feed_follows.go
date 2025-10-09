package main

import (
	"fmt"
	"time"
	"encoding/json"
	"net/http"

	"github.com/google/uuid"

	"github.com/shiazinho/go-rss-feed/internal/database"
)

func (apiCfg *apiConfig) handlerCreateFeedFollow(w http.ResponseWriter, r *http.Request, id uuid.UUID) {
	type parameters struct {
		FeedID string `json:"feed_id"`
	}	
	decoder := json.NewDecoder(r.Body)

	params := parameters{}
	decoder.Decode(&params)

	feed_id, err := uuid.Parse(params.FeedID)
	if err != nil {
		respondWithError(w, 400, fmt.Sprintf("feed_id is not a valid UUID: %s", err)) 
		return
	}

	feed_follow, err := apiCfg.DB.CreateFeedFollow(r.Context(), database.CreateFeedFollowParams{
		ID: uuid.New(),
		CreatedAt: time.Now().UTC(),
		UpdatedAt: time.Now().UTC(),
		UserID: id,
		FeedID: feed_id,
	})
	if err != nil { 
		respondWithError(w, 400, fmt.Sprintf("Couldn't create feed follow: %s", err)) 
		return
	}

	respondWithJSON(w, 201, databaseFeedFollowToFeedFollow(feed_follow))
}

func (apiCfg *apiConfig) handlerGetFeedFollowsByUserID(w http.ResponseWriter, r *http.Request, id uuid.UUID) {
	feed_follows, err := apiCfg.DB.GetFeedFollowsByUserID(r.Context(), id)
	if err != nil { 
		respondWithError(w, 400, fmt.Sprintf("Couldn't get feed follows: %s", err)) 
		return
	}
	respondWithJSON(w, 200, databaseListToList(feed_follows, databaseFeedFollowToFeedFollow))
}

func (apiCfg *apiConfig) handlerDeleteFeedFollow(w http.ResponseWriter, r *http.Request, id uuid.UUID) {
	follow_id_str := r.URL.Query().Get("id")
	if follow_id_str == "" {
		respondWithError(w, 400, fmt.Sprintf("Couldn't get the feed_follow_id. Pass id=feed_follow_id as query param.")) 
		return
	}

	follow_id, err := uuid.Parse(follow_id_str)
	if err != nil {
		respondWithError(w, 400, fmt.Sprintf("feed_follow_id is not a valid UUID: %s", err)) 
		return
	}

	err = apiCfg.DB.DeleteFeedFollow(r.Context(), database.DeleteFeedFollowParams{
		ID: follow_id,
		UserID: id,
	})
	if err != nil { 
		respondWithError(w, 400, fmt.Sprintf("Couldn't delete feed follow: %s", err)) 
		return
	}

	respondWithJSON(w, 200, struct{}{})
}