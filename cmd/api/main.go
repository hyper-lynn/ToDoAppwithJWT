package main

import (
	"fmt"
	"log"
	"todo_api/internal/config"
	"todo_api/internal/database"
	"todo_api/internal/handlers"
	"todo_api/internal/middleware"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
)

//migrate create -ext sql -dir migrations -seq create_todos_table

func main() {

	var cfg *config.Config
	var err error

	cfg, err = config.Load()

	if err != nil {
		log.Printf("Failed to Load Configuration: %v ", err)
	}

	var pool *pgxpool.Pool
	pool, err = database.Connect(cfg.DatabaseURL)

	if err != nil {
		log.Printf("Failed to connect to database: %v", err)
	}

	defer pool.Close()

	fmt.Println("Todo API server")
	fmt.Println("Project setup complete!")
	fmt.Println("Folder sturcutre created")

	var router *gin.Engine = gin.Default()
	router.SetTrustedProxies(nil)
	router.GET("/", func(c *gin.Context) {
		//map[string]interface{}
		//map[string]any{}
		c.JSON(200, gin.H{
			"message":  "Todo API is running!",
			"status":   "success",
			"active":   1,
			"database": "connected",
			
		})
	})


	router.POST("/auth/register",handlers.CreateUserHandler(pool))
	router.POST("/auth/login",handlers.LoginHandler(pool,cfg))


	protected  := router.Group("/todos")
	protected.Use(middleware.AuthMiddleware(cfg))
	{
		protected.POST("", handlers.CreateToDoHandler(pool))
		protected.GET("",handlers.GetAllTodosHandler(pool))
		protected.GET("/:id",handlers.GetToDoByIDHandler(pool))
		protected.PUT("/:id",handlers.UpdateToDoHandler(pool))
		protected.DELETE("/:id",handlers.DeletedToDoHandler(pool))
	}


	// Middleware Test Route
	router.GET("/protected-test" , middleware.AuthMiddleware(cfg),handlers.TestProtectedHandler())

	router.Run(":"+cfg.Port)

}
