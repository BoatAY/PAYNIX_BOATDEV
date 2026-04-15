package utils

import (
	"encoding/json"

	models "github.com/IAmJuniorDev/PaymentCenter/models"
	"github.com/valyala/fasthttp"
)

func ReturnJson(ctx *fasthttp.RequestCtx, status int, data models.Json) {
	ctx.SetStatusCode(status)
	ctx.SetContentType("application/json")
	jsonData, _ := json.Marshal(data)
	ctx.SetBody(jsonData)
}

func GetReturnJson() func(ctx *fasthttp.RequestCtx, status int, data models.Json) {
	return ReturnJson
}
