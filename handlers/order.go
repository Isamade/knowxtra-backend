package handlers

import (
	"context"
	"encoding/json"
	"net/http"

	"knowxtra-backend/db"
	"knowxtra-backend/models"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo/options"
)

// GetOrders retrieves all purchase orders sorted by CreatedAt descending
func GetOrders(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		WriteJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "Method not allowed"})
		return
	}

	coll := db.DB.Collection("orders")
	opts := options.Find().SetSort(bson.M{"created_at": -1})
	cursor, err := coll.Find(context.Background(), bson.M{}, opts)
	if err != nil {
		WriteJSON(w, http.StatusInternalServerError, map[string]string{"error": "Failed to fetch orders"})
		return
	}
	defer cursor.Close(context.Background())

	orders := []models.Order{}
	if err := cursor.All(context.Background(), &orders); err != nil {
		WriteJSON(w, http.StatusInternalServerError, map[string]string{"error": "Failed to decode orders"})
		return
	}

	WriteJSON(w, http.StatusOK, orders)
}

// UpdateOrderShippingStatus updates the shipping status for a specific order
func UpdateOrderShippingStatus(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPut {
		WriteJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "Method not allowed"})
		return
	}

	id := r.PathValue("id")
	if id == "" {
		WriteJSON(w, http.StatusBadRequest, map[string]string{"error": "Missing order ID"})
		return
	}

	var body struct {
		ShippingStatus string `json:"shipping_status"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		WriteJSON(w, http.StatusBadRequest, map[string]string{"error": "Invalid request body"})
		return
	}

	// Validate status
	valid := false
	for _, s := range []string{"pending", "shipped", "delivered", "n/a"} {
		if body.ShippingStatus == s {
			valid = true
			break
		}
	}
	if !valid {
		WriteJSON(w, http.StatusBadRequest, map[string]string{"error": "Invalid shipping status value"})
		return
	}

	coll := db.DB.Collection("orders")
	res, err := coll.UpdateOne(
		context.Background(),
		bson.M{"_id": id},
		bson.M{"$set": bson.M{"shipping_status": body.ShippingStatus}},
	)
	if err != nil {
		WriteJSON(w, http.StatusInternalServerError, map[string]string{"error": "Failed to update order shipping status"})
		return
	}

	if res.MatchedCount == 0 {
		WriteJSON(w, http.StatusNotFound, map[string]string{"error": "Order not found"})
		return
	}

	WriteJSON(w, http.StatusOK, map[string]string{"status": "success", "message": "Order shipping status updated"})
}

// UpdateOrderPaymentStatus updates the payment status for a specific order
func UpdateOrderPaymentStatus(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPut {
		WriteJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "Method not allowed"})
		return
	}

	id := r.PathValue("id")
	if id == "" {
		WriteJSON(w, http.StatusBadRequest, map[string]string{"error": "Missing order ID"})
		return
	}

	var body struct {
		PaymentStatus string `json:"payment_status"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		WriteJSON(w, http.StatusBadRequest, map[string]string{"error": "Invalid request body"})
		return
	}

	// Validate status
	valid := false
	for _, s := range []string{"pending", "paid", "failed"} {
		if body.PaymentStatus == s {
			valid = true
			break
		}
	}
	if !valid {
		WriteJSON(w, http.StatusBadRequest, map[string]string{"error": "Invalid payment status value"})
		return
	}

	coll := db.DB.Collection("orders")
	res, err := coll.UpdateOne(
		context.Background(),
		bson.M{"_id": id},
		bson.M{"$set": bson.M{"status": body.PaymentStatus}},
	)
	if err != nil {
		WriteJSON(w, http.StatusInternalServerError, map[string]string{"error": "Failed to update order payment status"})
		return
	}

	if res.MatchedCount == 0 {
		WriteJSON(w, http.StatusNotFound, map[string]string{"error": "Order not found"})
		return
	}

	WriteJSON(w, http.StatusOK, map[string]string{"status": "success", "message": "Order payment status updated"})
}
