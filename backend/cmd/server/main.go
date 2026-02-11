package main

import (
	"log"
	"net/http"
	"os"

	"habittracker/backend/internal/auth"
	"habittracker/backend/internal/badge"
	"habittracker/backend/internal/notification"
	"habittracker/backend/internal/otp"
	"habittracker/backend/internal/repository"
	"habittracker/backend/internal/session"
	"habittracker/backend/internal/streak"
	"habittracker/backend/internal/user"
	"habittracker/backend/pkg/middleware"

	"github.com/go-chi/chi/v5"
	chimw "github.com/go-chi/chi/v5/middleware"
)

func main() {
	// JWT secret; in production use env var and strong secret
	jwtSecret := []byte(os.Getenv("JWT_SECRET"))
	if len(jwtSecret) == 0 {
		jwtSecret = []byte("dev-secret-change-in-production")
	}

	userRepo := repository.NewMemoryUserRepository()
	sessionRepo := repository.NewMemorySessionRepository()
	notificationRepo := repository.NewMemoryNotificationRepository()
	streakRepo := repository.NewMemoryStreakRepository()
	badgeRepo := repository.NewMemoryBadgeRepository()

	otpStore := otp.NewMemoryStore()
	otpSvc := otp.NewService(otpStore)
	authSvc := auth.NewService(userRepo, otpSvc, jwtSecret)
	authHandler := auth.NewHandler(authSvc)

	notificationSvc := notification.NewService(notificationRepo)
	streakSvc := streak.NewService(streakRepo)
	badgeSvc := badge.NewService(badgeRepo, nil) // nil = use default configurable rules
	sessionSvc := session.NewService(sessionRepo, userRepo, notificationSvc, streakSvc, badgeSvc)
	sessionHandler := session.NewHandler(sessionSvc)

	userSvc := user.NewService(userRepo)
	userHandler := user.NewHandler(userSvc)
	notificationHandler := notification.NewHandler(notificationSvc)
	streakHandler := streak.NewHandler(streakSvc)
	badgeHandler := badge.NewHandler(badgeSvc)

	r := chi.NewRouter()
	r.Use(chimw.Logger)
	r.Use(chimw.Recoverer)
	r.Use(chimw.RealIP)

	r.Route("/api/v1", func(r chi.Router) {
		r.Route("/auth", func(r chi.Router) {
			r.Post("/register", authHandler.Register)
			r.Post("/verify-otp", authHandler.VerifyOTP)
			r.Post("/login", authHandler.Login)
		})
		r.Route("/sessions", func(r chi.Router) {
			r.Use(middleware.JWT(jwtSecret))
			r.Post("/", sessionHandler.Start)
			r.Get("/active", sessionHandler.GetActive)
			r.Get("/", sessionHandler.ListHistory)
			r.Get("/{id}", sessionHandler.GetByID)
			r.Post("/{id}/complete", sessionHandler.Complete)
			r.Post("/{id}/fail", sessionHandler.Fail)
		})
		r.Route("/users", func(r chi.Router) {
			r.Use(middleware.JWT(jwtSecret))
			r.Get("/me", userHandler.GetMe)
			r.Patch("/me/nominee", userHandler.LinkNominee)
			r.Post("/mode", userHandler.UpdateMode)
			r.Post("/nominee", userHandler.UpdateNominee)
		})
		r.Route("/notifications", func(r chi.Router) {
			r.Use(middleware.JWT(jwtSecret))
			r.Get("/", notificationHandler.List)
			r.Patch("/{id}/read", notificationHandler.MarkRead)
		})
		r.Route("/streak", func(r chi.Router) {
			r.Use(middleware.JWT(jwtSecret))
			r.Get("/", streakHandler.Get)
		})
		r.Route("/badges", func(r chi.Router) {
			r.Use(middleware.JWT(jwtSecret))
			r.Get("/", badgeHandler.ListMine)
			r.Get("/rules", badgeHandler.ListRules)
		})
	})

	// Health check
	r.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"status":"ok"}`))
	})

	addr := ":8080"
	if p := os.Getenv("PORT"); p != "" {
		addr = ":" + p
	}
	log.Printf("server listening on %s", addr)
	if err := http.ListenAndServe(addr, r); err != nil {
		log.Fatal(err)
	}
}
