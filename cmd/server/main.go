package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/go-chi/chi/v5"
	chimw "github.com/go-chi/chi/v5/middleware"

	"github.com/the-nexus-ai-lab/citizen-portal-go/internal/config"
	"github.com/the-nexus-ai-lab/citizen-portal-go/internal/database"
	"github.com/the-nexus-ai-lab/citizen-portal-go/internal/handler"
	"github.com/the-nexus-ai-lab/citizen-portal-go/internal/middleware"
	"github.com/the-nexus-ai-lab/citizen-portal-go/internal/repository"
	"github.com/the-nexus-ai-lab/citizen-portal-go/internal/service"
)

func main() {
	cfg := config.Load()

	// ─── Database ───
	ctx := context.Background()
	pool, err := database.Connect(ctx, cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("Database connection failed: %v", err)
	}
	defer pool.Close()
	log.Println("✅ Connected to PostgreSQL")

	// ─── Migrations ───
	if err := database.RunMigrations(pool, "internal/database/migrations"); err != nil {
		log.Printf("⚠️ Migration warning: %v", err)
	}
	log.Println("✅ Migrations applied")

	// ─── Dependencies ───
	repo := repository.New(pool)
	authSvc := service.NewAuthService(repo, cfg.JWTSecret, cfg.JWTExpiry)
	petitionSvc := service.NewPetitionService(repo)
	aiSvc := service.NewAiService(10)
	h := handler.New(authSvc, petitionSvc, aiSvc)

	// ─── Router ───
	r := chi.NewRouter()

	// Global middleware
	r.Use(chimw.RequestID)
	r.Use(chimw.RealIP)
	r.Use(chimw.Logger)
	r.Use(chimw.Recoverer)
	r.Use(chimw.Timeout(30 * time.Second))
	r.Use(middleware.CORS(cfg.CorsOrigins))
	r.Use(middleware.JSON)
	r.Use(middleware.JWTAuth(cfg.JWTSecret))

	// Inject timestamp
	r.Use(func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			ctx := context.WithValue(r.Context(), "ts", time.Now().Format(time.RFC3339))
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	})

	// ─── Routes ───

	// Health
	r.Get("/api/health", h.Health)

	// Auth (public)
	r.Post("/api/auth/register", h.Register)
	r.Post("/api/auth/login", h.Login)

	// Municipios y Provincias (public)
	r.Get("/api/municipios/provincias", h.ListProvincias)
	r.Get("/api/municipios", h.SearchMunicipios)
	r.Get("/api/municipios/provincia/{provinciaId}", h.GetProvinciaConMunicipios)

	// Ayuntamientos (public)
	r.Get("/api/ayuntamientos", h.ListAyuntamientos)

	// Peticiones (public GET, auth required for POST/vote)
	r.Get("/api/peticiones", h.ListPeticiones)
	r.Get("/api/peticiones/estadisticas", h.StatsPeticiones)
	r.Get("/api/peticiones/{id}", h.GetPeticion)
	r.Post("/api/peticiones", h.CreatePeticion)
	r.Post("/api/peticiones/preview", h.PreviewPeticion)
	r.Post("/api/peticiones/{id}/votar", h.VotePeticion)

	// Comments (public GET)
	r.Get("/api/peticiones/{id}/comentarios", h.ListComments)
	r.Post("/api/peticiones/{id}/comentarios", h.CreateComment)

	// Improve
	r.Post("/api/improve", h.Improve)
	r.Get("/api/improve/remaining", h.ImproveRemaining)

	// Profile (authenticated)
	r.Group(func(r chi.Router) {
		r.Use(middleware.RequireAuth)
		r.Get("/api/auth/profile", h.Profile)
	})

	// Admin
	r.Group(func(r chi.Router) {
		r.Use(middleware.RequireAuth)
		r.Get("/api/admin/dashboard", h.AdminDashboard)
		r.Get("/api/admin/peticiones", h.AdminPetitions)
		r.Get("/api/admin/ciudadanos", h.AdminCitizens)
		r.Patch("/api/admin/peticiones/{id}/estado", h.UpdateStatus)
	})

	// Super Admin
	r.Group(func(r chi.Router) {
		r.Use(middleware.RequireAuth)
		r.Get("/api/superadmin/dashboard", h.SuperAdminDashboard)
		r.Get("/api/superadmin/ayuntamientos", h.SuperAdminListAyuntamientos)
		r.Post("/api/superadmin/ayuntamientos", h.SuperAdminCreateAyuntamiento)
		r.Patch("/api/superadmin/ayuntamientos/{id}", h.SuperAdminUpdateAyuntamiento)
		r.Get("/api/superadmin/usuarios", h.SuperAdminListAllUsers)
		r.Get("/api/superadmin/ayuntamientos/{id}/usuarios", h.SuperAdminListUsersByAyto)
		r.Patch("/api/superadmin/usuarios/{id}/rol", h.SuperAdminAssignRole)
		r.Delete("/api/superadmin/usuarios/{id}", h.SuperAdminDeleteUser)
	})

	// Budget (public, unauthed)
	r.Get("/api/budget", h.GetBudget)

	// Chat
	r.Post("/api/chat", h.Chat)

	// ─── Server ───
	srv := &http.Server{
		Addr:         ":" + cfg.Port,
		Handler:      r,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 60 * time.Second,
		IdleTimeout:  120 * time.Second,
	}

	// Graceful shutdown
	go func() {
		sig := make(chan os.Signal, 1)
		signal.Notify(sig, syscall.SIGINT, syscall.SIGTERM)
		<-sig
		log.Println("🛑 Shutting down...")
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		srv.Shutdown(shutdownCtx)
	}()

	log.Printf("🚀 Server starting on :%s", cfg.Port)
	log.Printf("   Environment: %s", cfg.Environment)
	log.Printf("   CORS: %s", cfg.CorsOrigins)

	if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatalf("Server error: %v", err)
	}

	log.Println("✅ Server stopped")
	fmt.Println()
}
