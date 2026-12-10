package main

import (
	"fmt"
	"os"
)

func main() {

	if len(os.Args) < 2 {
		fmt.Println("Usage: go run <action> <item>")
		fmt.Print("Actions: [add, ]")
		return
	}

	switch os.Args[1] {
	case "add":
		if len(os.Args) < 3 {
			return
		}
		if err := AddTask(os.Args[2]); err != nil {
			fmt.Println(err)
		}

	case "update":
		if len(os.Args) < 4 {
			return
		}
		if err := UpdateTask(os.Args[2], os.Args[3]); err != nil {
			fmt.Println(err)
		}
	case "in-progress":
		if len(os.Args) < 2 {
			return
		}
		if err := MarkInProgress(os.Args[2]); err != nil {
			fmt.Println(err)
		}
	case "delete":
		if len(os.Args) < 3 {
			return
		}
		if err := DeleteTask(os.Args[2]); err != nil {
			fmt.Println(err)
		}
	case "mark-done":
		if len(os.Args) < 3 {
			return
		}
		if err := MarkDone(os.Args[2]); err != nil {
			fmt.Println(err)
		}
	case "list":
		if len(os.Args) >= 3 {
			if err := ListTasks(os.Args[2]); err != nil {
				fmt.Println(err)
			}
		} else {
			if err := ListTasks(""); err != nil {
				fmt.Println(err)
			}
		}
	default:
		fmt.Println("Filter method invalid")
	}
}
