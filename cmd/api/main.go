package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"strconv"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/joho/godotenv"
	"github.com/nukkua/checkco/internal/auth"
	"github.com/nukkua/checkco/internal/couples"
	"github.com/nukkua/checkco/internal/db"
	"github.com/nukkua/checkco/internal/email"
	"github.com/nukkua/checkco/internal/httpx"
	"github.com/nukkua/checkco/internal/realtime"
	"github.com/nukkua/checkco/internal/tasks"
)

func main() {
	_ = godotenv.Load()

	addr := os.Getenv("HTTP_ADDR")
	if addr == "" {
		addr = ":8080"
	}

	databaseURL := os.Getenv("DATABASE_URL")
	if databaseURL == "" {
		databaseURL = "./data/app.db"
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	database, err := db.Open(ctx, databaseURL)
	if err != nil {
		log.Fatal(err)
	}
	defer database.Close()

	cookieName := os.Getenv("SESSION_COOKIE_NAME")
	if cookieName == "" {
		cookieName = "session_id"
	}

	sessionTTLHours := 720
	if raw := os.Getenv("SESSION_TTL_HOURS"); raw != "" {
		if parsed, err := strconv.Atoi(raw); err == nil && parsed > 0 {
			sessionTTLHours = parsed
		}
	}

	authRepo := auth.NewRepository(database)
	authService := auth.NewService(authRepo, time.Duration(sessionTTLHours)*time.Hour)
	authHandler := auth.NewHandler(authService, cookieName)

	coupleRepo := couples.NewRepository(database)
	coupleService := couples.NewService(coupleRepo)
	if resendKey := os.Getenv("RESEND_API_KEY"); resendKey != "" {
		coupleService.WithInviteEmail(email.NewResendMailer(resendKey, os.Getenv("MAIL_FROM")), os.Getenv("APP_PUBLIC_URL"))
	}
	coupleHandler := couples.NewHandler(coupleService)

	broker := realtime.NewBroker()
	taskRepo := tasks.NewRepository(database)
	taskService := tasks.NewService(taskRepo)
	taskHandler := tasks.NewHandler(taskService, broker, "./uploads/tasks")

	requireAuth := auth.Middleware(authService, cookieName)

	allowedOrigins := httpx.SplitOrigins(os.Getenv("CORS_ALLOWED_ORIGINS"))
	if len(allowedOrigins) == 0 {
		allowedOrigins = []string{"https://checklo-prod.onrender.com"}
	}

	r := chi.NewRouter()
	r.Use(httpx.CORS(httpx.CORSConfig{AllowedOrigins: allowedOrigins}))

	r.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	})

	r.Post("/auth/signup", authHandler.Signup)
	r.Post("/auth/login", authHandler.Login)
	r.Post("/auth/logout", authHandler.Logout)
	r.Group(func(r chi.Router) {
		r.Use(requireAuth)
		r.Get("/auth/me", authHandler.Me)
		r.Post("/couples", coupleHandler.Create)
		r.Delete("/couples", coupleHandler.Delete)
		r.Get("/couples/me", coupleHandler.Me)
		r.Get("/couples/invite", coupleHandler.ActiveInvite)
		r.Post("/couples/invite", coupleHandler.Invite)
		r.Post("/couples/join", coupleHandler.Join)
		r.Post("/tasks", taskHandler.Create)
		r.Get("/tasks", taskHandler.List)
		r.Patch("/tasks/{taskID}/instances/{instanceID}/done", taskHandler.Done)
		r.Patch("/tasks/{taskID}/instances/{instanceID}/paid", taskHandler.Paid)
		r.Post("/tasks/{taskID}/attachments", taskHandler.Upload)
		r.Get("/debts/couple", taskHandler.Debts)
		r.Get("/events", taskHandler.Events)
	})

	log.Printf("server listening on %s", addr)

	if err := http.ListenAndServe(addr, r); err != nil {
		log.Fatal(err)
	}
}
