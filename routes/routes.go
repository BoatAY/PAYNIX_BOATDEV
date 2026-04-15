package routes

import (
	"github.com/fasthttp/router"
)

func RegisterRoutes(r *router.Router, prefix string) {
	PaymentCenterRoutes(r, prefix+"/payment-center")
	XenditRoutes(r, prefix+"/xendit")
}
