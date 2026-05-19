package main

import (
	"log"

	"github.com/gin-gonic/gin"

	"curl/db"
	"curl/middleware"
	"curl/models"
	"curl/routes"
)

func main() {

	r := gin.Default()

	// CONECTAR DB
	if err := db.Connect(); err != nil {
		log.Fatal(err)
	}

	// MIGRACIONES
	db.DB.AutoMigrate(
		&models.Usuario{},
		&models.Task{},
	)

	r.GET("/curl", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"message": "bienvenid@ a nuestra API de tareas",
		})
	})

	// rutas GET
	r.GET("/users", middleware.MiddlewareUsers(), routes.GetUsers)

	r.GET("/tasks", middleware.MiddlewareTasks(), routes.GetTasks)

	// rutas POST

	r.POST("/create/users", routes.CreateUser)

	r.POST("/create/tasks", routes.CreateTask)

	// rutas DELETE

	r.DELETE("/delete/users/:id", routes.DeleteUsers)

	r.DELETE("/delete/tasks/:id", routes.DeleteTasks)

	// rutas PUT y PATCH

	r.PUT("/put/users/:id", routes.PutUsers)

	r.PUT("/put/tasks/:id", routes.PutTasks)

	r.PATCH("/patch/tasks/:id", routes.PatchTasks)

	r.PATCH("/patch/users/:id", routes.PatchUsers)

	r.Run(":8080")
}
