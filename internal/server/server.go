package server

import (
    "fmt"
    "net/http"

    "github.com/go-chi/chi/v5"
    "github.com/go-chi/chi/v5/middleware"
    "github.com/ekonurarifin/myapp/internal/config"
    "github.com/ekonurarifin/myapp/internal/handler"
    "github.com/ekonurarifin/myapp/internal/repository/postgres"
    "github.com/ekonurarifin/myapp/internal/service"
    "github.com/ekonurarifin/myapp/pkg/validator"
)

type Server struct {
    cfg *config.Config
}

func New(cfg *config.Config) *Server {
    return &Server{cfg: cfg}
}

func (s *Server) Start() error {
    // 1. Database Connection
    db, err := NewPostgresDB(s.cfg.Database)
    if err != nil {
        return err
    }
    defer db.Close()

    // 2. Initialize Layers
    // Users
    userRepo := postgres.NewUserRepository(db)
    userService := service.NewUserService(userRepo)
    userHandler := handler.NewUserHandler(userService, validator.New())

    // Customers
    customerRepo := postgres.NewCustomerRepository(db)
    customerService := service.NewCustomerService(customerRepo)
    customerHandler := handler.NewCustomerHandler(customerService, validator.New())

    // 3. Router Setup
    r := chi.NewRouter()

    // Middlewares
    r.Use(middleware.Logger)
    r.Use(middleware.Recoverer)
    r.Use(middleware.RealIP)

    // Health check
    r.Get("/health", func(w http.ResponseWriter, r *http.Request) {
        w.WriteHeader(http.StatusOK)
        w.Write([]byte("OK"))
    })

    // Register Routes
    userHandler.RegisterRoutes(r)
    customerHandler.RegisterRoutes(r)

    // 4. Start Server
    addr := fmt.Sprintf(":%d", s.cfg.App.Port)
    fmt.Printf("Server starting on %s (%s)\n", addr, s.cfg.App.Env)
    
    return http.ListenAndServe(addr, r)
}
