package models

import (
	"github.com/kamva/mgm/v3"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

// Movie Model
type User struct {
	mgm.DefaultModel `bson:",inline"`
	Username         string               `bson:"username" json:"username" validate:"required,min=3"`
	Email            string               `bson:"email" json:"email" validate:"required,email"`
	Password         string               `bson:"password" json:"password"`
	GroupID          []primitive.ObjectID `bson:"group_id,omitempty" json:"group_id,omitempty"`
	Token            string               `bson:"token" json:"token"`
}
