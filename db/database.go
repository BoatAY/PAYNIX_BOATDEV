package db

import (
	"fmt"
	"os"

	"github.com/kamva/mgm/v3"
	"go.mongodb.org/mongo-driver/mongo/options"
)

func InitDB() {
	err := mgm.SetDefaultConfig(nil, "test", options.Client().ApplyURI(os.Getenv("DB")))
	if err != nil {
		fmt.Println(err.Error())
		return
	}
	fmt.Println("Connect DB Success !")
}
