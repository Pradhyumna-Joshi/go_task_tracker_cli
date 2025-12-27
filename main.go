package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"sort"
	"strconv"
	"strings"
	"time"
)

type TaskStatus string

const (
	TaskTodo       TaskStatus = "todo"
	TaskInProgress TaskStatus = "in-progress"
	TaskDone       TaskStatus = "done"
)

const (
	CmdAdd            = "add"
	CmdUpdate         = "update"
	CmdDelete         = "delete"
	CmdList           = "list"
	CmdMarkInProgress = "mark-in-progress"
	CmdMarkDone       = "mark-done"
)

type Task struct {
	Id          int
	Description string
	Status      TaskStatus
	CreatedAt   string
	UpdatedAt   string
}

func (t Task) String() string {
	return fmt.Sprintf("%d\t%s\t\t%s\t\t%s\t\t%s\n",
		t.Id, t.Description, t.Status, t.CreatedAt, t.UpdatedAt)

}

var todos []*Task
var countId = 1

func updateStatus(id int, status TaskStatus, updatedAt string) {
	for _, todo := range todos {
		if todo.Id == id {
			todo.Status = status
			todo.UpdatedAt = updatedAt
		}
	}
	WriteToFile(todos)
}

func filterTodos(status TaskStatus) {

	for _, todo := range todos {
		if todo.Status == status {
			fmt.Println(todo)
		}
	}
}

/*
	func ReadFromFile() {
		data, err := os.ReadFile("output.json")
		if err != nil {
			fmt.Printf("Error : %s", err.Error())
			return
		}

		json.Unmarshal(data, &todos)

		for _, todo := range todos {
			fmt.Println(todo)
		}
	}
*/
func ReadFromFile() {

	f, err := os.Open("output.json")
	if err != nil {
		fmt.Printf("Error : %s", err.Error())
		return
	}
	defer f.Close()

	err = json.NewDecoder(f).Decode(&todos)
	if err != nil {
		fmt.Printf("Error : %s", err.Error())
		return
	}
	sort.Slice(todos, func(i int, j int) bool {
		return todos[i].Id < todos[j].Id
	})
	countId = 0
	for _, todo := range todos {
		if todo.Id > countId {
			countId = todo.Id
		}
	}
}

func WriteToFile(todos []*Task) {

	f, err := os.Create("output.json")
	if err != nil {
		fmt.Printf("Error : %s", err.Error())
		return
	}

	defer f.Close()

	data, err := json.MarshalIndent(todos, "", " ")
	if err != nil {
		fmt.Printf("Error : %s", err.Error())
		return
	}

	_, err = f.Write(data)
	if err != nil {
		fmt.Printf("Error : %s", err.Error())
		return
	}

}

func main() {
	ReadFromFile()
	scanner := bufio.NewScanner(os.Stdin)

	fmt.Print("task-cli >> ")
	for scanner.Scan() {

		input := scanner.Text()
		command := strings.Split(input, " ")
		op := command[0]
		t := time.Now()
		formattedDateTime := t.Format("2 Jan 06 03:04PM")
		if op == CmdList && len(command) > 1 {
			switch command[1] {
			case "done":
				op = "list done"
			case "todo":
				op = "list todo"
			case "in-progress":
				op = "list in-progress"
			}
		}
		switch op {
		case CmdAdd:
			if len(command) < 2 {
				fmt.Println("Description required")
				continue
			}
			desc := strings.Join(command[1:], " ")
			todos = append(todos, &Task{
				Id:          countId,
				Description: desc,
				Status:      TaskTodo,
				CreatedAt:   formattedDateTime,
				UpdatedAt:   formattedDateTime,
			})
			fmt.Printf("Task Added Successfully (ID : %d)\n", countId)
			WriteToFile(todos)
			countId++
		case CmdList:
			if len(todos) > 0 {
				fmt.Println("\nId\tDescription\t\tStatus\t\tCreatedAt\t\tUpdatedAt")
				for _, value := range todos {
					fmt.Println(value)
				}
			} else {
				fmt.Println("No todos to display")
			}

		case CmdUpdate:
			if len(command) < 2 {
				fmt.Println("Invalid command")
				continue
			}
			id, err := strconv.Atoi(command[1])
			fmt.Println(id)
			if err != nil {
				fmt.Println("Something went wrong!!!. Please try again")
			}

			newDesc := strings.Join(command[2:], " ")
			for _, todo := range todos {
				if todo.Id == id {
					todo.Description = newDesc
					todo.UpdatedAt = formattedDateTime
				}
			}
			WriteToFile(todos)
		case CmdDelete:
			if len(command) < 2 {
				fmt.Println("Invalid command")
				continue
			}
			id, err := strconv.Atoi(command[1])
			if err != nil {
				fmt.Println("Something went wrong!!!. Please try again")
			}
			for index, todo := range todos {
				if todo.Id == id {
					todos = append(todos[:index], todos[index+1:]...)
					break
				}
			}
			WriteToFile(todos)

		case CmdMarkInProgress:
			if len(command) < 2 {
				fmt.Println("Invalid command")
				continue
			}
			id, err := strconv.Atoi(command[1])
			if err != nil {
				fmt.Println("Something went wrong!!!. Please try again")
			}
			updateStatus(id, TaskInProgress, formattedDateTime)
		case CmdMarkDone:
			if len(command) < 2 {
				fmt.Println("Invalid command")
				continue
			}
			id, err := strconv.Atoi(command[1])
			if err != nil {
				fmt.Println("Something went wrong!!!. Please try again")
			}
			updateStatus(id, TaskDone, formattedDateTime)
		case "list done":
			filterTodos(TaskDone)
		case "list todo":
			filterTodos(TaskTodo)
		case "list in-progress":
			filterTodos(TaskInProgress)
		}

		fmt.Print("\ntask-cli >> ")

	}

}
