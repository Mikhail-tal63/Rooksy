package api

import (
	"log"
	"net/http"

	database "github.com/Mikhail-Tal63/Rooksy/database/db"
	"github.com/Mikhail-Tal63/Rooksy/internal/auth"
	"github.com/Mikhail-Tal63/Rooksy/internal/config"
	gamehandler "github.com/Mikhail-Tal63/Rooksy/internal/game/game_handler"
	gamerepository "github.com/Mikhail-Tal63/Rooksy/internal/game/game_repository"
	gameservice "github.com/Mikhail-Tal63/Rooksy/internal/game/game_service"
	"github.com/Mikhail-Tal63/Rooksy/internal/middleware"
	"github.com/gorilla/mux"
	"github.com/jackc/pgx/v5/pgxpool"
)

type API struct {
	DB   *pgxpool.Pool
	Port string
}

func NewAPIServer(DB *pgxpool.Pool, Port string) *API {
	return &API{
		DB:   DB,
		Port: Port,
	}
}

func (s *API) Run(cfg *config.Config) error {

	router := mux.NewRouter()
	apiRouter := router.PathPrefix("/api/v1").Subrouter()

	/*protected router*/
	protacted := apiRouter.PathPrefix("").Subrouter()
	protacted.Use(middleware.AuthMiddleware(cfg.JwtSecret))

	query := database.New(s.DB)

	authRepository := auth.NewAuthRepository(query)
	authService := auth.NewAuthService(authRepository, []byte(cfg.JwtSecret))
	authHandler := auth.NewAuthHandler(authService)

	gameRepository := gamerepository.NewGameRepository(query)
	gameService := gameservice.NewGameService(*gameRepository, s.DB)
	gameHandler := gamehandler.NewGameHandler(*gameService)

	// ── Router ──────────────────────────────────────────────
	gameHandler.GameRoute(apiRouter, protacted)
	authHandler.Router(apiRouter, protacted)

	log.Printf("App is listening on %s", s.Port)
	addr := ":" + s.Port
	return http.ListenAndServe(addr, router)
}
