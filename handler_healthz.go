package main

import (
	"fmt"
	"net/http"
)

func handlerHealthz(w http.ResponseWriter, r *http.Request) {
	respondWithJson(w, 200, fmt.Sprintf("Health: Green"))
}
