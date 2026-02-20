package main

import (
	"net/http"

	"connectrpc.com/connect"
	"connectrpc.com/validate"
	"github.com/rakesh740/ludo/server/gen/ludo/v1/ludov1connect"
	"github.com/rakesh740/ludo/server/internal/handler"
	"github.com/rakesh740/ludo/server/internal/service"
	"github.com/rakesh740/ludo/server/internal/store"
	"go.uber.org/zap"
)

func main() {
	log, err := zap.NewDevelopment()
	if err != nil {
		panic(err)
	}
	defer log.Sync()

	taskStore := store.NewTaskStore(log)
	taskSvc := service.NewTaskService(taskStore, log)
	ludoServer := handler.NewLudoServer(taskSvc, log)

	mux := http.NewServeMux()
	path, h := ludov1connect.NewLudoServiceHandler(
		ludoServer,
		connect.WithInterceptors(validate.NewInterceptor()),
	)
	mux.Handle(path, h)

	p := new(http.Protocols)
	p.SetHTTP1(true)
	p.SetUnencryptedHTTP2(true)
	srv := http.Server{
		Addr:      ":8080",
		Handler:   corsMiddleware(mux),
		Protocols: p,
	}

	log.Info("server started", zap.String("addr", ":8080"))
	if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatal("server crashed", zap.Error(err))
	}
}

func corsMiddleware(next http.Handler) http.Handler {
	allowedOrigins := map[string]bool{
		"http://localhost:3000": true,
		"http://localhost:5173": true,
	}

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		origin := r.Header.Get("Origin")
		if allowedOrigins[origin] {
			w.Header().Set("Access-Control-Allow-Origin", origin)
			w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
			w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization, Connect-Protocol-Version, Connect-Timeout, Connect-Accept-Encoding")
			w.Header().Set("Access-Control-Expose-Headers", "Content-Type, Connect-Protocol-Version, Connect-Timeout, Connect-Accept-Encoding")
			w.Header().Set("Access-Control-Max-Age", "86400")
		}

		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusOK)
			return
		}

		next.ServeHTTP(w, r)
	})
}
