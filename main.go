package main

import (
	"echo_url_shortener/internal/database"
	"echo_url_shortener/internal/handlers"
	"log"

	"github.com/labstack/echo/v5"
)

func main() {

	if err := database.Init(); err != nil {
		log.Fatal(err)
	}

	defer database.DB.Close()

	_, err := database.DB.Exec(
		`
		CREATE TABLE IF NOT EXISTS urls (
			id INTEGER PRIMARY KEY,
			short_url TEXT NOT NULL UNIQUE,
			long_url TEXT NOT NULL,
			created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
		);
		`,
	)
	if err != nil {
		log.Fatal(err)
	}

	e := echo.New()

	e.POST("/", handlers.CreateShortURL)
	e.GET("/url/:short_code", handlers.OpenURL)

	if err := e.Start(":8080"); err != nil {
		e.Logger.Error("Failed to start server", "Error: ", err)
	}
}
