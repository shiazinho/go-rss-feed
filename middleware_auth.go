package main 

import (
	"fmt"
	"net/http"

	"github.com/google/uuid"

	"github.com/shiazinho/go-rss-feed/internal/auth"
)

type authedHandler func(http.ResponseWriter, *http.Request, uuid.UUID)

func (apiCfg *apiConfig) middlewareAuth(handler authedHandler) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		apiKey, err := auth.GetAPIKey(r.Header)
		if err != nil {
			respondWithError(w, 403, fmt.Sprintf("Auth error: %v", err)) 
			return
		}

		id, err := apiCfg.DB.GetUserIDByAPIKey(r.Context(), apiKey)
		if err != nil { 
			respondWithError(w, 400, fmt.Sprintf("Couldn't get user id: %s", err)) 
			return
		}

		handler(w, r, id)
	}
}