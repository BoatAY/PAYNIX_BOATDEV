package routes

import (
	"github.com/IAmJuniorDev/PaymentCenter/controllers"
	"github.com/fasthttp/router"
)

func XenditRoutes(r *router.Router, prefix string) {
	paymentRequest := r.Group(prefix + "/patment-request")
	paymentRequest.POST("/pending", controllers.PaymentRequestPending)
	paymentRequest.POST("/success", controllers.PaymentRequestSuccess)

}
