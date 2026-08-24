package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/google/uuid"

	"github.com/harshdotgit/rssagg/internal/database"
)

func (apiCfg *apiConfig) handlerCreateUser(w http.ResponseWriter, r *http.Request) {
	type parameters struct {
		Name string `json: "name"`
	}
	decoder := json.NewDecoder(r.Body)

	params := parameters{}
	err := decoder.Decode(&params)
	if err != nil {
		respondError(w, 400, fmt.Sprintln("Error parsing JSON : ", err))
		return
	}

	user, err := apiCfg.DB.CreateUser(r.Context(), database.CreateUserParams{
		uuid.New(),
		time.Now().UTC(),
		time.Now().UTC(),
		params.Name,
	})
	if err != nil {
		respondError(w, 400, fmt.Sprintln("Couldnt create user: ", err))
		return
	}

	respondJSON(w, 200, user)
}
