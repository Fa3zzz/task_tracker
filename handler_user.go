package main

import (
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/Fa3zzz/task_tracker/internal/database"
)

func (apiCfg apiConfig) handlerCreateUser(w http.ResponseWriter, r *http.Request) {
	type Parameters struct {
		Username string `json:"username"`
		Email    string `json:"email"`
	}
	decoder := json.NewDecoder(r.Body)

	params := Parameters{}
	err := decoder.Decode(&params)
	if err != nil {
		respondWithError(w, 400, fmt.Sprintf("couldn't parse json:%v", err))
		return
	}

	user, err := apiCfg.DB.CreateUser(r.Context(), database.CreateUserParams{
		Username: params.Username,
		Email:    params.Email,
	})

	respondWithJson(w, 201, user)

}
