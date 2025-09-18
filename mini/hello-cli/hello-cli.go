package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
)

type Task struct {
	ID   int    `json: "id" `
	Text string `json:"text"`
	Done bool   `json:"done"`
}

const dbFile = "tasks.json"

// Load tasks from file
func loadTasks() ([]Task, error) {
	if _, err := os.Stat(dbFile); os.IsNotExist(err) {
		return []Task{}, nil
	}
	file, err := os.Open(dbFile)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	var tasks []Task
	if err := json.NewDecoder(file).Decode(&tasks); err != nil {
		return nil, err
	}
	return tasks, nil

}

// save tasks to file
func saveTasks(tasks []Task) error {
	file, err := os.Create(dbFile)
	if err != nil {
		return err
	}
	defer file.Close()
	return json.NewEncoder(file).Encode(tasks)
}

func main() {
	//define CLI Flags
	add := flag.String("add", " ", "Add new task")
	list := flag.Bool("list", false, "list all tasks")
	done := flag.Int("done", 0, "Mark task as done (BY ID)")
	flag.Parse()

	tasks, err := loadTasks()
	if err != nil {
		fmt.Print("Error:", err)
		return
	}

	switch {
	case *add != "":
		id := len(tasks) + 1
		tasks = append(tasks, Task{ID: id, Text: *add})
		saveTasks(tasks)
		fmt.Println("Added task: ", *add)

	case *list:
		if len(tasks) == 0 {
			fmt.Println("No tasks Yet")
			return
		}
		for _, t := range tasks {
			status := "NO"
			if t.Done {
				status = "YES"
			}
			fmt.Println("[%d] %s %s \n", t.ID, status, t.Text)

		}
	case *done > 0:
		found := false
		for i := range tasks {
			if tasks[i].ID == *done {
				tasks[i].Done = true
				found = true
			}
		}

		if found {
			saveTasks(tasks)
			fmt.Println("Markedtask", *done, "as done !")
		} else {
			fmt.Println("Task not found")
		}

	default:
		fmt.Println("Usage")
		fmt.Println(filepath.Base(os.Args[0]), "--add \"Task text\"")
		fmt.Println(filepath.Base(os.Args[0]), "--list")
		fmt.Println(filepath.Base(os.Args[0]), "--done 2")

	}
}
