package main

import (
	"fmt"
	"log"
	"os"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

// defaultListenAddr listens on the loopback interface only.
// Requests must come through the Nginx reverse proxy on the same host.
const defaultListenAddr = "127.0.0.1:4444"

func init() {
	if err := godotenv.Load(); err != nil {
		log.Print("No .env file found")
	}

	gin.SetMode(os.Getenv("GIN_MODE"))
}

func listenAddr() string {
	if addr := os.Getenv("LISTEN_ADDR"); addr != "" {
		return addr
	}
	return defaultListenAddr
}

func main() {
	r := gin.Default()

	// Trust the Nginx reverse proxy running on localhost
	r.SetTrustedProxies([]string{"127.0.0.1"})

	// Middleware to verify if the request was sent from GitHub
	r.Use(validateSecret)

	addr := listenAddr()
	fmt.Println("Starting Deployinator server on " + addr)

	r.POST("/*projectName", handleProjectDeploy)
	if err := r.Run(addr); err != nil {
		log.Fatal(err)
	}
}
