package main

import (
	"api-go/config"
	"api-go/database"
	"api-go/handlers"
	"api-go/middleware"
	"log"
	"os"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

// Origines autorisées à appeler goapi depuis un navigateur
var originesAutorisees = map[string]bool{
	"https://my.edisac.com":  true,
	"http://localhost:5173":  true,
	"http://127.0.0.1:5173": true,
}

func main() {
	// Charger les variables d'environnement : .env, sinon le fichier « env » historique du projet
	if err := godotenv.Load(".env"); err != nil {
		if err := godotenv.Load("env"); err != nil {
			log.Println("Warning: ni .env ni env trouvé, variables système uniquement")
		}
	}

	// Initialiser la configuration (s'arrête si un secret obligatoire manque)
	config.Init()

	// Initialiser la base de données
	if err := database.InitDB(); err != nil {
		log.Printf("Warning: Database connection failed: %v", err)
	}
	defer database.CloseDB()

	// Configurer Gin
	router := gin.Default()

	// Middleware CORS : uniquement l'application MyEdisac (et Vite en développement)
	router.Use(func(c *gin.Context) {
		if origine := c.GetHeader("Origin"); originesAutorisees[origine] {
			c.Header("Access-Control-Allow-Origin", origine)
			c.Header("Vary", "Origin")
			c.Header("Access-Control-Allow-Methods", "GET, OPTIONS")
			c.Header("Access-Control-Allow-Headers", "Content-Type, Accept, Origin, Authorization")
		}

		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}
		c.Next()
	})

	// Créer une instance du handler
	articlesHandler := handlers.NewArticlesHandler()

	// Route protégée : JWT de l'application MyEdisac obligatoire (prix d'achat dans la réponse)
	router.GET("/goapi/articlesdeep", middleware.ExigerJWT(config.AppConfig.JWTSecret), articlesHandler.GetArticlesDeep)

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
