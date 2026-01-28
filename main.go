package main

import (
	"ambassador/src/database"
	"ambassador/src/routes"
	"fmt"
	"log"
	"os"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/joho/godotenv"
)

func main() {
	// ✅ Load .env first
	if err := godotenv.Load(); err != nil {
		fmt.Println("⚠️ .env file not found, skipping...")
	}

	// ✅ Debug check
	fmt.Println("SMTP_HOST:", os.Getenv("SMTP_HOST"))
	fmt.Println("SMTP_PORT:", os.Getenv("SMTP_PORT"))

	database.Connect()
	database.AutoMigrate()
	database.SetupRedis()
	database.SetupCacheChannel()

	app := fiber.New()

	app.Use(cors.New(cors.Config{
		AllowOrigins:     "http://localhost:3000, http://127.0.0.1:3000, http://localhost:4000, http://127.0.0.1:4000, http://localhost:5000, http://127.0.0.1:5000",
		AllowHeaders:     "Origin, Content-Type, Accept, Authorization",
		AllowMethods:     "GET,POST,PUT,DELETE,OPTIONS",
		AllowCredentials: true,
	}))

	routes.Setup(app)

	fmt.Println("Server starting on :8000 ...")

	if err := app.Listen(":8000"); err != nil {
		log.Fatal(err)
	}
}
