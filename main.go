package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"time"
)

// Task defines the data structure for a single todo item.
// Struct tags like `json:"id"` tell the json package how to map fields.
type Task struct {
	ID        int       `json:"id"`
	Title     string    `json:"title"`
	Done      bool      `json:"done"`
	CreatedAt time.Time `json:"CreatedAt"`
}

// findID performs a linear search through the task slice to find a specific ID.
// Returns the index if found, or -1 if the ID doesn't exist.
func findID(tasks []Task, TargetID int) int {
	for i, task := range tasks {
		if task.ID == TargetID {
			return i
		}
	}
	return -1
}

// saveTasks converts the slice to JSON format and writes it to the disk.
func saveTasks(filename string, tasks []Task) {
	// MarshalIndent makes the JSON file human-readable with 2-space indentation.
	data, err := json.MarshalIndent(tasks, "", "  ")
	if err != nil {
		log.Fatal("Error encoding json: ", err)
	}

	// 0644 gives read/write permissions to the owner and read permissions to others.
	err = os.WriteFile(filename, data, 0644)
	if err != nil {
		log.Fatal("Error writing file: ", err)
	}
}

func main() {
	// Define command-line flags.
	// The variables are pointers (e.g., *addTask) to the values entered by the user.
	addTask := flag.String("add", "", "Name of the task to add")
	listTasks := flag.Bool("list", false, "List tasks")
	showTask := flag.Int("id", 0, "Display selected id")
	stateTask := flag.Int("done", 0, "Change state of task (done to not done and vice versa)")
	removeTask := flag.Int("rm", 0, "Removes selected task")

	flag.Parse()

	// Locate the user's home directory to store data persistently.
	currentUser, err := os.UserHomeDir()
	if err != nil {
		log.Fatal("Error finding home directory ", err)
	}

	// Construct a cross-platform path: ~/.local/share/todogo/tasks.json
	tasksFile := filepath.Join(currentUser, ".local", "share", "todogo", "tasks.json")

	// Flag to track if we actually modified data (to avoid unnecessary disk writes).
	changed := false

	// Ensure the storage directory and file exist before proceeding.
	_, err = os.Stat(tasksFile)
	if err != nil {
		// Create the directory path (0755: rwxr-xr-x).
		err = os.MkdirAll(filepath.Join(currentUser, ".local", "share", "todogo"), 0755)
		if err != nil {
			log.Fatal("Error creating directory at ~/.local/share/todogo ", err)
		}
		// Create the initial empty file.
		_, err = os.Create(tasksFile)
		if err != nil {
			log.Fatal("Error creating file at ~/.local/share/todogo/tasks.json ", err)
		}
	}

	// Read the existing JSON data from the file.
	data, err := os.ReadFile(tasksFile)
	if err != nil {
		log.Fatal("Problem reading json file ", err)
	}

	tasks := []Task{}

	// If the file is newly created or empty, initialize it with an empty JSON array [].
	if len(data) == 0 {
		empty := []byte("[]")
		os.WriteFile(tasksFile, empty, 0644)
		data = empty
	}

	// Convert JSON bytes into our slice of Task structs.
	err = json.Unmarshal(data, &tasks)
	if err != nil {
		log.Fatal("Error decoding json ", err)
	}

	// Logic for adding a new task.
	if *addTask != "" {
		NewId := 1

		// Auto-increment ID based on the last item in the list.
		if len(tasks) != 0 {
			NewId = tasks[len(tasks)-1].ID + 1
		}

		task := Task{
			ID:        NewId,
			Title:     *addTask,
			Done:      false,
			CreatedAt: time.Now(),
		}

		tasks = append(tasks, task)
		changed = true
	}

	// Display all tasks as a raw JSON string.
	if *listTasks {
		fmt.Println(string(data))
	}

	// Display details for a specific task ID.
	if *showTask > 0 {
		idx := findID(tasks, *showTask)
		if idx >= 0 {
			fmt.Printf("Task ID: %d\nTitle: %s\nDone: %t\n\nCreated at: %v\n",
				tasks[idx].ID, tasks[idx].Title, tasks[idx].Done, tasks[idx].CreatedAt)
		}
	}

	// Toggle the 'Done' status of a task.
	if *stateTask > 0 {
		idx := findID(tasks, *stateTask)
		if idx >= 0 {
			tasks[idx].Done = !tasks[idx].Done
			fmt.Printf("Changed task %s from %t to %t\n", tasks[idx].Title, !tasks[idx].Done, tasks[idx].Done)
			changed = true
		}
	}

	// Remove a task using slice manipulation.
	if *removeTask > 0 {
		idx := findID(tasks, *removeTask)
		if idx >= 0 {
			taskTitle := tasks[idx].Title
			// Delete by joining everything before the index and everything after it.
			tasks = append(tasks[:idx], tasks[idx+1:]...)
			fmt.Printf("Removed task %s of ID %d\n", taskTitle, *removeTask)
			changed = true
		}
	}

	// If no flags were provided, show the usage guide.
	if *addTask == "" && !*listTasks && *showTask < 1 && *stateTask < 1 && *removeTask < 1 {
		flag.Usage()
	}

	// Only overwrite the file if the data in memory was modified.
	if changed {
		saveTasks(tasksFile, tasks)
	}
}
