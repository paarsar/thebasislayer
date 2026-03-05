package app

import (
	"basis-be/config"
	"basis-be/controllers"
	"basis-be/database"
	"basis-be/repository"
	"basis-be/services"
	"log"

	"github.com/gin-gonic/gin"
)

type App struct {
	Config      *config.Config
	Router      *gin.Engine
	Repos       *repository.Registry
	Services    *services.Registry
	Controllers *controllers.Registry
}

func NewApp() *App {
	// 1. Load Configuration
	config.LoadConfig()

	// 2. Initialize Database
	db := database.InitDB(config.AppConfig.DBPath)

	// 3. Initialize Repositories
	repos := repository.InitializeRepositories(db)

	// 4. Initialize Services
	svcs := services.InitializeServices(repos, config.AppConfig.JWTSecret)

	// 5. Initialize Controllers
	ctrls := controllers.InitializeControllers(svcs)

	// 6. Setup Gin Router
	r := gin.Default()

	// 7. Configure Middleware
	setupMiddleware(r)

	// 8. Register Routes
	controllers.RegisterRoutes(r, ctrls, config.AppConfig.JWTSecret)

	return &App{
		Config:      config.AppConfig,
		Router:      r,
		Repos:       repos,
		Services:    svcs,
		Controllers: ctrls,
	}
}

func setupMiddleware(r *gin.Engine) {
	r.Use(func(c *gin.Context) {
		c.Writer.Header().Set("Access-Control-Allow-Origin", "*")
		c.Writer.Header().Set("Access-Control-Allow-Methods", "POST, GET, OPTIONS, PUT, DELETE")
		c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type, Content-Length, Accept-Encoding, X-CSRF-Token, Authorization, x-auth-id")
		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}
		c.Next()
	})
}

func (a *App) Run() {
	log.Printf("Server starting on :%s...", a.Config.Port)
	if err := a.Router.Run(":" + a.Config.Port); err != nil {
		log.Fatalf("failed to run server: %v", err)
	}
}
