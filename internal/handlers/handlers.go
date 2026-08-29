package handlers

import (
	"database/sql"
	"echo_url_shortener/internal/database"
	"echo_url_shortener/internal/models"
	"errors"
	"strings"

	"github.com/labstack/echo/v5"
)

func CreateShortURL(c *echo.Context) error {
	var req models.CreateShortURLRequest

	if err := c.Bind(&req); err != nil {
		return c.JSON(400, map[string]string{
			"error": err.Error(),
		})
	}

	for i := 0; i < 5; i++ {
		code, err := generateRandomString()
		if err != nil {
			return c.JSON(500, map[string]string{
				"error": err.Error(),
			})
		}

		_, err = database.DB.Exec(`
			INSERT INTO urls (short_url, long_url)
			VALUES (?, ?)
		`, code, req.URL)

		if err == nil {
			return c.JSON(201, models.CreateShortURLResponse{
				ShortURL: code,
			})
		}

		// UNIQUE constraint nedeniyle çakıştıysa tekrar dene
		if strings.Contains(err.Error(), "UNIQUE constraint failed") {
			continue
		}

		// Başka bir database hatasıysa retry yapma
		return c.JSON(500, map[string]string{
			"error": err.Error(),
		})
	}

	return c.JSON(500, map[string]string{
		"error": "could not generate a unique short URL",
	})
}

func OpenURL(c *echo.Context) error {
	code := c.Param("short_code")

	if code == "" {
		return c.JSON(400, map[string]any{
			"error": "short code is required",
		})
	}

	var longURL string
	err := database.DB.QueryRow(
		`
		SELECT long_url
		FROM urls
		WHERE short_url = ?
		`,
		code,
	).Scan(&longURL)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return c.JSON(404, map[string]string{
				"error": "short code not found",
			})
		}

		return c.JSON(500, map[string]string{
			"error": err.Error(),
		})
	}

	return c.Redirect(302, longURL)
}
