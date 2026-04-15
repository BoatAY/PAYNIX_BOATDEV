package controllers

import (
	"encoding/json"
	"time"

	models "github.com/IAmJuniorDev/PaymentCenter/models"
	"github.com/IAmJuniorDev/PaymentCenter/utils"
	"github.com/go-playground/validator/v10"
	"github.com/kamva/mgm/v3"
	"github.com/valyala/fasthttp"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

var validate = validator.New()
var returnJson = utils.GetReturnJson()

type Users struct {
	ID        string    `json:"_id"`
	CreatedAt time.Time `json:"created_at"`
	Username  string    `json:"username"`
	Email     string    `json:"email"`
	Password  string    `json:"password"`
}

type Tokens struct {
	Token string `json:"token"`
}

type LoginUser struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

type TokenKey struct {
	ID                primitive.ObjectID `json:"id"`
	MainToken         string             `json:"main_token"`
	RefreshToken      string             `json:"refresh_token"`
	GroupName         []string           `json:"group_name"`
	ParentPermissions []string           `json:"parent_permissions"`
	ChildPermissions  []string           `json:"child_permissions"`
}

type ApiReturn struct {
	MainToken string `json:"main_token"`
	UserID    string `json:"user_id"`
}

type AggregatedPermission struct {
	GroupName         []string `json:"group_name"`
	ParentPermissions []string `json:"parent_permissions"`
	ChildPermissions  []string `json:"child_permissions"`
	Actions           []string `json:"actions"`
}

type TokenEncrypt struct {
	ID      primitive.ObjectID   `json:"id"`
	GroupID []primitive.ObjectID `json:"group_id"`
	Exp     float64              `json:"exp"`
}

type TokenDecrypt struct {
	ID    primitive.ObjectID `json:"id"`
	Exp   float64            `json:"exp"`
	Token string             `json:"token"`
}

func CreateUser(ctx *fasthttp.RequestCtx) {
	Json := &models.Json{Complete: false}
	user := &models.User{}

	if err := json.Unmarshal(ctx.PostBody(), user); err != nil {
		Json.Data = map[string]string{"message": "invalid JSON"}
		returnJson(ctx, fasthttp.StatusBadRequest, *Json)
		return
	}
	userColl := mgm.Coll(user)
	err := userColl.Create(user)
	if err != nil {
		Json.Data = map[string]string{"message": err.Error()}
		returnJson(ctx, fasthttp.StatusInternalServerError, *Json)
		return
	}
	Json.Complete = true
	Json.Data = user
	returnJson(ctx, fasthttp.StatusCreated, *Json)
}

func GetUsers(ctx *fasthttp.RequestCtx) {
	Json := &models.Json{Complete: false}
	users := []models.User{}
	if err := mgm.Coll(&models.User{}).SimpleFind(&users, bson.M{}); err != nil {
		Json.Data = map[string]string{"message": err.Error()}
		returnJson(ctx, fasthttp.StatusInternalServerError, *Json)
		return
	}
	Json.Complete = true
	Json.Data = users
	returnJson(ctx, fasthttp.StatusOK, *Json)
}

func GetUserByID(ctx *fasthttp.RequestCtx) {
	Json := &models.Json{Complete: false}
	id := ctx.UserValue("id").(string)
	objID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		Json.Data = map[string]string{"message": "invalid id"}
		returnJson(ctx, fasthttp.StatusBadRequest, *Json)
		return
	}
	user := &models.User{}
	userColl := mgm.Coll(user)
	err = userColl.FindByID(objID, user)
	if err != nil {
		Json.Data = map[string]string{"message": "user not found"}
		returnJson(ctx, fasthttp.StatusNotFound, *Json)
		return
	}
	Json.Complete = true
	Json.Data = user
	returnJson(ctx, fasthttp.StatusOK, *Json)
}

func UpdateUser(ctx *fasthttp.RequestCtx) {
	Json := &models.Json{Complete: false}
	id := ctx.UserValue("id").(string)
	objID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		Json.Data = map[string]string{"message": "invalid id"}
		returnJson(ctx, fasthttp.StatusBadRequest, *Json)
		return
	}
	user := &models.User{}
	userColl := mgm.Coll(user)
	err = userColl.FindByID(objID, user)
	if err != nil {
		Json.Data = map[string]string{"message": "user not found"}
		returnJson(ctx, fasthttp.StatusNotFound, *Json)
		return
	}
	updateData := &models.User{}
	err = json.Unmarshal(ctx.PostBody(), updateData)
	if err != nil {
		Json.Data = map[string]string{"message": "invalid JSON"}
		returnJson(ctx, fasthttp.StatusBadRequest, *Json)
		return
	}
	user.Username = updateData.Username
	user.Email = updateData.Email
	user.Password = updateData.Password
	user.GroupID = updateData.GroupID
	user.Token = updateData.Token
	err = mgm.Coll(user).Update(user)
	if err != nil {
		Json.Data = map[string]string{"message": err.Error()}
		returnJson(ctx, fasthttp.StatusInternalServerError, *Json)
		return
	}
	Json.Complete = true
	Json.Data = user
	returnJson(ctx, fasthttp.StatusOK, *Json)
}

func DeleteUser(ctx *fasthttp.RequestCtx) {
	Json := &models.Json{Complete: false}
	id := ctx.UserValue("id").(string)
	objID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		Json.Data = map[string]string{"message": "invalid id"}
		returnJson(ctx, fasthttp.StatusBadRequest, *Json)
		return
	}
	user := &models.User{}
	userColl := mgm.Coll(user)
	err = userColl.FindByID(objID, user)
	if err != nil {
		Json.Data = map[string]string{"message": "user not found"}
		returnJson(ctx, fasthttp.StatusNotFound, *Json)
		return
	}
	err = userColl.Delete(user)
	if err != nil {
		Json.Data = map[string]string{"message": err.Error()}
		returnJson(ctx, fasthttp.StatusInternalServerError, *Json)
		return
	}
	Json.Complete = true
	Json.Data = map[string]string{"message": "user deleted"}
	returnJson(ctx, fasthttp.StatusOK, *Json)
}
