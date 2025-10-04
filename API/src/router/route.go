package router

import (
	"api/src/router/routers"

	"github.com/gorilla/mux"
)

func Generates() *mux.Router {
	r := mux.NewRouter()
	return routers.Confinguration(r)
}
