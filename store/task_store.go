package store

import (
	"stability-test-task-api/models"
)

var Tasks = []models.Task{
	{ID: 1, Title: "Learn Go", Done: false},
	{ID: 2, Title: "Build API", Done: false},
}

func GetAllTasks() []models.Task {
	if (len(Tasks) == 0){
		return nil
	}
	return Tasks
}

func GetTaskByID(id int) *models.Task {
	for _, t := range Tasks {
		if t.ID == id {		
			return &t
		}
	}
	return nil
}

func AddTask(task models.Task) bool {
	var idIsExist bool = false
	for _, t := range Tasks {
		if t.ID == task.ID {
			idIsExist = true
			return idIsExist
		}
	}
	Tasks = append(Tasks, task)
	return idIsExist
}

func DeleteTask(id int) bool{
	var idIsExist bool = false
	for i, t := range Tasks {
		if t.ID == id {
			Tasks = append(Tasks[:i], Tasks[i+1:]...)
			idIsExist = true
			return idIsExist
		}
	}
	return idIsExist
}

func UpdateTask(task models.UpdateTask,ID int) bool {
	var idIsExist bool = false
	for index, t := range Tasks {
		if t.ID == ID {
			Tasks[index].Title = task.Title
			Tasks[index].Done = task.Done
			idIsExist = true
			return idIsExist
		}
	}
	return idIsExist
}
