package main

import (
	"context"
	"fmt"
	"log"
	"net/http"

	"connectrpc.com/connect"
	ludov1 "github.com/rakesh740/ludo/server/gen/ludo/v1"
	"github.com/rakesh740/ludo/server/gen/ludo/v1/ludov1connect"
)

func main() {
	client := ludov1connect.NewLudoServiceClient(
		http.DefaultClient,
		"http://localhost:8080",
		connect.WithGRPC(),
	)

	for i := 0; i < 10; i++ {
		res, err := CreateTask(client, fmt.Sprintf("Task descriptions %d", i+9999999992))
		if err != nil {
			log.Println(err)
			return
		}
		log.Println(res.Msg)

	}

	tasks, err := client.GetAllTasks(
		context.Background(),
		connect.NewRequest(&ludov1.GetAllTasksRequest{}),
	)
	if err != nil {
		log.Println(err)
		return
	}
	log.Println(tasks.Msg.Tasks)

}

func CreateTask(client ludov1connect.LudoServiceClient, title string) (*connect.Response[ludov1.Task], error) {
	res, err := client.CreateTask(
		context.Background(),
		connect.NewRequest(&ludov1.CreateTaskRequest{
			Title: title,
		}),
	)
	return res, err
}

func GetAllTasks(client ludov1connect.LudoServiceClient) (*connect.Response[ludov1.GetAllTasksResponse], error) {
	res, err := client.GetAllTasks(
		context.Background(),
		connect.NewRequest(&ludov1.GetAllTasksRequest{}),
	)
	return res, err
}
