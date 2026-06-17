package models

import "time"

// Quote represents a quote of wisdom.
type Quote struct {
	ID     int    `json:"id" bson:"id"`
	Text   string `json:"text" bson:"text"`
	Author string `json:"author" bson:"author"`
	Title  string `json:"title" bson:"title"`
}

// Article represents a blog post or insight article.
type Article struct {
	ID       int      `json:"id" bson:"id"`
	Category string   `json:"category" bson:"category"`
	Title    string   `json:"title" bson:"title"`
	Author   string   `json:"author" bson:"author"`
	Date     string   `json:"date" bson:"date"`
	Image    string   `json:"img" bson:"img"`
	Excerpt  string   `json:"excerpt" bson:"excerpt"`
	Content  []string `json:"content" bson:"content"`
}

// Event represents an educational cohort, workshop, or seminar.
type Event struct {
	ID            int      `json:"id" bson:"id"`
	ExternalID    string   `json:"external_id" bson:"external_id"`
	ExternalURL   string   `json:"external_url" bson:"-"`
	Date          string   `json:"date" bson:"date"`
	Month         string   `json:"month" bson:"month"`
	Day           string   `json:"day" bson:"day"`
	Year          string   `json:"year" bson:"year"`
	Title         string   `json:"title" bson:"title"`
	Location      string   `json:"location" bson:"location"`
	Time          string   `json:"time" bson:"time"`
	Image         string   `json:"img" bson:"img"`
	Category      string   `json:"category" bson:"category"`
	Price         string   `json:"price" bson:"price"`
	Cost          string   `json:"cost" bson:"cost"`
	Excerpt       string   `json:"excerpt" bson:"excerpt"`
	Description   string   `json:"desc" bson:"desc"`
	SeatsTotal    int      `json:"seatsTotal" bson:"seatsTotal"`
	SeatsLeft     int      `json:"seatsLeft" bson:"seatsLeft"`
	Attendees     []string `json:"attendees" bson:"attendees"`
	AttendeeCount int      `json:"attendeeCount" bson:"attendeeCount"`
	Highlights    []string `json:"highlights" bson:"highlights"`
}

// Product represents an educational resource or book in the shop.
type Product struct {
	ID          int      `json:"id" bson:"id"`
	Title       string   `json:"title" bson:"title"`
	Price       string   `json:"price" bson:"price"`
	RawPrice    int      `json:"rawPrice" bson:"rawPrice"`
	Image       string   `json:"img" bson:"img"`
	Desc        string   `json:"desc" bson:"desc"`
	Specs       []string `json:"specs" bson:"specs"`
	ExternalURL string   `json:"external_url" bson:"external_url"`
	IsDigital   bool     `json:"is_digital" bson:"is_digital"`
}

// Order represents a payment transaction / purchase order.
type Order struct {
	ID             string    `json:"id" bson:"_id,omitempty"`
	ProductID      int       `json:"product_id" bson:"product_id"`
	Quantity       int       `json:"quantity" bson:"quantity"`
	Email          string    `json:"email" bson:"email"`
	Amount         int       `json:"amount" bson:"amount"` // In kobo
	Status         string    `json:"payment_status" bson:"status"` // "pending", "paid", "failed"
	ShippingStatus string    `json:"shipping_status" bson:"shipping_status"` // "pending", "shipped", "delivered", "n/a"
	Reference      string    `json:"reference" bson:"reference"`
	FirstName      string    `json:"first_name" bson:"first_name"`
	LastName       string    `json:"last_name" bson:"last_name"`
	Phone          string    `json:"phone" bson:"phone"`
	Address        string    `json:"address" bson:"address"`
	City           string    `json:"city" bson:"city"`
	State          string    `json:"state" bson:"state"`
	CreatedAt      time.Time `json:"created_at" bson:"created_at"`
}

// Admin represents an administrator with login rights.
type Admin struct {
	ID           string `json:"id" bson:"_id,omitempty"`
	Username     string `json:"username" bson:"username"`
	PasswordHash string `json:"-" bson:"password_hash"`
}
