package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

type Task struct {
	ID          string    `json:"id"`
	Description string    `json:"description"`
	Status      string    `json:"status"`
	CreatedAt   time.Time `json:"time_created"`
	UpdatedAt   time.Time `json:"time_updated"`
}

/*checkError(e error) a custom function to that checks if error exits and print out the error message.

func checkError(err error) {
	if err != nil {
		fmt.Errorf("Error : %w", err)
		return
	}
}*/

// loadTasks() checks if out .json file for storage file exist if not it create it.
func loadTasks() ([]Task, error) {
	var tasks []Task
	data, err := os.ReadFile("task.json")
	if errors.Is(err, os.ErrNotExist) {
		err := os.WriteFile("task.json", []byte("[]"), 0644)
		if err != nil {
			return nil, err
		}

	} else if err != nil {
		return nil, err
	}
	if len(data) == 0 {
		return tasks, nil
	}
	if err := json.Unmarshal(data, &tasks); err != nil {
		return nil, err
	}
	return tasks, nil
}

// saveTasks saves the added task to the task.json file if the file does not exist it create it.
func saveTasks(tasks []Task) error {
	data, err := json.MarshalIndent(tasks, "", "   ")
	if err != nil {
		return err
	}

	if err := os.WriteFile("task.json", data, 0644); err != nil {
		return err
	}
	return nil
}

/* generateNextID generate the ID numbers in a formatted pattern with all trailing spaces removed.*/
func generateNextID(tasks []Task) string {

	maxNumber := 0

	for _, task := range tasks {
		num := strings.TrimPrefix(task.ID, "TT")
		strNum, err := strconv.Atoi(num)
		if err != nil {
			continue
		}

		if strNum > maxNumber {
			maxNumber = strNum
		}
	}
	return fmt.Sprintf("TT%02d", maxNumber+1)
}

// AddTask takes a task description and add it to the .json file.
func AddTask(description string) error {
	if strings.TrimSpace(description) == "" {
		return errors.New("description can't be empty")
	}

	tasks, err := loadTasks()
	if err != nil {
		return err
	}

	id := generateNextID(tasks)
	newTask := Task{ID: id, Description: strings.TrimSpace(description), Status: "todo", CreatedAt: time.Now(), UpdatedAt: time.Now()}

	tasks = append(tasks, newTask)
	if err := saveTasks(tasks); err != nil {
		return err
	}

	fmt.Printf("Task added successfully (ID:%s)\n", id)
	return nil

}

/* findTaskIndex check if a specified ID number exist, if it does it returns the ID number if not it returns -1 with an error message */
func findTaskIndex(tasks []Task, id string) (int, error) {

	for i, task := range tasks {
		if strings.EqualFold(task.ID, id) {
			return i, nil
		}

	}
	return -1, fmt.Errorf("Task ID %v not found", id)
}

// UpdateTask updated a specific task description specified by the ID and a New Description.
func UpdateTask(id string, newDescription string) error {
	tasks, err := loadTasks()
	if err != nil {
		return err
	}
	if strings.TrimSpace(newDescription) == "" {
		return errors.New("description can't be empty")
	}
	index, err := findTaskIndex(tasks, id)
	if err != nil {
		return err
	}

	tasks[index].Description = strings.TrimSpace(newDescription)
	tasks[index].UpdatedAt = time.Now()
	if err := saveTasks(tasks); err != nil {
		fmt.Println(err)
	}
	fmt.Println("Task updated successfully")
	return nil
}

// DeleteTask a task based on the specified ID.
func DeleteTask(id string) error {

	tasks, err := loadTasks()
	if err != nil {
		return err
	}
	index, err := findTaskIndex(tasks, id)
	if err != nil {
		return err
	}
	tasks = append(tasks[:index], tasks[index+1:]...)
	if err := saveTasks(tasks); err != nil {
		fmt.Println(err)
	}
	fmt.Println("Task deleted successfully")
	return nil
}

// MarkInProgress changes the status of a tasks to "in-progress" using the ID number.
func MarkInProgress(id string) error {
	tasks, err := loadTasks()
	if err != nil {
		return err
	}

	index, err := findTaskIndex(tasks, id)
	if err != nil {
		return err
	}

	tasks[index].Status = "in-progress"
	tasks[index].UpdatedAt = time.Now()
	if err := saveTasks(tasks); err != nil {
		return err
	}
	fmt.Printf("Task (ID: %v) status updated successfully\n", id)
	return nil
}

// MarkDone changes the status of a tasks to "done" using the ID number.
func MarkDone(id string) error {
	tasks, err := loadTasks()
	if err != nil {
		return err
	}
	index, err := findTaskIndex(tasks, id)
	if err != nil {
		return err
	}
	tasks[index].Status = "done"
	tasks[index].UpdatedAt = time.Now()
	if err := saveTasks(tasks); err != nil {
		return err
	}
	fmt.Printf("Task (ID: %v) status marked [done]\n", id)
	return nil

}

func ListTasks(filterStatus string) error {
	tasks, err := loadTasks()
	if err != nil {
		return err
	}

	status := strings.ToLower(strings.TrimSpace(filterStatus))
	if status != "" && status != "todo" && status != "in-progress" && status != "done" {
		return errors.New("invalid status filter")
	}

	found := false
	for _, task := range tasks {
		if status != "" && task.Status != status {
			continue
		}
		fmt.Printf("[%s] (%s) %s\n", task.ID, task.Status, task.Description)
		found = true

	}
	if !found {
		fmt.Println("No task found!")
	}
	return nil
}
