package main

import (
	"encoding/json"
	"log"
	"net/http"

)

func respondwithJson(w http.ResponseWriter,id, status int, payload interface{}) {
	data,err := json.Marshal(payload)
	

	if err!=nil {
		log.Printf("failed to marshal json response %v",payload)
	}

	w.Header().Add("Content-Type","application/json")
	w.WriteHeader(status)
	w.Write(data)
}