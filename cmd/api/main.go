package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/muhammedfazall/GoTaskQ/internal/api"
	"github.com/muhammedfazall/GoTaskQ/internal/broker"
	"github.com/muhammedfazall/GoTaskQ/internal/db"
	"github.com/muhammedfazall/GoTaskQ/internal/job"
	"github.com/muhammedfazall/GoTaskQ/internal/worker"
)

func main() {
	cfg := db.Config{
		Host:     "127.0.0.1",
		Port:     "5433",
		User:     "gotaskq",
		Password: "gotaskq",
		DBName:   "gotaskq",
	}
	database, err := db.Connect(cfg)
	if err != nil {
		log.Fatal("failed to connect to database:", err)
	}
	defer database.Close()
	log.Println("connected to database")

	b := broker.New("localhost:6379")
	if err := b.Ping(context.Background()); err != nil {
		log.Fatal("failed to connect to redis:", err)
	}
	log.Println("connected to redis")

	repo := job.NewRepository(database)
	//set up workerpool
	pool := worker.NewPool(b, repo, 3)

	pool.Register("send_email", func(ctx context.Context, j *job.Job) error {
		log.Printf("sending email with payload: %s\n", j.Payload)
		time.Sleep(500 * time.Millisecond) // simulate work
		return nil
	})

	//graceful shutdown
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt, syscall.SIGTERM)

	// Start workers
	pool.Start(ctx)

	// Start HTTP server
	handler := api.NewHandler(repo, b)
	app := fiber.New(fiber.Config{
		DisableStartupMessage: false,
	})

	app.Get("/health", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{"status": "ok", "time": time.Now()})
	})

	api.RegisterRoutes(app, handler)

	go func() {
		if err := app.Listen(":8080"); err != nil {
			log.Printf("server error: %v\n", err)
		}
	}()

	// Wait for shutdown signal
	<-quit
	log.Println("shutting down...")
	cancel()
	pool.Wait()
	app.Shutdown()
	log.Println("shutdown complete")
}
