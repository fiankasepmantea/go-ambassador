package utils

import (
	"ambassador/src/database"
	"ambassador/src/models"
	"fmt"
	"time"

	"golang.org/x/crypto/bcrypt"
)

func SetPassword(user *models.User, password string) {
	hashedPassword, _ := bcrypt.GenerateFromPassword([]byte(password), 12)
	user.Password = hashedPassword
}

func ComparePassword(user *models.User, password string) error {
	return bcrypt.CompareHashAndPassword(user.Password, []byte(password))
}

func FullNameOrder(order *models.Order) string {
	return order.FirstName + " " + order.LastName
}

func FullNameUser(user *models.User) string {
	return user.FirstName + " " + user.LastName
}

func GetTotal(order *models.Order) float64 {
	var total float64 = 0

	for _, orderItem := range order.OrderItems {
		total += orderItem.Price * float64(orderItem.Quantity)
	}

	return total
}

func GenerateTransactionID(userId uint) string {
	now := time.Now()
	year := now.Format("2006")
	month := now.Format("01")
	day := now.Format("02")

	var count int64

	// Count per user per day
	database.DB.Raw(`
		SELECT COUNT(*)
		FROM orders
		WHERE user_id = ?
		  AND DATE(created_at) = ?
	`, userId, now.Format("2006-01-02")).Scan(&count)

	sequence := count + 1

	return fmt.Sprintf("tx-user-%d-%s-%s-%s-%05d", userId, year, month, day, sequence)
}
