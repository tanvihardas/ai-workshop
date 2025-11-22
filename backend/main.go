package main

import (
	"context"
	"log"
	"os"

	"ai-workshop-backend/handlers"
	"ai-workshop-backend/middleware"
	"ai-workshop-backend/services"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"google.golang.org/api/option"
)

func main() {
	// Load environment variables
	serviceAccountPath := os.Getenv("FIREBASE_SERVICE_ACCOUNT")
	if serviceAccountPath == "" {
		log.Fatal("FIREBASE_SERVICE_ACCOUNT environment variable is required")
	}

	subcollectionID := os.Getenv("FIRESTORE_SUBCOLLECTION_ID")
	if subcollectionID == "" {
		log.Fatal("FIRESTORE_SUBCOLLECTION_ID environment variable is required")
	}

	adminPassword := os.Getenv("ADMIN_PASSWORD")
	if adminPassword == "" {
		log.Fatal("ADMIN_PASSWORD environment variable is required")
	}
	log.Printf("Admin password loaded (length: %d)", len(adminPassword))

	jwtSecret := os.Getenv("JWT_SECRET")
	if jwtSecret == "" {
		jwtSecret = "default-secret-change-in-production"
		log.Println("Warning: Using default JWT_SECRET. Set JWT_SECRET environment variable in production.")
	}

	// Initialize Firestore
	ctx := context.Background()
	opt := option.WithCredentialsFile(serviceAccountPath)

	firestoreService, err := services.NewFirestoreService(ctx, opt, subcollectionID)
	if err != nil {
		log.Fatalf("Failed to initialize Firestore: %v", err)
	}

	// Initialize services
	attendeeService := services.NewAttendeeService(firestoreService)
	speakerService := services.NewSpeakerService(firestoreService)
	sessionService := services.NewSessionService(firestoreService)
	adminService := services.NewAdminService(adminPassword, jwtSecret)

	// Initialize handlers
	attendeeHandler := handlers.NewAttendeeHandler(attendeeService)
	speakerHandler := handlers.NewSpeakerHandler(speakerService)
	sessionHandler := handlers.NewSessionHandler(sessionService)
	adminHandler := handlers.NewAdminHandler(adminService, attendeeService, speakerService, sessionService)

	// Setup router
	r := gin.Default()

	// CORS configuration
	config := cors.DefaultConfig()
	config.AllowOrigins = []string{"http://localhost:3000"}
	config.AllowMethods = []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"}
	config.AllowHeaders = []string{"Origin", "Content-Type", "Authorization"}
	config.AllowCredentials = true
	r.Use(cors.New(config))

	// Serve static files in production
	if os.Getenv("ENV") == "production" {
		r.Static("/static", "../frontend/dist/assets")
		r.StaticFile("/", "../frontend/dist/index.html")
		r.StaticFile("/favicon.ico", "../frontend/dist/favicon.ico")
		r.NoRoute(func(c *gin.Context) {
			c.File("../frontend/dist/index.html")
		})
	}

	// Public routes
	api := r.Group("/api")
	{
		api.GET("/sessions", sessionHandler.GetSessions)
		api.GET("/attendees/count", attendeeHandler.GetCount)
		api.POST("/attendees", attendeeHandler.CreateAttendee)
		api.POST("/admin/login", adminHandler.Login)
	}

	// Protected admin routes
	admin := api.Group("/admin")
	admin.Use(middleware.AuthMiddleware(jwtSecret))
	{
		admin.GET("/verify", adminHandler.Verify)
		admin.GET("/stats", adminHandler.GetStats)
		admin.GET("/attendees", attendeeHandler.GetAll)
		admin.DELETE("/attendees/:id", attendeeHandler.Delete)
		admin.GET("/speakers", speakerHandler.GetAll)
		admin.POST("/speakers", speakerHandler.Create)
		admin.PUT("/speakers/:id", speakerHandler.Update)
		admin.DELETE("/speakers/:id", speakerHandler.Delete)
		admin.GET("/sessions", sessionHandler.GetAll)
		admin.POST("/sessions", sessionHandler.Create)
		admin.PUT("/sessions/:id", sessionHandler.Update)
		admin.DELETE("/sessions/:id", sessionHandler.Delete)
	}

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("Server starting on port %s", port)
	if err := r.Run(":" + port); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
