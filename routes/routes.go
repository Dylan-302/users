package routes

import (
	"curl/db"
	"curl/models"
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
)

// peticiones GET

func GetUsers(c *gin.Context) {
	var users []models.Usuario
	db.DB.Find(&users)
	c.JSON(http.StatusOK, users)
	db.DB.Preload("Tasks").Find(&users)
}

func GetTasks(c *gin.Context) {
	var tasks []models.Task
	db.DB.Find(&tasks)
	c.JSON(http.StatusOK, tasks)
}

// peticiones POST

func CreateUser(c *gin.Context) {
	var createUser models.Usuario           // crea una variable de tipo usuario q guarda el nuevo usuario a crear
	c.BindJSON(&createUser)                 // lee lo q el cliente envia en el body de la peticion y lo gusrda en la bariable createuser
	db.DB.Create(&createUser)               // guarda el nuevo usuario en la base de datos
	c.JSON(http.StatusCreated, &createUser) // ddevuelver el usuario creado al cliente con un status code 201
}

func CreateTask(c *gin.Context) {

	var task models.Task

	if err := c.BindJSON(&task); err != nil {

		fmt.Println(err)

		c.JSON(400, gin.H{
			"error": err.Error(),
		})

		return
	} else {
		fmt.Println("tarea creada con exito")
	}

	fmt.Printf("%+v\n", task)

	db.DB.Create(&task)

	c.JSON(201, task)
}

//peticiones DELETE

func DeleteUsers(c *gin.Context) {
	var user models.Usuario

	id := c.Param("id")     // obtiene el id del usuario a eliminar de la url
	db.DB.Delete(&user, id) // elimina el usuario de la base de datos usando el id obtenido

	c.JSON(200, gin.H{ // devuelve un mensaje de exito al cliente
		"message": "usuario eliminado con exito",
	})
}

func DeleteTasks(c *gin.Context) {
	var DeleteTask models.Task

	id := c.Param("id")
	db.DB.Delete(&DeleteTask, id)

	c.JSON(200, gin.H{
		"message": "tarea eliminada con exito",
	})
}

// peticiones PUT y PATCH se pueden implementar de manera similar a las peticiones POST, pero en lugar de crear un nuevo registro en la base de datos, se actualiza un registro existente usando el id obtenido de la url para identificar el registro a actualizar.

func PutUsers(c *gin.Context) {

	var putUser models.Usuario

	id := c.Param("id")
	db.DB.First(&putUser, id)
	c.BindJSON(&putUser)

	db.DB.Save(&putUser)
	c.JSON(200, gin.H{
		"message": "usuario editado con exito",
	})
}

func PutTasks(c *gin.Context) {
	var putTask models.Task

	id := c.Param("id")
	db.DB.First(&putTask, id)

	c.BindJSON(&putTask)

	db.DB.Save(&putTask)
}

func PatchTasks(c *gin.Context) {
	var putTask models.Task

	id := c.Param("id")
	db.DB.First(&putTask, id)

	db.DB.Save(&putTask)

	c.JSON(200, gin.H{
		"message": "tarea editada con exito",
	})
}

func PatchUsers(c *gin.Context) {
	var putUser models.Usuario

	id := c.Param("id")
	db.DB.First(&putUser, id)

	db.DB.Save(&putUser)

	c.JSON(200, gin.H{
		"message": "usuario editado con exito",
	})
}
