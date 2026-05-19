package middleware

import (
	"curl/db"
	"curl/models"

	"github.com/gin-gonic/gin"
)

func MiddlewareUsers() gin.HandlerFunc {

	return func(c *gin.Context) {

		var users []models.Usuario

		result := db.DB.First(&users, c.Param("id"))

		if result.Error != nil {

			c.JSON(404, gin.H{
				"message": "usuario no encontrado",
			})
			c.Abort()

			return
		}

		c.Next()
	}
}

func MiddlewareTasks() gin.HandlerFunc {

	return func(c *gin.Context) {

		var tasks []models.Task

		result := db.DB.First(&tasks, c.Param("id"))

		if result.Error != nil {
			c.JSON(404, gin.H{
				"message": "tarea no encontrada",
			})
			c.Abort()
			return
		}

		c.Next()
	}
}
