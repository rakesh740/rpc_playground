package main

import (
	"context"
	"fmt"
	"log"
	"net/http"

	"connectrpc.com/connect"
	"connectrpc.com/validate"
	ludov1 "github.com/rakesh740/ludo/server/gen/ludo/v1"
	"github.com/rakesh740/ludo/server/gen/ludo/v1/ludov1connect"
)

type LudoServer struct{}

func (s *LudoServer) Greet(
	_ context.Context,
	req *connect.Request[ludov1.GreetRequest],
) (*connect.Response[ludov1.GreetResponse], error) {
	res := &ludov1.GreetResponse{
		Greeting: fmt.Sprintf("Hello, %s!", req.Msg.Name),
	}
	return connect.NewResponse(res), nil
}

func main() {
	server := &LudoServer{}
	mux := http.NewServeMux()
	path, handler := ludov1connect.NewLudoServiceHandler(
		server,
		// Validation via Protovalidate is almost always recommended
		connect.WithInterceptors(validate.NewInterceptor()),
	)
	mux.Handle(path, handler)
	p := new(http.Protocols)
	p.SetHTTP1(true)
	// Use h2c so we can serve HTTP/2 without TLS.
	p.SetUnencryptedHTTP2(true)
	s := http.Server{
		Addr:      "localhost:8080",
		Handler:   mux,
		Protocols: p,
	}
	fmt.Printf("==== server started ====\n")
	err := s.ListenAndServe()
	if err != nil {
		log.Fatalf("server crashed %v", err)
	}
}
