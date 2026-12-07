package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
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

/*checkError(e error) a custom function to that checks if error exits and print out the error message.*/

func checkError(err error) {
	if err != nil {
		fmt.Errorf("Error : %w", err)
		return
	}
}

// loadTasks() checks if out .json file for storage file exist if not it create it.
func loadTasks() (Task, error) {
	var task Task
	data, err := os.ReadFile("task.json")
	if errors.Is(err, os.ErrNotExist) {
		err := os.WriteFile("task.json", data, 0644)
		if err != nil {
			checkError(err)
		}

	}

	if err := json.Unmarshal(data, &task); err != nil {
		checkError(err)
	}
	return task, nil
}

// AddTask takes a task description and add it to the .json file.
func AddTask(description string) error {

	if strings.TrimSpace(description) == "" {
		return errors.New("description can't be empty")
	}

}
