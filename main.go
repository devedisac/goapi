package main

import (
	"api-go/config"
	"api-go/database"
	"api-go/handlers"
	"log"
	"os"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	// Charger les variables d'environnement
	if err := godotenv.Load(); err != nil {
		log.Println("Warning: .env file not found")
	}

	// Initialiser la configuration
	config.Init()

	// Initialiser la base de données
	if err := database.InitDB(); err != nil {
		log.Printf("Warning: Database connection failed: %v", err)
	}
	defer database.CloseDB()

	// Configurer Gin
	router := gin.Default()

	// Middleware CORS
	router.Use(func(c *gin.Context) {
		c.Header("Access-Control-Allow-Origin", "*")
		c.Header("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, PATCH, OPTIONS")
		c.Header("Access-Control-Allow-Headers", "Content-Type, Accept, Origin, Authorization")

		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}
		c.Next()
	})

	// Créer une instance du handler
	articlesHandler := handlers.NewArticlesHandler()

	// Route - Utiliser l'instance du handler
	router.GET("/goapi/articlesdeep", articlesHandler.GetArticlesDeep)
	// Ou sans /api
	// router.GET("/articlesdeep", articlesHandler.GetArticlesDeep)

	// Démarrer le serveur
	port := os.Getenv("PORT")
	if port == "" {
		port = "8283"
	}

	log.Printf("Server starting on port %s", port)
	if err := router.Run(":" + port); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
