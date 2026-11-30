package auth

import (
	"context"
	"log"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"golang.org/x/crypto/bcrypt"
)

// fail logs the real error server-side and sends a generic JSON error to the
// client. Kept local (rather than importing internal/middleware) because
// middleware already imports auth for token parsing.
func fail(c *gin.Context, status int, publicMsg string, err error) {
	if err != nil {
		log.Printf("[error] %s %s -> %s: %v", c.Request.Method, c.Request.URL.Path, publicMsg, err)
	}
	c.JSON(status, gin.H{"error": publicMsg})
}

type Handler struct {
	Users     *mongo.Collection
	JWTSecret string
}

func NewHandler(users *mongo.Collection, jwtSecret string) *Handler {
	return &Handler{Users: users, JWTSecret: jwtSecret}
}

func (h *Handler) Signup(c *gin.Context) {
	var req SignupRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		fail(c, 400, "invalid email or password (min 8 chars)", err)
		return
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		fail(c, 500, "could not create account", err)
		return
	}

	user := User{
		ID:           uuid.NewString(),
		Email:        req.Email,
		PasswordHash: string(hash),
		CreatedAt:    time.Now().UTC(),
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()
	if _, err := h.Users.InsertOne(ctx, user); err != nil {
		if mongo.IsDuplicateKeyError(err) {
			fail(c, 409, "email already registered", err)
			return
		}
		fail(c, 500, "could not create account", err)
		return
	}

	token, err := GenerateToken(h.JWTSecret, user.ID)
	if err != nil {
		fail(c, 500, "could not create account", err)
		return
	}
	c.JSON(201, gin.H{"token": token, "user": gin.H{"id": user.ID, "email": user.Email}})
}

func (h *Handler) Login(c *gin.Context) {
	var req LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		fail(c, 400, "invalid credentials", err)
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	var user User
	err := h.Users.FindOne(ctx, bson.M{"email": req.Email}).Decode(&user)
	if err != nil {
		// Same generic error whether the email doesn't exist or the password
		// is wrong, to avoid user enumeration.
		fail(c, 401, "invalid credentials", err)
		return
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.Password)); err != nil {
		fail(c, 401, "invalid credentials", err)
		return
	}

	token, err := GenerateToken(h.JWTSecret, user.ID)
	if err != nil {
		fail(c, 500, "could not log in", err)
		return
	}
	c.JSON(200, gin.H{"token": token, "user": gin.H{"id": user.ID, "email": user.Email}})
}
