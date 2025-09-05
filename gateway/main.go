package main

import (
	"log"
	"net/http"

	common "github.com/MKSinghDev/go-oms/commons"
	pb "github.com/MKSinghDev/go-oms/commons/api"
	_ "github.com/joho/godotenv/autoload"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

var (
	httpAddr         = common.EnvString("HTTP_ADDR", ":8000")
	orderServiceAddr = "localhost:2000"
)

func main() {
	conn, err := grpc.Dial(orderServiceAddr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		log.Fatalf("Failed to dial server: %v", err)
	}
	defer conn.Close()
	log.Printf("⛓️  Dialing orders service at %s", orderServiceAddr)
	c := pb.NewOrderServiceClient(conn)

	mux := http.NewServeMux()
	NewHandler(c).registerRoutes(mux)

	log.Printf("🚀 Application gateway is listening at %s", httpAddr)
	if err := http.ListenAndServe(httpAddr, mux); err != nil {
		log.Fatal("💥 Failed to start http server")
	}
}
