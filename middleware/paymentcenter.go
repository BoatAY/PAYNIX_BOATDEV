package middleware

import (
	"log"
	"time"

	"github.com/valyala/fasthttp"
)

func CorsMiddleware(next fasthttp.RequestHandler) fasthttp.RequestHandler {
	return func(ctx *fasthttp.RequestCtx) {
		ctx.Response.Header.Set("Access-Control-Allow-Origin", "http://localhost:3000") // Allow frontend
		ctx.Response.Header.Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		ctx.Response.Header.Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
		ctx.Response.Header.Set("Access-Control-Allow-Credentials", "true")
		if string(ctx.Method()) == "OPTIONS" {
			ctx.SetStatusCode(fasthttp.StatusOK)
			return
		}
		next(ctx)
	}
}

func LoggerMiddleware(next fasthttp.RequestHandler) fasthttp.RequestHandler {
	return func(ctx *fasthttp.RequestCtx) {
		start := time.Now()
		next(ctx)
		duration := time.Since(start)
		log.Printf("METHOD: %s | PATH: %s | STATUS: %d | DURATION: %s",
			string(ctx.Method()), ctx.Path(), ctx.Response.StatusCode(), duration)
	}
}

// func VerifyToken(ctx *fasthttp.RequestCtx) (*jwt.MapClaims, int, error) {
// 	auth := string(ctx.Request.Header.Peek("Authorization"))
// 	if auth == "" {
// 		return nil, fasthttp.StatusUnauthorized, fmt.Errorf("missing Authorization header")
// 	}
// 	tokenParts := strings.Split(auth, " ")
// 	if len(tokenParts) != 2 {
// 		return nil, fasthttp.StatusForbidden, fmt.Errorf("invalid token format")
// 	}
// 	tokenString := tokenParts[1]
// 	claims := jwt.MapClaims{}
// 	token, err := jwt.ParseWithClaims(tokenString, claims, func(token *jwt.Token) (interface{}, error) {
// 		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
// 			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
// 		}
// 		return []byte(os.Getenv("JWT_SECRET")), nil
// 	})
// 	if err != nil || !token.Valid {
// 		return nil, fasthttp.StatusForbidden, fmt.Errorf("invalid token")
// 	}
// 	exp, ok := claims["exp"].(float64)
// 	if !ok {
// 		return nil, fasthttp.StatusForbidden, fmt.Errorf("invalid exp in token")
// 	}
// 	if time.Now().After(time.Unix(int64(exp), 0)) {
// 		return nil, fasthttp.StatusForbidden, fmt.Errorf("token expired")
// 	}
// 	return &claims, fasthttp.StatusOK, nil
// }
