package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"

	"github.com/Fa3zzz/task_tracker/internal/database"
	"github.com/go-chi/chi/v5"
)

func (apiCfg apiConfig) handlerAddBook(w http.ResponseWriter, r *http.Request, user database.User) {
	type Parameters struct {
		Title     string `json:"title"`
		Author    string `json:"author"`
		Pages     int    `json:"pages"`
		Completed int    `json:"completed"`
	}
	decoder := json.NewDecoder(r.Body)

	params := Parameters{}
	err := decoder.Decode(&params)
	if err != nil {
		respondWithError(w, 400, fmt.Sprintf("Couldn't parse json:%v", err))
		return
	}
	completedPercent := (float64(params.Completed) / float64(params.Pages) * 100)

	book, err := apiCfg.DB.InsertBook(r.Context(), database.InsertBookParams{
		Title:               params.Title,
		Author:              params.Author,
		Pages:               int32(params.Pages),
		Completed:           int32(params.Completed),
		PercentageCompleted: float64(completedPercent),
		UserID:              user.ID,
	})
	if err != nil {
		respondWithError(w, 400, fmt.Sprintf("error adding book:%v", err))
		return
	}

	respondWithJson(w, 201, book)

}

func (apiCfg apiConfig) handlerGetBooksOfUser(w http.ResponseWriter, r *http.Request, user database.User) {
	books, err := apiCfg.DB.GetBooksByUserID(r.Context(), user.ID)
	if err != nil {
		respondWithError(w, 400, fmt.Sprintf("Couldn't get books:%v", err))
		return
	}

	respondWithJson(w, 200, books)

}

func (apiCfg apiConfig) handlerUpdateCompletion(w http.ResponseWriter, r *http.Request, user database.User) {
	bookID, err := strconv.Atoi(chi.URLParam(r, "bookID"))
	if err != nil {
		respondWithError(w, 400, fmt.Sprintf("book id invalid:", err))
		return
	}
	type Parameters struct {
		Completed int `json:"completed"`
	}
	decoder := json.NewDecoder(r.Body)

	params := Parameters{}
	err = decoder.Decode(&params)
	if err != nil {
		respondWithError(w, 400, fmt.Sprintf("couldn't decode json: %v", err))
		return
	}
	dbBook, err := apiCfg.DB.GetBookByID(r.Context(), database.GetBookByIDParams{
		ID:     int32(bookID),
		UserID: user.ID,
	})
	if err != nil {
		respondWithError(w, 400, fmt.Sprintf("couldn't find book:%v", err))
		return
	}

	completedPercent := (float64(params.Completed) / float64(dbBook.Pages)) * 100

	book, err := apiCfg.DB.UpdateBookCompletion(r.Context(), database.UpdateBookCompletionParams{
		UserID:              user.ID,
		Completed:           int32(params.Completed),
		PercentageCompleted: completedPercent,
		ID:                  int32(bookID),
	})
	if err != nil {
		respondWithError(w, 400, fmt.Sprintf("error updating completed pages:%v", err))
	}

	respondWithJson(w, 200, book)

}
