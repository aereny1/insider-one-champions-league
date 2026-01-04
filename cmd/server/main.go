package main

import (
	nethttp "net/http"

	"insider-one-champions-league/internal/repository"

	"insider-one-champions-league/internal/http"
	"insider-one-champions-league/internal/service"
)

func main() {
	repo := repository.NewInMemoryLeagueRepository()

	svc := service.NewLeagueService(repo)

	r := http.NewRouter(svc)
	panic(nethttp.ListenAndServe(":8080", r))
}
