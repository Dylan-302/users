package main

import (
	"log"

	"github.com/gin-gonic/gin"

	"curl/db"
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
	r.GET("/curl/users", routes.GetUsers)

	r.GET("/curl/tasks", routes.GetTasks)

	// rutas POST

	r.POST("/curl/create/user", routes.CreateUser)

	r.POST("/curl/create/task", routes.CreateTask)

	// rutas DELETE

	r.DELETE("/curl/delete/users/:id", routes.DeleteUsers)

	r.DELETE("/curl/delete/tasks/:id", routes.DeleteTasks)

	// rutas PUT y PATCH

	r.PUT("/curl/put/users/:id", routes.PutUsers)

	r.PATCH("/curl/put/tasks/:id", routes.PatchTasks)

	r.Run(":8080")
}
