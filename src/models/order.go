package models



type Order struct {
	Model
	TransactionId string `json:"transaction_id" gorm:"not null;default:''"`
	UserId          uint        `json:"user_id"`
	Code            string      `json:"code" gorm:"size:50;index"`
	AmbassadorEmail string      `json:"ambassador_email"`
	FirstName       string      `json:"first_name" gorm:"-"`
	LastName        string      `json:"last_name" gorm:"-"`
	Name            string      `json:"name"`
	Email           string      `json:"email"`
	Address         string      `json:"address" gorm:"null"`
	City            string      `json:"city" gorm:"null"`
	Country         string      `json:"country" gorm:"null"`
	Zip             string      `json:"zip" gorm:"null"`
	Complete        bool        `json:"complete" gorm:"default:false"`
	OrderItems      []OrderItem `json:"order_items" gorm:"foreignKey:OrderId"`
	Total           float64     `json:"total" gorm:"-"`
	User            User        `json:"user" gorm:"foreignKey:UserId"`
}

type OrderItem struct {
	Model
	OrderId           uint    `json:"order_id"`
	ProductTitle      string  `json:"product_title"`
	Price             float64 `json:"price"`
	Quantity          uint    `json:"quantity"`
	AdminRevenue      float64 `json:"admin_revenue"`
	AmbassadorRevenue float64 `json:"ambassador_revenue"`
}

func (o *Order) FullName() string {
	return o.FirstName + " " + o.LastName
}

func (o *Order) GetTotal() float64 {
	var total float64
	for _, item := range o.OrderItems {
		total += item.Price * float64(item.Quantity)
	}
	return total
}