package main

import (
	nethttp "net/http"

	"insider-one-champions-league/internal/http"
	"insider-one-champions-league/internal/service"
)

func main() {
	svc := service.NewLeagueService()
	r := http.NewRouter(svc)
	panic(nethttp.ListenAndServe(":8080", r))
}
