package main

import (
	"context"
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
	res, err := client.Greet(
		context.Background(),
		connect.NewRequest(&ludov1.GreetRequest{
			Name: "host",
		}),
	)
	if err != nil {
		log.Println(err)
		return
	}
	log.Println(res.Msg.Greeting)
}
