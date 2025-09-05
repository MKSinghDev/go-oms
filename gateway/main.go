package main

import (
	"log"
	"net/http"

	"github.com/MKSinghDev/go-oms/common"
	_ "github.com/joho/godotenv/autoload"
)

var httpAddr = common.EnvString("HTTP_ADDR", ":8080")

func main() {
	mux := http.NewServeMux()
	NewHandler().registerRoutes(mux)

	log.Printf("🚀 Application gateway is listening at %s", httpAddr)
	if err := http.ListenAndServe(httpAddr, mux); err != nil {
		log.Fatal("💥 Failed to start http server")
	}
}
