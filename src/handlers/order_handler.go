package handlers

import (
	"ambassador/src/database"
	"ambassador/src/models"
	"ambassador/src/utils"
	"context"
	"fmt"
	"log"
	"net/smtp"

	"github.com/gofiber/fiber/v2"
	// "github.com/stripe/stripe-go/v83"
)

func Orders(c *fiber.Ctx) error {
	var orders []models.Order

	database.DB.Preload("User").Preload("OrderItems").Order("id DESC").Find(&orders)

	for i := range orders {
		// orders[i].Name = utils.FullNameOrder(&orders[i])
		// orders[i].Total = utils.GetTotal(&orders[i])
		// orders[i].Name = orders[i].FullName()
		// orders[i].Total = orders[i].GetTotal()
		orders[i].Name = orders[i].User.FirstName + " " + orders[i].User.LastName
		
		var total float64

		for _, item := range orders[i].OrderItems {
			total += item.Price * float64(item.Quantity)
		}
		orders[i].Total = total
	}

	return c.JSON(orders)
}

type CreateOrderRequest struct {
	Code      string
	FirstName string
	LastName  string
	Email     string
	Address   string
	Country   string
	City      string
	Zip       string
	Products  []map[string]int
}

func CreateOrder(c *fiber.Ctx) error {
	var request CreateOrderRequest

	if err := c.BodyParser(&request); err != nil {
		return err
	}

	link := models.Link{}

	database.DB.Preload("User").Where("code = ?", request.Code).First(&link)

	if link.Id == 0 {
		c.Status(fiber.StatusBadRequest)
		return c.JSON(fiber.Map{
			"message": "invalid link",
		})
	}

	order := models.Order{
		Code:            link.Code,
		UserId:          link.UserId,
		AmbassadorEmail: link.User.Email,
		FirstName:       request.FirstName,
		LastName:        request.LastName,
		Email:           request.Email,
		Address:         request.Address,
		City:            request.City,
		Country:         request.Country,
		Zip:             request.Zip,
		TransactionId:   utils.GenerateTransactionID(link.UserId),
	}

	tx := database.DB.Begin()

	if err := tx.Create(&order).Error; err != nil {
		tx.Rollback()
		c.Status(fiber.StatusBadRequest)
		return c.JSON(fiber.Map{
			"message": err.Error(),
		})
	}

	// var lineItems []*stripe.CheckoutSessionLineItemParams

	for _, requestProduct := range request.Products {
		product := models.Product{}
		product.Id = uint(requestProduct["product_id"])
		database.DB.First(&product)

		total := product.Price * float64(requestProduct["quantity"])

		item := models.OrderItem{
			OrderId:           order.Id,
			ProductTitle:      product.Title,
			Price:             product.Price,
			Quantity:          uint(requestProduct["quantity"]),
			AmbassadorRevenue: 0.1 * total,
			AdminRevenue:      0.9 * total,
		}

		if err := tx.Create(&item).Error; err != nil {
			tx.Rollback()
			c.Status(fiber.StatusBadRequest)
			return c.JSON(fiber.Map{
				"message": err.Error(),
			})
		}

		// lineItems = append(lineItems, &stripe.CheckoutSessionLineItemParams{
		// 	Name:        stripe.String(product.Title),
		// 	Description: stripe.String(product.Description),
		// 	Images:      []*string{stripe.String(product.Image)},
		// 	Amount:      stripe.Int64(100 * int64(product.Price)),
		// 	Currency:    stripe.String("usd"),
		// 	Quantity:    stripe.Int64(int64(requestProduct["quantity"])),
		// })
	}

	// stripe.Key = "asal"

	// params := stripe.CheckoutSessionParams{
	// 	SuccessURL:         stripe.String("http://localhost:5000/success?source={CHECKOUT_SESSION_ID}"),
	// 	CancelURL:          stripe.String("http://localhost:5000/error"),
	// 	PaymentMethodTypes: stripe.StringSlice([]string{"card"}),
	// 	LineItems:          lineItems,
	// }

	// source, err := session.New(&params)
	// if err != nil {
	// 	tx.Rollback() // Batalkan transaksi database
	// 	c.Status(fiber.StatusBadRequest)
	// 	return c.JSON(fiber.Map{
	// 		"message": err.Error(),
	// 	})
	// }

	// order.TransactionId = source.ID

	// if err := tx.Save(&order).Error; err != nil {
	// 	tx.Rollback()
	// 	c.Status(fiber.StatusBadRequest)
	// 	return c.JSON(fiber.Map{
	// 		"message": err.Error(),
	// 	})
	// }

	tx.Commit()

	return c.JSON(order)
}

// func CompleteOrder(c *fiber.Ctx) error {
// 	var data map[string]string

// 	if err := c.BodyParser(&data); err != nil {
// 		log.Printf("Body parse error: %v", err)
//         return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
//             "message": "Invalid JSON",
//         })
// 	}

// 	source := data["source"]
//     if source == "" {
//         return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
//             "message": "source is required",
//         })
//     }

//     log.Printf("Looking for order with transaction_id: %s", source)

// 	order := models.Order{}

// 	database.DB.Preload("OrderItems").First(&order, models.Order{
// 		TransactionId: data["source"],
// 	})

// 	if order.Id == 0 {
// 		c.Status(fiber.StatusNotFound)
// 		return c.JSON(fiber.Map{
// 			"message": "Order not found",
// 		})
// 	}

// 	order.Complete = true
// 	database.DB.Save(&order)

// 	go func(order models.Order) {
// 		ambassadorRevenue := 0.0
// 		adminRevenue := 0.0

// 		for _, item := range order.OrderItems {
// 			ambassadorRevenue += item.AmbassadorRevenue
// 			adminRevenue += item.AdminRevenue
// 		}

// 		user := models.User{}
// 		user.Id = order.UserId

// 		database.DB.First(&user)

// 		database.Cache.ZIncrBy(context.Background(), "rangkings", ambassadorRevenue, utils.FullNameUser(&user))

// 		ambassadorMessage := []byte(fmt.Sprintf(
// 			"You earned $%f from the link #%s",
// 			ambassadorRevenue,
// 			order.Code,
// 		))

// 		smtp.SendMail(
// 			"host.docker.internal:1025",
// 			nil,
// 			"no-reply@email.com",
// 			[]string{order.AmbassadorEmail},
// 			ambassadorMessage,
// 		)

// 		adminMessage := []byte(fmt.Sprintf(
// 			"Order #%d with a total of $%f has been completed",
// 			order.Id,
// 			adminRevenue,
// 		))

// 		smtp.SendMail(
// 			"host.docker.internal:1025",
// 			nil,
// 			"no-reply@email.com",
// 			[]string{"admin@admin.com"},
// 			adminMessage,
// 		)
// 	}(order)

// 	// return c.JSON(fiber.Map{
// 	// 	"message": "success",
// 	// })
// 	return c.JSON(order)
// }

func CompleteOrder(c *fiber.Ctx) error {
	var data map[string]string

	if err := c.BodyParser(&data); err != nil {
		log.Printf("Body parse error: %v", err)
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"message": "Invalid JSON",
		})
	}

	source := data["source"]
	if source == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"message": "source is required",
		})
	}

	log.Printf("Looking for order with transaction_id: '%s'", source)

	var order models.Order
	if err := database.DB.Preload("OrderItems").Where("transaction_id = ?", source).First(&order).Error; err != nil {
		log.Printf("Order not found with transaction_id '%s': %v", source, err)
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"message": "Order not found",
		})
	}

	if order.Complete {
		log.Printf("Order %d is already completed", order.Id)
		return c.JSON(fiber.Map{
			"message": "Order already completed",
			"order":   order,
		})
	}

	order.Complete = true
	if err := database.DB.Save(&order).Error; err != nil {
		log.Printf("Failed to update order %d: %v", order.Id, err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"message": "Failed to update order",
		})
	}

	log.Printf("✅ Order %d marked as complete", order.Id)

	go func(order models.Order) {
		defer func() {
			if r := recover(); r != nil {
				log.Printf("Recovered in goroutine: %v", r)
			}
		}()

		ambassadorRevenue := 0.0
		adminRevenue := 0.0

		for _, item := range order.OrderItems {
			ambassadorRevenue += item.AmbassadorRevenue
			adminRevenue += item.AdminRevenue
		}

		var user models.User
		if err := database.DB.First(&user, order.UserId).Error; err != nil {
			log.Printf("User %d not found for order %d", order.UserId, order.Id)
			return
		}

		if err := database.Cache.ZIncrBy(context.Background(), "rangkings", ambassadorRevenue, utils.FullNameUser(&user)).Err(); err != nil {
			log.Printf("Failed to update ranking for user %s: %v", user.Email, err)
		}

		ambassadorMessage := fmt.Sprintf(
			"You earned $%.2f from the link #%s",
			ambassadorRevenue,
			order.Code,
		)
		if err := smtp.SendMail(
			"host.docker.internal:1025",
			nil,
			"no-reply@email.com",
			[]string{order.AmbassadorEmail},
			[]byte(ambassadorMessage),
		); err != nil {
			log.Printf("Failed to send email to ambassador %s: %v", order.AmbassadorEmail, err)
		}

		adminMessage := fmt.Sprintf(
			"Order #%d with a total of $%.2f has been completed",
			order.Id,
			adminRevenue,
		)
		if err := smtp.SendMail(
			"host.docker.internal:1025",
			nil,
			"no-reply@email.com",
			[]string{"admin@admin.com"},
			[]byte(adminMessage),
		); err != nil {
			log.Printf("Failed to send email to admin: %v", err)
		}
	}(order)

	return c.JSON(order)
}
