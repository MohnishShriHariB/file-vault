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

    "github.com/gin-gonic/gin"
    "github.com/99designs/gqlgen/graphql/handler"
    "github.com/99designs/gqlgen/graphql/playground"
    
    "github.com/mohnishShriHariB/file-vault/graph"
    "github.com/mohnishShriHariB/file-vault/graph/generated"
    "github.com/mohnishShriHariB/file-vault/pkg/config"
    "github.com/mohnishShriHariB/file-vault/pkg/database"
    "github.com/mohnishShriHariB/file-vault/internal/auth"
)

func main() {
    // Load configuration
    cfg, err := config.Load(".env.development")
    if err != nil {
        log.Fatal("Failed to load config:", err)
    }

    // Set Gin mode
    gin.SetMode(cfg.Server.GinMode)

    // Initialize database
    ctx := context.Background()
    dbConfig := &database.DBConfig{
        Host:     cfg.Database.Host,
        Port:     cfg.Database.Port,
        Username: cfg.Database.User,
        Password: cfg.Database.Password,
        DBName:   cfg.Database.DBName,
        SSLMode:  cfg.Database.SSLMode,
    }

    pool, err := database.NewPostgresPool(ctx, dbConfig)
    if err != nil {
        log.Fatal("Failed to initialize database:", err)
    }
    defer pool.Close()

    // Initialize JWT service
    jwtService, err := auth.NewJWTService(cfg.JWT.PrivateKeyPath, cfg.JWT.PublicKeyPath)
    if err != nil {
        log.Fatal("Failed to initialize JWT service:", err)
    }

    // Initialize GraphQL resolver
    resolver := &graph.Resolver{
        DB:         pool,
        JWTService: jwtService,
        Config:     cfg,
    }

    // Create GraphQL server
    srv := handler.NewDefaultServer(generated.NewExecutableSchema(generated.Config{
        Resolvers: resolver,
    }))

    // Create Gin router
    r := gin.Default()

    // CORS middleware
    r.Use(func(c *gin.Context) {
        c.Header("Access-Control-Allow-Origin", "*")
        c.Header("Access-Control-Allow-Credentials", "true")
        c.Header("Access-Control-Allow-Headers", "Content-Type, Content-Length, Accept-Encoding, X-CSRF-Token, Authorization, accept, origin, Cache-Control, X-Requested-With")
        c.Header("Access-Control-Allow-Methods", "POST, OPTIONS, GET, PUT, DELETE")

        if c.Request.Method == "OPTIONS" {
            c.AbortWithStatus(204)
            return
        }

        c.Next()
    })

    // Routes
    r.GET("/", gin.WrapH(playground.Handler("GraphQL playground", "/query")))
    r.POST("/query", gin.WrapH(srv))

    // Health check
    r.GET("/health", func(c *gin.Context) {
        c.JSON(200, gin.H{"status": "OK"})
    })

    // Create HTTP server
    server := &http.Server{
        Addr:    ":" + cfg.Server.Port,
        Handler: r,
    }

    // Start server in goroutine
    go func() {
        log.Printf("Server starting on http://localhost:%s", cfg.Server.Port)
        log.Printf("GraphQL playground: http://localhost:%s/", cfg.Server.Port)
        
        if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
            log.Fatal("Failed to start server:", err)
        }
    }()

    // Wait for interrupt signal to gracefully shutdown
    quit := make(chan os.Signal, 1)
    signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
    <-quit

    log.Println("Shutting down server...")

    // Give server 30 seconds to shutdown gracefully
    ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
    defer cancel()

    if err := server.Shutdown(ctx); err != nil {
        log.Fatal("Server forced to shutdown:", err)
    }

    log.Println("Server shutdown complete")
}