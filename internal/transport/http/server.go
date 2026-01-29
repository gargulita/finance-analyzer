package httptransport

import (
	"context"
	"net/http"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
	"github.com/gargulitaaa/finance-analyzer/internal/repository"
	"github.com/gargulitaaa/finance-analyzer/internal/service"
	handlers "github.com/gargulitaaa/finance-analyzer/internal/transport/http/handlers"
	httpmw "github.com/gargulitaaa/finance-analyzer/internal/transport/http/middleware"
	"go.uber.org/zap"
)

type Server struct {
	httpServer *http.Server
}

func New(addr string, readTimeout, writeTimeout, idleTimeout time.Duration, corsOrigins string, logger *zap.Logger, auth *service.AuthService, users repository.UserRepository, userSvc *service.UserService, txSvc *service.TransactionService, budgetSvc *service.BudgetService, reportSvc *service.ReportService) *Server {
	r := chi.NewRouter()

	r.Use(middleware.Recoverer)
	r.Use(httpmw.Logging(logger))
	origins := []string{"*"}
	if strings.TrimSpace(corsOrigins) != "" {
		origins = strings.Split(corsOrigins, ",")
	}
	r.Use(cors.Handler(cors.Options{
		AllowedOrigins:   origins,
		AllowedMethods:   []string{"GET", "POST", "PATCH", "PUT", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Accept", "Authorization", "Content-Type"},
		AllowCredentials: true,
	}))

	r.Get("/health", handlers.Health)
	authH := &handlers.AuthHandler{Auth: auth}
	r.Post("/users", authH.Register)
	r.Post("/auth/login", authH.Login)

	r.Route("/", func(pr chi.Router) {
		pr.Use(httpmw.Auth(auth, users))

		userH := &handlers.UserHandler{Users: userSvc}
		pr.Get("/users", userH.List)
		pr.Get("/users/{id}", userH.GetByID)
		pr.Patch("/users/{id}/role", userH.UpdateRole)

		txH := &handlers.TransactionHandler{Svc: txSvc}
		pr.Post("/transactions", txH.Create)
		pr.Get("/transactions", txH.List)
		pr.Get("/transactions/{id}", txH.GetByID)

		bH := &handlers.BudgetHandler{Svc: budgetSvc}
		pr.Post("/budgets", bH.Upsert)
		pr.Get("/budgets", bH.List)
		pr.Get("/budgets/{id}", bH.GetByID)

		repH := &handlers.ReportHandler{Svc: reportSvc}
		pr.Get("/reports", repH.List)
		pr.Get("/reports/{id}", repH.GetByID)
	})

	srv := &http.Server{
		Addr:         addr,
		Handler:      r,
		ReadTimeout:  readTimeout,
		WriteTimeout: writeTimeout,
		IdleTimeout:  idleTimeout,
	}
	return &Server{httpServer: srv}
}

func (s *Server) Start() error { return s.httpServer.ListenAndServe() }

func (s *Server) Shutdown(ctx context.Context) error { return s.httpServer.Shutdown(ctx) }
