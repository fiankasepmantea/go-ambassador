package handlers

import (
	"ambassador/src/database"
	"ambassador/src/middlewares"
	"ambassador/src/models"
	"ambassador/src/utils"
	"strconv"

	"github.com/go-faker/faker/v4"
	"github.com/gofiber/fiber/v2"
)

// func Link(c *fiber.Ctx) error {
// 	id, _ := strconv.Atoi(c.Params("id"))

// 	var links []models.Link

// 	database.DB.Where("user_id = ?", id).Find(&links)
	
// 	return c.JSON(links)
// }
func Link(c *fiber.Ctx) error {
    id, _ := strconv.Atoi(c.Params("id"))

    var links []models.Link

    database.DB.Where("user_id = ?", id).Find(&links)

    for i := range links {
        var orders []models.Order
        database.DB.Preload("OrderItems").Where("code = ?", links[i].Code).Find(&orders)

        // total revenue
        for j := range orders {
            orders[j].Total = utils.GetTotal(&orders[j])
        }

        links[i].Orders = orders
    }

    return c.JSON(links)
}

type CreateLinkRequest struct {
	Products []int
}

func CreateLink(c *fiber.Ctx) error {
	var request CreateLinkRequest

	if err := c.BodyParser(&request); err != nil {
		return err
	}

	id, _ := middlewares.GetUserId(c)

	link := models.Link{
		UserId: id,
		Code: faker.Username(),
	}

	for _, productId := range request.Products {
		product := models.Product{}
		product.Id = uint(productId)
		link.Products = append(link.Products, product)
	}

	database.DB.Create(&link)

	return c.JSON(link)
}

func Stats(c *fiber.Ctx) error {
	id, _ := middlewares.GetUserId(c)

	var links []models.Link

	database.DB.Find(&links, models.Link{
		UserId: id,
	})

	var result []interface{}

	var orders []models.Order

	for _, link := range links {
		database.DB.Preload("OrderItems").Find(&orders, &models.Order{
			Code: link.Code,
			Complete: true,
		})

		revenue := 0.0

		for _, order := range orders {
			revenue += utils.GetTotal(&order)
		}

		result = append(result, fiber.Map{
			"code": link.Code,
			"count": len(orders),
			"revenue": revenue,
		})
	}

	return c.JSON(result)
}

func GetLink(c *fiber.Ctx) error {
	code := c.Params("code")

	link := models.Link{}
	link.Code = code

	database.DB.Preload("User").Preload("Products").First(&link)

	return c.JSON(link)
}

