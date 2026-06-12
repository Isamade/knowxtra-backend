package handlers

import (
	"context"
	"encoding/json"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	"knowxtra-backend/db"
	"knowxtra-backend/gcs"
	"knowxtra-backend/middleware"
	"knowxtra-backend/models"

	"github.com/golang-jwt/jwt/v5"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo/options"
	"golang.org/x/crypto/bcrypt"
)

// WriteJSON sends a JSON response with status code
func WriteJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(data)
}

// getNextID helper to generate auto-incrementing integer IDs
func getNextID(collectionName string) int {
	coll := db.DB.Collection(collectionName)
	opts := options.FindOne().SetSort(bson.M{"id": -1})
	var result bson.M
	err := coll.FindOne(context.Background(), bson.M{}, opts).Decode(&result)
	if err != nil {
		return 1
	}
	if idVal, ok := result["id"]; ok {
		switch v := idVal.(type) {
		case int32:
			return int(v) + 1
		case int64:
			return int(v) + 1
		case int:
			return v + 1
		case float64:
			return int(v) + 1
		}
	}
	return 1
}

// --- Auth Handler ---

// LoginAdmin authenticates the admin and returns a JWT token
func LoginAdmin(w http.ResponseWriter, r *http.Request) {
	var creds struct {
		Username string `json:"username"`
		Password string `json:"password"`
	}
	if err := json.NewDecoder(r.Body).Decode(&creds); err != nil {
		WriteJSON(w, http.StatusBadRequest, map[string]string{"error": "Invalid request body"})
		return
	}

	coll := db.DB.Collection("admins")
	var admin models.Admin
	err := coll.FindOne(context.Background(), bson.M{"username": creds.Username}).Decode(&admin)
	if err != nil {
		WriteJSON(w, http.StatusUnauthorized, map[string]string{"error": "Invalid username or password"})
		return
	}

	err = bcrypt.CompareHashAndPassword([]byte(admin.PasswordHash), []byte(creds.Password))
	if err != nil {
		WriteJSON(w, http.StatusUnauthorized, map[string]string{"error": "Invalid username or password"})
		return
	}

	jwtSecret := os.Getenv("JWT_SECRET")
	if jwtSecret == "" {
		jwtSecret = "supersecretjwtkey123"
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"username": admin.Username,
		"exp":      time.Now().Add(24 * time.Hour).Unix(),
	})

	tokenString, err := token.SignedString([]byte(jwtSecret))
	if err != nil {
		WriteJSON(w, http.StatusInternalServerError, map[string]string{"error": "Failed to generate token"})
		return
	}

	WriteJSON(w, http.StatusOK, map[string]string{"token": tokenString})
}

// --- Quotes Handlers ---

// GetQuotes returns list of quotes
func GetQuotes(w http.ResponseWriter, r *http.Request) {
	coll := db.DB.Collection("quotes")
	cursor, err := coll.Find(context.Background(), bson.M{})
	if err != nil {
		WriteJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	defer cursor.Close(context.Background())

	var quotes []models.Quote
	if err := cursor.All(context.Background(), &quotes); err != nil {
		WriteJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	if quotes == nil {
		quotes = []models.Quote{}
	}
	WriteJSON(w, http.StatusOK, quotes)
}

// CreateQuote inserts a new quote (Admin only)
func CreateQuote(w http.ResponseWriter, r *http.Request) {
	var quote models.Quote
	if err := json.NewDecoder(r.Body).Decode(&quote); err != nil {
		WriteJSON(w, http.StatusBadRequest, map[string]string{"error": "Invalid request body"})
		return
	}
	quote.ID = getNextID("quotes")
	coll := db.DB.Collection("quotes")
	_, err := coll.InsertOne(context.Background(), quote)
	if err != nil {
		WriteJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	WriteJSON(w, http.StatusCreated, quote)
}

// UpdateQuote replaces an existing quote (Admin only)
func UpdateQuote(w http.ResponseWriter, r *http.Request) {
	idStr := r.PathValue("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		WriteJSON(w, http.StatusBadRequest, map[string]string{"error": "Invalid quote ID"})
		return
	}

	var quote models.Quote
	if err := json.NewDecoder(r.Body).Decode(&quote); err != nil {
		WriteJSON(w, http.StatusBadRequest, map[string]string{"error": "Invalid request body"})
		return
	}
	quote.ID = id

	coll := db.DB.Collection("quotes")
	result, err := coll.ReplaceOne(context.Background(), bson.M{"id": id}, quote)
	if err != nil {
		WriteJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	if result.MatchedCount == 0 {
		WriteJSON(w, http.StatusNotFound, map[string]string{"error": "Quote not found"})
		return
	}
	WriteJSON(w, http.StatusOK, quote)
}

// DeleteQuote removes a quote (Admin only)
func DeleteQuote(w http.ResponseWriter, r *http.Request) {
	idStr := r.PathValue("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		WriteJSON(w, http.StatusBadRequest, map[string]string{"error": "Invalid quote ID"})
		return
	}

	coll := db.DB.Collection("quotes")
	result, err := coll.DeleteOne(context.Background(), bson.M{"id": id})
	if err != nil {
		WriteJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	if result.DeletedCount == 0 {
		WriteJSON(w, http.StatusNotFound, map[string]string{"error": "Quote not found"})
		return
	}
	WriteJSON(w, http.StatusOK, map[string]string{"message": "Quote deleted successfully"})
}

// --- Articles Handlers ---

// GetArticles returns list of articles
func GetArticles(w http.ResponseWriter, r *http.Request) {
	coll := db.DB.Collection("articles")
	cursor, err := coll.Find(context.Background(), bson.M{})
	if err != nil {
		WriteJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	defer cursor.Close(context.Background())

	var articles []models.Article
	if err := cursor.All(context.Background(), &articles); err != nil {
		WriteJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	if articles == nil {
		articles = []models.Article{}
	}
	WriteJSON(w, http.StatusOK, articles)
}

// GetArticleByID returns a single article by ID
func GetArticleByID(w http.ResponseWriter, r *http.Request) {
	idStr := r.PathValue("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		WriteJSON(w, http.StatusBadRequest, map[string]string{"error": "Invalid article ID"})
		return
	}

	coll := db.DB.Collection("articles")
	var article models.Article
	err = coll.FindOne(context.Background(), bson.M{"id": id}).Decode(&article)
	if err != nil {
		WriteJSON(w, http.StatusNotFound, map[string]string{"error": "Article not found"})
		return
	}
	WriteJSON(w, http.StatusOK, article)
}

// CreateArticle inserts a new article (Admin only)
func CreateArticle(w http.ResponseWriter, r *http.Request) {
	var article models.Article
	if err := json.NewDecoder(r.Body).Decode(&article); err != nil {
		WriteJSON(w, http.StatusBadRequest, map[string]string{"error": "Invalid request body"})
		return
	}
	article.ID = getNextID("articles")
	coll := db.DB.Collection("articles")
	_, err := coll.InsertOne(context.Background(), article)
	if err != nil {
		WriteJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	WriteJSON(w, http.StatusCreated, article)
}

// UpdateArticle replaces an existing article (Admin only)
func UpdateArticle(w http.ResponseWriter, r *http.Request) {
	idStr := r.PathValue("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		WriteJSON(w, http.StatusBadRequest, map[string]string{"error": "Invalid article ID"})
		return
	}

	var article models.Article
	if err := json.NewDecoder(r.Body).Decode(&article); err != nil {
		WriteJSON(w, http.StatusBadRequest, map[string]string{"error": "Invalid request body"})
		return
	}
	article.ID = id

	coll := db.DB.Collection("articles")
	result, err := coll.ReplaceOne(context.Background(), bson.M{"id": id}, article)
	if err != nil {
		WriteJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	if result.MatchedCount == 0 {
		WriteJSON(w, http.StatusNotFound, map[string]string{"error": "Article not found"})
		return
	}
	WriteJSON(w, http.StatusOK, article)
}

// DeleteArticle removes an article (Admin only)
func DeleteArticle(w http.ResponseWriter, r *http.Request) {
	idStr := r.PathValue("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		WriteJSON(w, http.StatusBadRequest, map[string]string{"error": "Invalid article ID"})
		return
	}

	coll := db.DB.Collection("articles")
	result, err := coll.DeleteOne(context.Background(), bson.M{"id": id})
	if err != nil {
		WriteJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	if result.DeletedCount == 0 {
		WriteJSON(w, http.StatusNotFound, map[string]string{"error": "Article not found"})
		return
	}
	WriteJSON(w, http.StatusOK, map[string]string{"message": "Article deleted successfully"})
}

// --- Events Handlers ---

// GetEvents returns list of events
func GetEvents(w http.ResponseWriter, r *http.Request) {
	coll := db.DB.Collection("events")
	cursor, err := coll.Find(context.Background(), bson.M{})
	if err != nil {
		WriteJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	defer cursor.Close(context.Background())

	var events []models.Event
	if err := cursor.All(context.Background(), &events); err != nil {
		WriteJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	if events == nil {
		events = []models.Event{}
	}

	// Populate dynamic ExternalURL
	baseURL := os.Getenv("EXTERNAL_EVENT_BASE_URL")
	for i := range events {
		if events[i].ExternalID != "" && baseURL != "" {
			events[i].ExternalURL = baseURL + events[i].ExternalID
		}
	}

	WriteJSON(w, http.StatusOK, events)
}

// GetEventByID returns a single event by ID
func GetEventByID(w http.ResponseWriter, r *http.Request) {
	idStr := r.PathValue("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		WriteJSON(w, http.StatusBadRequest, map[string]string{"error": "Invalid event ID"})
		return
	}

	coll := db.DB.Collection("events")
	var event models.Event
	err = coll.FindOne(context.Background(), bson.M{"id": id}).Decode(&event)
	if err != nil {
		WriteJSON(w, http.StatusNotFound, map[string]string{"error": "Event not found"})
		return
	}

	// Populate dynamic ExternalURL
	baseURL := os.Getenv("EXTERNAL_EVENT_BASE_URL")
	if event.ExternalID != "" && baseURL != "" {
		event.ExternalURL = baseURL + event.ExternalID
	}

	WriteJSON(w, http.StatusOK, event)
}

// CreateEvent inserts a new event (Admin only)
func CreateEvent(w http.ResponseWriter, r *http.Request) {
	var event models.Event
	if err := json.NewDecoder(r.Body).Decode(&event); err != nil {
		WriteJSON(w, http.StatusBadRequest, map[string]string{"error": "Invalid request body"})
		return
	}

	// Populate Day, Month, Year, Time from Date if empty
	if event.Date != "" && (event.Year == "" || event.Month == "" || event.Day == "") {
		// Try ISO/RFC3339 format
		if parsedTime, err := time.Parse(time.RFC3339, event.Date); err == nil {
			event.Year = strconv.Itoa(parsedTime.Year())
			event.Month = strings.ToUpper(parsedTime.Format("Jan"))
			event.Day = strconv.Itoa(parsedTime.Day())
			event.Time = parsedTime.Format("03:04 PM MST")
		} else if parsedTime, err := time.Parse("2006-01-02T15:04", event.Date); err == nil {
			event.Year = strconv.Itoa(parsedTime.Year())
			event.Month = strings.ToUpper(parsedTime.Format("Jan"))
			event.Day = strconv.Itoa(parsedTime.Day())
			event.Time = parsedTime.Format("03:04 PM MST")
		} else if parsedTime, err := time.Parse("2006-01-02", event.Date); err == nil {
			event.Year = strconv.Itoa(parsedTime.Year())
			event.Month = strings.ToUpper(parsedTime.Format("Jan"))
			event.Day = strconv.Itoa(parsedTime.Day())
			event.Time = "09:00 AM WAT"
		}
	}

	// Set SeatsLeft to SeatsTotal if it's empty
	if event.SeatsLeft == 0 {
		event.SeatsLeft = event.SeatsTotal
	}

	// Create event externally if configured
	if os.Getenv("EXTERNAL_SERVER_URL") != "" {
		extID, err := CreateExternalEvent(event)
		if err != nil {
			WriteJSON(w, http.StatusInternalServerError, map[string]string{"error": "Failed to create external event: " + err.Error()})
			return
		}
		event.ExternalID = extID
	}

	event.ID = getNextID("events")
	coll := db.DB.Collection("events")
	_, err := coll.InsertOne(context.Background(), event)
	if err != nil {
		WriteJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	WriteJSON(w, http.StatusCreated, event)
}

// UpdateEvent replaces an existing event (Admin only)
func UpdateEvent(w http.ResponseWriter, r *http.Request) {
	idStr := r.PathValue("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		WriteJSON(w, http.StatusBadRequest, map[string]string{"error": "Invalid event ID"})
		return
	}

	var event models.Event
	if err := json.NewDecoder(r.Body).Decode(&event); err != nil {
		WriteJSON(w, http.StatusBadRequest, map[string]string{"error": "Invalid request body"})
		return
	}
	event.ID = id

	// Populate Day, Month, Year, Time from Date if empty
	if event.Date != "" && (event.Year == "" || event.Month == "" || event.Day == "") {
		if parsedTime, err := time.Parse(time.RFC3339, event.Date); err == nil {
			event.Year = strconv.Itoa(parsedTime.Year())
			event.Month = strings.ToUpper(parsedTime.Format("Jan"))
			event.Day = strconv.Itoa(parsedTime.Day())
			event.Time = parsedTime.Format("03:04 PM MST")
		} else if parsedTime, err := time.Parse("2006-01-02T15:04", event.Date); err == nil {
			event.Year = strconv.Itoa(parsedTime.Year())
			event.Month = strings.ToUpper(parsedTime.Format("Jan"))
			event.Day = strconv.Itoa(parsedTime.Day())
			event.Time = parsedTime.Format("03:04 PM MST")
		} else if parsedTime, err := time.Parse("2006-01-02", event.Date); err == nil {
			event.Year = strconv.Itoa(parsedTime.Year())
			event.Month = strings.ToUpper(parsedTime.Format("Jan"))
			event.Day = strconv.Itoa(parsedTime.Day())
			event.Time = "09:00 AM WAT"
		}
	}

	coll := db.DB.Collection("events")

	// Get existing to find ExternalID
	var existing models.Event
	err = coll.FindOne(context.Background(), bson.M{"id": id}).Decode(&existing)
	if err == nil {
		event.ExternalID = existing.ExternalID
		if existing.ExternalID != "" && os.Getenv("EXTERNAL_SERVER_URL") != "" {
			if err := UpdateExternalEvent(existing.ExternalID, event); err != nil {
				WriteJSON(w, http.StatusInternalServerError, map[string]string{"error": "Failed to update external event: " + err.Error()})
				return
			}
		}
	}

	result, err := coll.ReplaceOne(context.Background(), bson.M{"id": id}, event)
	if err != nil {
		WriteJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	if result.MatchedCount == 0 {
		WriteJSON(w, http.StatusNotFound, map[string]string{"error": "Event not found"})
		return
	}
	WriteJSON(w, http.StatusOK, event)
}

// DeleteEvent removes an event (Admin only)
func DeleteEvent(w http.ResponseWriter, r *http.Request) {
	idStr := r.PathValue("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		WriteJSON(w, http.StatusBadRequest, map[string]string{"error": "Invalid event ID"})
		return
	}

	coll := db.DB.Collection("events")

	// Get existing to find ExternalID
	var existing models.Event
	err = coll.FindOne(context.Background(), bson.M{"id": id}).Decode(&existing)
	if err == nil && existing.ExternalID != "" && os.Getenv("EXTERNAL_SERVER_URL") != "" {
		if err := DeleteExternalEvent(existing.ExternalID); err != nil {
			WriteJSON(w, http.StatusInternalServerError, map[string]string{"error": "Failed to delete external event: " + err.Error()})
			return
		}
	}

	result, err := coll.DeleteOne(context.Background(), bson.M{"id": id})
	if err != nil {
		WriteJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	if result.DeletedCount == 0 {
		WriteJSON(w, http.StatusNotFound, map[string]string{"error": "Event not found"})
		return
	}
	WriteJSON(w, http.StatusOK, map[string]string{"message": "Event deleted successfully"})
}

// --- Shop Products Handlers ---

// GetProducts returns list of shop products
func GetProducts(w http.ResponseWriter, r *http.Request) {
	coll := db.DB.Collection("products")
	cursor, err := coll.Find(context.Background(), bson.M{})
	if err != nil {
		WriteJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	defer cursor.Close(context.Background())

	var products []models.Product
	if err := cursor.All(context.Background(), &products); err != nil {
		WriteJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	if products == nil {
		products = []models.Product{}
	}
	WriteJSON(w, http.StatusOK, products)
}

// GetProductByID returns a single product by ID
func GetProductByID(w http.ResponseWriter, r *http.Request) {
	idStr := r.PathValue("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		WriteJSON(w, http.StatusBadRequest, map[string]string{"error": "Invalid product ID"})
		return
	}

	coll := db.DB.Collection("products")
	var product models.Product
	err = coll.FindOne(context.Background(), bson.M{"id": id}).Decode(&product)
	if err != nil {
		WriteJSON(w, http.StatusNotFound, map[string]string{"error": "Product not found"})
		return
	}
	WriteJSON(w, http.StatusOK, product)
}

// CreateProduct inserts a new product (Admin only)
func CreateProduct(w http.ResponseWriter, r *http.Request) {
	var product models.Product
	if err := json.NewDecoder(r.Body).Decode(&product); err != nil {
		WriteJSON(w, http.StatusBadRequest, map[string]string{"error": "Invalid request body"})
		return
	}
	product.ID = getNextID("products")
	coll := db.DB.Collection("products")
	_, err := coll.InsertOne(context.Background(), product)
	if err != nil {
		WriteJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	WriteJSON(w, http.StatusCreated, product)
}

// UpdateProduct replaces an existing product (Admin only)
func UpdateProduct(w http.ResponseWriter, r *http.Request) {
	idStr := r.PathValue("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		WriteJSON(w, http.StatusBadRequest, map[string]string{"error": "Invalid product ID"})
		return
	}

	var product models.Product
	if err := json.NewDecoder(r.Body).Decode(&product); err != nil {
		WriteJSON(w, http.StatusBadRequest, map[string]string{"error": "Invalid request body"})
		return
	}
	product.ID = id

	coll := db.DB.Collection("products")
	result, err := coll.ReplaceOne(context.Background(), bson.M{"id": id}, product)
	if err != nil {
		WriteJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	if result.MatchedCount == 0 {
		WriteJSON(w, http.StatusNotFound, map[string]string{"error": "Product not found"})
		return
	}
	WriteJSON(w, http.StatusOK, product)
}

// DeleteProduct removes a product (Admin only)
func DeleteProduct(w http.ResponseWriter, r *http.Request) {
	idStr := r.PathValue("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		WriteJSON(w, http.StatusBadRequest, map[string]string{"error": "Invalid product ID"})
		return
	}

	coll := db.DB.Collection("products")
	result, err := coll.DeleteOne(context.Background(), bson.M{"id": id})
	if err != nil {
		WriteJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	if result.DeletedCount == 0 {
		WriteJSON(w, http.StatusNotFound, map[string]string{"error": "Product not found"})
		return
	}
	WriteJSON(w, http.StatusOK, map[string]string{"message": "Product deleted successfully"})
}

// UploadImageHandler handles uploading a multipart image file to GCS
func UploadImageHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		WriteJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "Method not allowed"})
		return
	}

	// Limit upload size (e.g. 10MB)
	r.Body = http.MaxBytesReader(w, r.Body, 10<<20)
	err := r.ParseMultipartForm(10 << 20)
	if err != nil {
		WriteJSON(w, http.StatusBadRequest, map[string]string{"error": "File too large or invalid multipart form"})
		return
	}

	file, header, err := r.FormFile("image")
	if err != nil {
		WriteJSON(w, http.StatusBadRequest, map[string]string{"error": "Missing 'image' file parameter"})
		return
	}
	defer file.Close()

	// Call GCS upload
	url, err := gcs.UploadFile(file, header)
	if err != nil {
		WriteJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}

	WriteJSON(w, http.StatusOK, map[string]string{"url": url})
}

// ChangeAdminPassword updates the logged-in admin's password
func ChangeAdminPassword(w http.ResponseWriter, r *http.Request) {
	// 1. Get username from context
	username, ok := r.Context().Value(middleware.AdminUsernameKey).(string)
	if !ok || username == "" {
		WriteJSON(w, http.StatusUnauthorized, map[string]string{"error": "Unauthorized"})
		return
	}

	// 2. Decode body
	var req struct {
		OldPassword string `json:"old_password"`
		NewPassword string `json:"new_password"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		WriteJSON(w, http.StatusBadRequest, map[string]string{"error": "Invalid request body"})
		return
	}

	if req.OldPassword == "" || req.NewPassword == "" {
		WriteJSON(w, http.StatusBadRequest, map[string]string{"error": "Both old and new passwords are required"})
		return
	}

	// 3. Find admin in DB
	coll := db.DB.Collection("admins")
	var admin models.Admin
	err := coll.FindOne(context.Background(), bson.M{"username": username}).Decode(&admin)
	if err != nil {
		WriteJSON(w, http.StatusNotFound, map[string]string{"error": "Admin account not found"})
		return
	}

	// 4. Verify old password
	err = bcrypt.CompareHashAndPassword([]byte(admin.PasswordHash), []byte(req.OldPassword))
	if err != nil {
		WriteJSON(w, http.StatusUnauthorized, map[string]string{"error": "Incorrect current password"})
		return
	}

	// 5. Hash new password
	newHash, err := bcrypt.GenerateFromPassword([]byte(req.NewPassword), bcrypt.DefaultCost)
	if err != nil {
		WriteJSON(w, http.StatusInternalServerError, map[string]string{"error": "Failed to hash new password"})
		return
	}

	// 6. Update database
	_, err = coll.UpdateOne(
		context.Background(),
		bson.M{"username": username},
		bson.M{"$set": bson.M{"password_hash": string(newHash)}},
	)
	if err != nil {
		WriteJSON(w, http.StatusInternalServerError, map[string]string{"error": "Failed to update password"})
		return
	}

	WriteJSON(w, http.StatusOK, map[string]string{"message": "Password changed successfully"})
}
