package handlers

import (
	"github.com/Semadincer03/akademi360/db"
	"github.com/Semadincer03/akademi360/models"
	"database/sql"
	"os"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

func Register(c *fiber.Ctx) error {
	u := new(models.User)
	if err := c.BodyParser(u); err != nil {
		return c.Status(400).SendString("Invalid input")
	}

	hash, _ := bcrypt.GenerateFromPassword([]byte(u.Password), 12)
	_, err := db.DB.Exec(`INSERT INTO users (email, password, role) VALUES ($1, $2, $3)`,
		u.Email, string(hash), u.Role)
	if err != nil {
		return c.Status(500).SendString("Error creating user")
	}

	return c.SendStatus(201)
}

func Login(c *fiber.Ctx) error {
	u := new(models.User)
	if err := c.BodyParser(u); err != nil {
		return c.Status(400).SendString("Invalid input")
	}

	var user models.User
	err := db.DB.QueryRow(`SELECT id, password, role FROM users WHERE email=$1`, u.Email).
		Scan(&user.ID, &user.Password, &user.Role)
	if err == sql.ErrNoRows {
		return c.Status(401).SendString("Invalid credentials")
	}

	if bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(u.Password)) != nil {
		return c.Status(401).SendString("Invalid credentials")
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"user_id": user.ID,
		"role":    user.Role,
		"exp":     time.Now().Add(time.Hour * 72).Unix(),
	})
	t, _ := token.SignedString([]byte(os.Getenv("JWT_SECRET")))

	return c.JSON(fiber.Map{"token": t})
}

func Logout(c *fiber.Ctx) error {
	return c.SendStatus(200)
}
