package routes

import (
	"ambassador/src/handlers"
	"ambassador/src/middlewares"

	"github.com/gofiber/fiber/v2"
)

func Setup(app *fiber.App) {
	api := app.Group("api")
	// admin
	admin := api.Group("admin")
	admin.Post("register", handlers.Register)
	admin.Post("login", handlers.Login)

	adminAuthenticated := admin.Use(middlewares.IsAuthenticated)
	adminAuthenticated.Get("usercookie", handlers.UserCookie)
	adminAuthenticated.Post("logout", handlers.Logout)
	adminAuthenticated.Put("users/info", handlers.UpdateInfo)
	adminAuthenticated.Put("users/password", handlers.UpdatePassword)
	adminAuthenticated.Get("ambassador", handlers.Ambassador)

	// product crud
	adminAuthenticated.Get("products", handlers.Products)
	adminAuthenticated.Post("products", handlers.CreateProducts)
	adminAuthenticated.Get("products/:id", handlers.GetProduct)
	adminAuthenticated.Put("products/:id", handlers.UpdateProduct)
	adminAuthenticated.Delete("products/:id", handlers.DeleteProduct)
	adminAuthenticated.Get("users/:id/links", handlers.Link)
	// orders
	adminAuthenticated.Get("orders", handlers.Orders)

	// ambassador
	ambassador := api.Group("ambassador")
	ambassador.Post("register", handlers.Register)
	ambassador.Post("login", handlers.Login)
	ambassador.Get("products/frontend", handlers.ProductSFrontend)
	ambassador.Get("products/backend", handlers.ProductSBackend)

	ambassadorAuthenticated := ambassador.Use(middlewares.IsAuthenticated)
	ambassadorAuthenticated.Get("usercookie", handlers.UserCookie)
	ambassadorAuthenticated.Post("logout", handlers.Logout)
	ambassadorAuthenticated.Put("users/info", handlers.UpdateInfo)
	ambassadorAuthenticated.Put("users/password", handlers.UpdatePassword)
	ambassadorAuthenticated.Post("links", handlers.CreateLink)
	ambassadorAuthenticated.Get("stats", handlers.Stats)
	ambassadorAuthenticated.Get("rankings", handlers.Rankings)

	checkout := api.Group("checkout")
	checkout.Get("links/:code", handlers.GetLink)
	checkout.Post("orders", handlers.CreateOrder)
	checkout.Post("orders/confirm", handlers.CompleteOrder)

}
