package main

import (
	"encoding/json"
	"errors"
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

// AddTask takes a task description and add it to the .json file.
func AddTask(description string) error {

	if strings.TrimSpace(description) == "" {
		return errors.New("description can't be empty")
	}

}
