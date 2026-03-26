package main

import (
	"context"
	"log"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/muhammedfazall/GoTaskQ/internal/api"
	"github.com/muhammedfazall/GoTaskQ/internal/broker"
	"github.com/muhammedfazall/GoTaskQ/internal/db"
	"github.com/muhammedfazall/GoTaskQ/internal/job"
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
	handler := api.NewHandler(repo, b)

	app := fiber.New()

	app.Get("/health", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{"status": "ok", "time": time.Now()})
	})

	api.RegisterRoutes(app, handler)

	log.Fatal(app.Listen(":8080"))
}
