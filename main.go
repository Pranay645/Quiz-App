package main

import (
	"log"

	"github.com/gofiber/fiber/v2"

	"github.com/pranay645/quiz_game/engine"
)

type SubmitRequest struct {
	UserID string `json:"user_id"`
	Answer string `json:"answer"`
}

type SubmitResponse struct {
	Correct bool `json:"correct"`
	Winner  bool `json:"winner"`
}

func main() {
	app := fiber.New()
	g := engine.NewGameEngine("yes")

	app.Post("/submit", func(c *fiber.Ctx) error {
		var req SubmitRequest
		if err := c.BodyParser(&req); err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"error": "invalid request",
			})
		}

		isCorrect, isWinner := g.Submit(req.UserID, req.Answer)
		return c.JSON(SubmitResponse{Correct: isCorrect, Winner: isWinner})
	})

	log.Println("🚀 Fiber server running on :8080")
	log.Fatal(app.Listen(":8080"))
}
