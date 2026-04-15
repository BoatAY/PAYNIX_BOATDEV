package routes

import (
	"github.com/IAmJuniorDev/PaymentCenter/controllers"
	"github.com/fasthttp/router"
)

func PaymentCenterRoutes(r *router.Router, prefix string) {
	// r.POST(prefix+"/refresh-token", controllers.RefreshJWTToken)
	// r.POST(prefix+"/login", controllers.Login)
	// verify := r.Group(prefix + "/verify")
	// verify.GET("/authorize", controllers.VerifyToken)
	// verify.GET("/ascca, controllers.VerifyToken)

	// super := r.Group(prefix + "/super")
	// super.POST("/encrypt", controllers.EncryptSuper)
	// super.POST("/decrypt", controllers.DecryptSuper)

	// main := r.Group(prefix + "/main")
	// main.POST("/encrypt", controllers.EncryptSuper)
	// main.POST("/decrypt", controllers.DecryptMain)
	r.POST(prefix+"/create", controllers.CreateUser)
	r.GET(prefix+"/gets", controllers.GetUsers)
	r.GET(prefix+"/get/{id}", controllers.GetUserByID)
	r.PUT(prefix+"/update/{id}", controllers.UpdateUser)
	r.POST(prefix+"/delete/{id}", controllers.DeleteUser)
}
