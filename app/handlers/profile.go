package handlers

import (
	"github.com/gin-gonic/gin"
)

func Profile(c *gin.Context) {
	userID, _ := c.Get("user_id")
	c.JSON(200, gin.H{"message": "protected", "user_id": userID})
}
