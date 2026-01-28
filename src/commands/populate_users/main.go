package main

import (
	"ambassador/src/database"
	"ambassador/src/models"
	"ambassador/src/utils"
	"github.com/go-faker/faker/v4"
)

func main() {
	database.Connect()

	for i := 0; i < 30; i++ {
		ambassador := models.User{
			FirstName:    faker.FirstName(),
			LastName:     faker.LastName(),
			Email:        faker.Email(),
			IsAmbassador: true,
		}

		utils.SetPassword(&ambassador, "123456")

		database.DB.Create(&ambassador)

	}
}
