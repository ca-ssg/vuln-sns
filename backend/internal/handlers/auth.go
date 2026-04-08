package handlers

import (
	"database/sql"
	"log"
	"net/http"

	"github.com/ca-ssg/devin-vuln-app/backend/internal/models"
	"github.com/gin-gonic/gin"
)

func (h *Handler) Login(c *gin.Context) {
	log.Printf("Login attempt")
	var credentials struct {
		UserID   string `json:"user_id"`
		Password string `json:"password"`
	}

	if err := c.BindJSON(&credentials); err != nil {
		log.Printf("Error binding JSON: %v", err)
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request format"})
		return
	}

	// データベースでユーザーの存在確認とパスワード検証
	var user models.User
	query := "SELECT id, nickname, avatar_data FROM users WHERE id = ? AND password = SHA2(?, 256)"
	log.Printf("Executing login query for user_id=%s", credentials.UserID)

	err := h.db.QueryRow(query, credentials.UserID, credentials.Password).Scan(&user.ID, &user.Nickname, &user.AvatarData)
	if err != nil {
		if err == sql.ErrNoRows {
			log.Printf("User not found or invalid password: %s", credentials.UserID)
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid credentials"})
			return
		}
		log.Printf("Database error: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Internal server error"})
		return
	}

	// 認証成功、トークン生成
	log.Printf("Login successful for user: %s", credentials.UserID)
	c.JSON(http.StatusOK, gin.H{
		"token": user.ID + "_token",
		"user":  user,
	})
}
