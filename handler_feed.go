package main

import (
	"fmt"
	"time"
	"encoding/json"
	"net/http"

	"github.com/google/uuid"

	"github.com/shiazinho/go-rss-feed/internal/database"
)

func (apiCfg *apiConfig) handlerCreateFeed(w http.ResponseWriter, r *http.Request, id uuid.UUID) {
	type parameters struct {
		Name string `json:"name"`
		Url string `json:"url"`
	}	
	decoder := json.NewDecoder(r.Body)

	params := parameters{}
	decoder.Decode(&params)

	feed, err := apiCfg.DB.CreateFeed(r.Context(), database.CreateFeedParams{
		ID: uuid.New(),
		CreatedAt: time.Now().UTC(),
		UpdatedAt: time.Now().UTC(),
		Name: params.Name,
		Url: params.Url,
		UserID: id,
	})
	if err != nil { 
		respondWithError(w, 400, fmt.Sprintf("Couldn't create feed: %s", err)) 
		return
	}

	respondWithJSON(w, 201, databaseFeedToFeed(feed))
}

func (apiCfg *apiConfig) handlerGetFeeds(w http.ResponseWriter, r *http.Request) {
	feeds, err := apiCfg.DB.GetFeeds(r.Context())
	if err != nil { 
		respondWithError(w, 400, fmt.Sprintf("Couldn't get feeds: %s", err)) 
		return
	}
	respondWithJSON(w, 200, databaseListToList(feeds, databaseFeedToFeed))
}

func (apiCfg *apiConfig) handlerGetFeedByUserID(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("id")
	if id == "" {
		respondWithError(w, 400, fmt.Sprintf("Couldn't get the user_id. Pass id=user_id as query param.")) 
		return
	}

	user_id, err := uuid.Parse(id)
	if err != nil {
		respondWithError(w, 400, fmt.Sprintf("User_id is not a valid UUID")) 
		return
	}

	feeds, err := apiCfg.DB.GetFeedsByUserID(r.Context(), user_id)
	if err != nil { 
		respondWithError(w, 400, fmt.Sprintf("Couldn't get feeds: %s", err)) 
		return
	}
	respondWithJSON(w, 200, databaseListToList(feeds, databaseFeedToFeed))
}