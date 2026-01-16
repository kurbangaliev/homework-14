package main

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"sync"
	"time"
)

func helloHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"message": "hello, world!"})
}

var server *http.Server
var httpServerExitDone *sync.WaitGroup

func startHttpServer(wg *sync.WaitGroup) *http.Server {
	server := &http.Server{Addr: ":8080"}
	http.HandleFunc("/hello", helloHandler)

	go func() {
		defer wg.Done()

		if err := server.ListenAndServe(); err != http.ErrServerClosed {
			log.Fatalf("startHttpServer: ListenAndServe(): %v", err)
		}
	}()

	return server
}

func startingWaitServer() {
	log.Printf("main: starting HTTP server")
	httpServerExitDone = &sync.WaitGroup{}
	httpServerExitDone.Add(1)
	server = startHttpServer(httpServerExitDone)
}

func shutdownServer() {
	log.Printf("shutdownServer: stopping HTTP server")

	if err := server.Shutdown(context.TODO()); err != nil {
		panic(err)
	}

	httpServerExitDone.Wait()
	log.Printf("shutdownServer: done. exiting")
}

func main() {
	startingWaitServer()

	log.Printf("serving for 10 seconds")
	time.Sleep(10 * time.Second)

	shutdownServer()
}
