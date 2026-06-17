package handlers

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"time"

	"knowxtra-backend/db"
	"knowxtra-backend/models"

	"github.com/google/uuid"
	"go.mongodb.org/mongo-driver/bson"
)

type InitializeRequest struct {
	ProductID   int    `json:"product_id"`
	Quantity    int    `json:"quantity"`
	Email       string `json:"email"`
	FirstName   string `json:"first_name"`
	LastName    string `json:"last_name"`
	Phone       string `json:"phone"`
	Address     string `json:"address"`
	City        string `json:"city"`
	State       string `json:"state"`
	CallbackURL string `json:"callback_url"`
}

type PaystackInitializePayload struct {
	Email       string `json:"email"`
	Amount      int    `json:"amount"` // in kobo
	Reference   string `json:"reference"`
	CallbackURL string `json:"callback_url,omitempty"`
}

type PaystackResponse struct {
	Status  bool   `json:"status"`
	Message string `json:"message"`
	Data    struct {
		AuthorizationURL string `json:"authorization_url"`
		AccessCode       string `json:"access_code"`
		Reference        string `json:"reference"`
	} `json:"data"`
}

type VerifyRequest struct {
	Reference string `json:"reference"`
}

type PaystackVerifyResponse struct {
	Status  bool   `json:"status"`
	Message string `json:"message"`
	Data    struct {
		Status    string `json:"status"` // "success" if paid
		Reference string `json:"reference"`
		Amount    int    `json:"amount"`
	} `json:"data"`
}

func InitializePayment(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		WriteJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "Method not allowed"})
		return
	}

	var req InitializeRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		WriteJSON(w, http.StatusBadRequest, map[string]string{"error": "Invalid request payload"})
		return
	}

	if req.Email == "" || req.ProductID <= 0 || req.Quantity <= 0 {
		WriteJSON(w, http.StatusBadRequest, map[string]string{"error": "Missing required fields (email, product_id, quantity)"})
		return
	}

	// Fetch product to verify and compute price
	prodColl := db.DB.Collection("products")
	var product models.Product
	err := prodColl.FindOne(context.Background(), bson.M{"id": req.ProductID}).Decode(&product)
	if err != nil {
		WriteJSON(w, http.StatusNotFound, map[string]string{"error": "Product not found"})
		return
	}

	// Compute amount:
	// - Physical: (RawPrice * Quantity) + 2500 (flat shipping) + 200 (gateway fee)
	// - Digital: (RawPrice * Quantity) + 200 (gateway fee)
	totalNGN := product.RawPrice * req.Quantity
	if !product.IsDigital {
		totalNGN += 2500 // flat shipping
	}
	totalNGN += 200 // gateway charge

	// Paystack expects amount in KOBO (1 NGN = 100 kobo)
	amountInKobo := totalNGN * 100

	reference := fmt.Sprintf("kx-%s", uuid.New().String()[:12])

	shippingStatus := "pending"
	if product.IsDigital {
		shippingStatus = "n/a"
	}

	// Create Pending Order in MongoDB
	order := models.Order{
		ID:             uuid.New().String(),
		ProductID:      req.ProductID,
		Quantity:       req.Quantity,
		Email:          req.Email,
		Amount:         amountInKobo,
		Status:         "pending",
		ShippingStatus: shippingStatus,
		Reference:      reference,
		FirstName:      req.FirstName,
		LastName:       req.LastName,
		Phone:          req.Phone,
		Address:        req.Address,
		City:           req.City,
		State:          req.State,
		CreatedAt:      time.Now(),
	}

	orderColl := db.DB.Collection("orders")
	_, err = orderColl.InsertOne(context.Background(), order)
	if err != nil {
		WriteJSON(w, http.StatusInternalServerError, map[string]string{"error": "Failed to create order record"})
		return
	}

	// Initialize transaction with Paystack
	paystackSecret := os.Getenv("PAYSTACK_SECRET_KEY")
	if paystackSecret == "" {
		// Fallback/Warning (e.g. sandbox test key for testing)
		paystackSecret = "sk_test_placeholder"
	}

	paystackPayload := PaystackInitializePayload{
		Email:       req.Email,
		Amount:      amountInKobo,
		Reference:   reference,
		CallbackURL: req.CallbackURL,
	}

	payloadBytes, _ := json.Marshal(paystackPayload)
	client := &http.Client{Timeout: 10 * time.Second}
	paystackReq, err := http.NewRequest("POST", "https://api.paystack.co/transaction/initialize", bytes.NewBuffer(payloadBytes))
	if err != nil {
		WriteJSON(w, http.StatusInternalServerError, map[string]string{"error": "Failed to create payment request"})
		return
	}

	paystackReq.Header.Set("Authorization", "Bearer "+paystackSecret)
	paystackReq.Header.Set("Content-Type", "application/json")

	resp, err := client.Do(paystackReq)
	if err != nil {
		WriteJSON(w, http.StatusInternalServerError, map[string]string{"error": "Failed to connect to payment processor"})
		return
	}
	defer resp.Body.Close()

	respBody, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != http.StatusOK {
		WriteJSON(w, http.StatusBadGateway, map[string]interface{}{
			"error":   "Payment processor error",
			"details": string(respBody),
		})
		return
	}

	var paystackResp PaystackResponse
	if err := json.Unmarshal(respBody, &paystackResp); err != nil {
		WriteJSON(w, http.StatusInternalServerError, map[string]string{"error": "Failed to parse payment processor response"})
		return
	}

	WriteJSON(w, http.StatusOK, map[string]string{
		"authorization_url": paystackResp.Data.AuthorizationURL,
		"reference":         reference,
	})
}

func VerifyPayment(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		WriteJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "Method not allowed"})
		return
	}

	var req VerifyRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		WriteJSON(w, http.StatusBadRequest, map[string]string{"error": "Invalid request payload"})
		return
	}

	if req.Reference == "" {
		WriteJSON(w, http.StatusBadRequest, map[string]string{"error": "Missing reference"})
		return
	}

	// Verify reference with Paystack
	paystackSecret := os.Getenv("PAYSTACK_SECRET_KEY")
	if paystackSecret == "" {
		paystackSecret = "sk_test_placeholder"
	}

	client := &http.Client{Timeout: 10 * time.Second}
	verifyURL := fmt.Sprintf("https://api.paystack.co/transaction/verify/%s", req.Reference)
	paystackReq, err := http.NewRequest("GET", verifyURL, nil)
	if err != nil {
		WriteJSON(w, http.StatusInternalServerError, map[string]string{"error": "Failed to create verification request"})
		return
	}

	paystackReq.Header.Set("Authorization", "Bearer "+paystackSecret)

	resp, err := client.Do(paystackReq)
	if err != nil {
		WriteJSON(w, http.StatusInternalServerError, map[string]string{"error": "Failed to connect to verification processor"})
		return
	}
	defer resp.Body.Close()

	respBody, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != http.StatusOK {
		WriteJSON(w, http.StatusBadGateway, map[string]interface{}{
			"error":   "Verification processor error",
			"details": string(respBody),
		})
		return
	}

	var paystackResp PaystackVerifyResponse
	if err := json.Unmarshal(respBody, &paystackResp); err != nil {
		WriteJSON(w, http.StatusInternalServerError, map[string]string{"error": "Failed to parse verification response"})
		return
	}

	orderColl := db.DB.Collection("orders")

	if paystackResp.Data.Status == "success" {
		// Update Order Status to "paid"
		_, err = orderColl.UpdateOne(
			context.Background(),
			bson.M{"reference": req.Reference},
			bson.M{"$set": bson.M{"status": "paid"}},
		)
		if err != nil {
			WriteJSON(w, http.StatusInternalServerError, map[string]string{"error": "Failed to update order status"})
			return
		}
		WriteJSON(w, http.StatusOK, map[string]string{"status": "paid", "message": "Payment verified successfully"})
	} else {
		// Update Order Status to "failed"
		_, err = orderColl.UpdateOne(
			context.Background(),
			bson.M{"reference": req.Reference},
			bson.M{"$set": bson.M{"status": "failed"}},
		)
		WriteJSON(w, http.StatusOK, map[string]string{"status": paystackResp.Data.Status, "message": "Payment verification failed or pending"})
	}
}
