package handlers

import (
	"stability-test-task-api/models"
	"stability-test-task-api/store"
	"strconv"

	"github.com/gofiber/fiber/v2"
)

func GetTasks(c *fiber.Ctx) error {
	tasks := store.GetTasks()
	if tasks == nil {
		return c.Status(404).JSON(fiber.Map{
			"error": "Tasks not found",
		})
	}
	return c.Status(201).JSON(tasks)
}

func GetTaskById(c *fiber.Ctx) error {
	idParam := c.Params("id")
	id, _ := strconv.Atoi(idParam)
	task := store.GetTaskById(id)
	if task == nil {
		return c.Status(404).JSON(fiber.Map{
			"error": "Task not found",
		})
	}
	return c.Status(200).JSON(task)
}

func CreateTask(c *fiber.Ctx) error {
	var task models.Task
	if err := c.BodyParser(&task); err != nil {
		return c.Status(400).JSON(fiber.Map{
			"error": err,
		})
	}
	
	response := store.CreateTask(task)
	if (response) {
		return c.Status(400).JSON(fiber.Map{
			"error": "ID already exists",
		})	
	}
	return c.Status(201).JSON(task)
}

func DeleteTask(c *fiber.Ctx) error {
	idParam := c.Params("id")
	id, _ := strconv.Atoi(idParam)
	response := store.DeleteTask(id)
	if (!response) {
		return c.Status(404).JSON(fiber.Map{
			"error": "Id not found",
		})
	}
	return c.JSON(fiber.Map{
		"message": "Deleted Succesfully",
	})
}

func UpdateTask(c *fiber.Ctx) error {
	idParam := c.Params("id")
	id, _ := strconv.Atoi(idParam)
	var task models.UpdateTask
	if err := c.BodyParser(&task); err != nil {
		return c.Status(400).JSON(fiber.Map{
			"error": err,
		})
	}
	
	response :=store.UpdateTask(task,id)
	if (!response) {
		return c.Status(404).JSON(fiber.Map{
			"error": "Id not found",
		})
		
	}
	return c.Status(200).JSON(task)
		
}



