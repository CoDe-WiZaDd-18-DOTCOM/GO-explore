package main

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/go-chi/chi"
)

type Users struct{
	Id int `json:"id"`
	Name string `json:"name"`
	Email string `json:"email"`
}

func returnResponse(w http.ResponseWriter,r *http.Request){
	id,_:=strconv.Atoi(chi.URLParam(r,"id"))

	respondwithJson(w,id,200,struct{
		Name string
		Id int
	}{
		Name:"working fine",
		Id:id,
	})
}

func postResponse(w http.ResponseWriter,r *http.Request){
	var req Users

	err:=json.NewDecoder(r.Body).Decode(&req)
	if err!=nil {
		respondwithJson(w,0,http.StatusBadRequest,struct{
			Message string `json:"message"`
		}{
			Message:"invalid request body",
		})
		return
	}

	respondwithJson(w,0,201,req)
}