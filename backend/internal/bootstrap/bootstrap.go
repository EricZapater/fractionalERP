package bootstrap

import (
	"fmt"
	"log"
	"time"

	"fractionalERP/backend/internal/auth"
	"fractionalERP/backend/internal/config"
	"fractionalERP/backend/internal/database"
	"fractionalERP/backend/internal/server"
	"fractionalERP/backend/internal/user"

	"github.com/gin-gonic/gin"
)

type repositories struct {
	User user.IRepository
}

type services struct {
	User user.IService
	Auth auth.IService
}

type handlers struct {
	Server *server.Handler
	Auth   *auth.Handler
}

type application struct {
	config       *config.Config
	db           *database.DB
	jwtManager   auth.Manager
	repositories repositories
	services     services
	handlers     handlers
}

func Init() {
	cfg := config.NewConfig()

	fmt.Println("🚀 Iniciant l'aplicació...")

	db, err := database.NewDB(cfg)
	if err != nil {
		log.Fatal("Error al connectar a la base de dades:", err)
	}
	defer db.Close()

	fmt.Println("✅ Connexió a la base de dades exitosa")

	jwtManager := auth.NewManager(cfg.JWTSecret, 24*time.Hour)

	repositories := repositories{
		User: user.NewRepository(db),
	}
	services := services{
		User: user.NewService(repositories.User),
		Auth: auth.NewService(user.NewService(repositories.User), jwtManager),
	}
	handlers := handlers{
		Server: server.NewHandler(),
		Auth:   auth.NewHandler(services.Auth),
	}

	app := application{
		config:       cfg,
		db:           db,
		jwtManager:   jwtManager,
		repositories: repositories,
		services:     services,
		handlers:     handlers,
	}
	srv, err := server.Config()
	if err != nil {
		log.Fatal("Error al configurar el servidor:", err)
	}
	app.setupRoutes(srv)
	app.runServer(srv)
}

func (a *application) runServer(server *gin.Engine) {
	if err := server.Run(fmt.Sprintf(":%s", a.config.ApiPort)); err != nil {
		log.Fatalf("Error starting server: %v", err)
	}
}

func (a *application) setupRoutes(server *gin.Engine) {
	// --- Public routes (no auth required) ---
	public := server.Group("/api/v1")
	public.GET("/health", a.handlers.Server.HealthCheck)
	public.POST("/login", a.handlers.Auth.Login)

	// --- Protected routes (JWT required) ---
	protected := server.Group("/api/v1")
	protected.Use(auth.Middleware(a.jwtManager))
	// Register authenticated module routes here, e.g.:
	// protected.GET("/users", a.handlers.User.GetAll)
}
