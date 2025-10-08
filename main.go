package main

import (
	"html/template"
	"log"
	"net/http"
	"os"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	"github.com/markbates/goth"
	"github.com/markbates/goth/providers/google"
)

func main() {

	r := gin.Default()
	err := godotenv.Load()
	if err != nil {
		log.Fatal(".env failed to load")
	}

	clientID := os.Getenv("CLIENT_ID")
	clientSecret := os.Getenv("CLIENT_SECRET")
	clientCallbackURL := os.Getenv("CLIENT_CALLBACK_URL")

	if clientID == "" || clientSecret == "" || clientCallbackURL == "" {
		log.Fatal("Environment variables (CLIENT_ID, CLIENT_SECRET, CLIENT_CALLBACK_URL) are required")
	}

	// goth.UseProviders(
	// 	google.New(clientID, clientSecret, clientCallbackURL),
	// )
	goth.UseProviders(
		google.New(clientID, clientSecret, clientCallbackURL),
	)

	r.LoadHTMLGlob("templates/*")

	r.GET("/", home)
	r.GET("/auth/:provider", signInWithProvider)
	r.GET("/auth/:provider/callback", providerCallback)
	r.GET("/success", success)

	r.Run(":9090")
}

func home(c *gin.Context) {
	tmpl, err := template.ParseFiles("templates/index.html")
	if err != nil {
		c.AbortWithStatus(http.StatusInternalServerError)
		return
	}

	err = tmpl.Execute(c.Writer, gin.H{})
	if err != nil {
		c.AbortWithStatus(http.StatusInternalServerError)
		return
	}

}

func signInWithProvider(c *gin.Context)

func providerCallback(c *gin.Context)

func success(c *gin.Context)
