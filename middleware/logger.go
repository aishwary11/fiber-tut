package middleware

import (
	"fmt"
	"os"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/logger"
)

func Logger(port string) fiber.Handler {
	return logger.New(logger.Config{
		Format: fmt.Sprintf("[${time}] [${ip}]: %s ${status} - ${method} ${path} - ${body}\n", port),
		Stream: os.Stdout,
	})
}
