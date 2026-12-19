package gamehandler

import (
	"net/http"

	gameDTO "github.com/Mikhail-Tal63/Rooksy/internal/game/game_DTO"
	gameservice "github.com/Mikhail-Tal63/Rooksy/internal/game/game_service"
	"github.com/Mikhail-Tal63/Rooksy/internal/middleware"
	errorhandler "github.com/Mikhail-Tal63/Rooksy/util/errorHandler"
	"github.com/Mikhail-Tal63/Rooksy/util/jso"
	"github.com/gorilla/mux"
)

type GameHandler struct {
	service gameservice.GameService
}

func NewGameHandler(ser gameservice.GameService) *GameHandler {
	return &GameHandler{
		service: ser,
	}
}

func (h *GameHandler) GameRoute(mux *mux.Router, protected *mux.Router) {
	mux.HandleFunc("/create_link", h.StartGameWithLink).Methods("POST")
}

func (h *GameHandler) StartGameWithLink(w http.ResponseWriter, r *http.Request) {
	var payload gameDTO.CreateGameByLinkPayload
	if err := jso.ParseJSON(r, &payload); err != nil {
		errorhandler.Handle(w, err)
		return
	}
	userId, err := middleware.GetUserID(r.Context())
	if err != nil {
		errorhandler.Handle(w, err)
		return
	}
	game, err := h.service.CreateGameByLink(r.Context(), payload, userId)
	if err != nil {
		errorhandler.Handle(w, err)
		return
	}

	jso.WriteJSON(w, http.StatusCreated, map[string]any{
		"message": "game created seccessfully",
		"game_id": game,
	})

}
