	package main

	import (
		"ambassador/src/database"
		"ambassador/src/models"
		"ambassador/src/utils"
		"context"
		"log"

		"github.com/go-redis/redis/v8"
	)

	func main() {
		database.Connect()
		database.SetupRedis()

		ctx := context.Background()

		var users []models.User
		database.DB.Find(&users, models.User{
			IsAmbassador: true,
		})

		for _, user := range users {
			ambassador := models.Ambassador(user)
			ambassador.CalculateRevenue(database.DB)

			// ZADD Redis
			_, err := database.Cache.ZAdd(ctx, "rankings", &redis.Z{
				Score:  *ambassador.Revenue,
				Member: utils.FullNameUser(&user),
			}).Result()

			if err != nil {
				log.Println("Redis error:", err)
			}
		}
	}
