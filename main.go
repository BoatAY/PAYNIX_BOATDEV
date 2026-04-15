package main

import (
	"fmt"
	"os"

	db "github.com/IAmJuniorDev/PaymentCenter/db"
	"github.com/IAmJuniorDev/PaymentCenter/initializers"
	"github.com/IAmJuniorDev/PaymentCenter/middleware"
	"github.com/IAmJuniorDev/PaymentCenter/models"
	"github.com/IAmJuniorDev/PaymentCenter/routes"
	"github.com/IAmJuniorDev/PaymentCenter/utils"
	"github.com/fasthttp/router"
	"github.com/valyala/fasthttp"
)

var returnJson = utils.GetReturnJson()

func init() {
	initializers.LoadEnvVariables()
	db.InitDB()
	// db.EnsureUserIndexes()
}

func main() {
	port := os.Getenv("PORT")
	r := router.New()
	//Test ping
	r.GET("/ping", func(ctx *fasthttp.RequestCtx) {
		Json := &models.Json{}
		Json.Complete = true
		Json.Data = map[string]string{"message": "Pong!!!"}
		returnJson(ctx, fasthttp.StatusOK, *Json)
	})
	// Real patch
	routes.RegisterRoutes(r, "/api/v1")
	handler := middleware.CorsMiddleware(
		middleware.LoggerMiddleware(r.Handler),
	)
	fmt.Println("Listen to " + port)
	fasthttp.ListenAndServe(":"+port, handler)
}
