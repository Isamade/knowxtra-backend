package handlers

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"

	"knowxtra-backend/models"
)

var (
	tokenMutex  sync.RWMutex
	cachedToken string
	tokenExpiry time.Time
)

// parseJWTExpiry decodes the JWT payload to extract the expiration claim (exp)
func parseJWTExpiry(tokenStr string) (time.Time, error) {
	parts := strings.Split(tokenStr, ".")
	if len(parts) != 3 {
		return time.Time{}, fmt.Errorf("invalid token format")
	}

	payloadSegment := parts[1]
	payloadBytes, err := base64.RawURLEncoding.DecodeString(payloadSegment)
	if err != nil {
		return time.Time{}, err
	}

	var claims struct {
		Exp int64 `json:"exp"`
	}
	if err := json.Unmarshal(payloadBytes, &claims); err != nil {
		return time.Time{}, err
	}

	return time.Unix(claims.Exp, 0), nil
}

// fetchNewToken logs into the external service and returns a new token and its expiry
func fetchNewToken() (string, time.Time, error) {
	serverURL := os.Getenv("EXTERNAL_SERVER_URL")
	email := os.Getenv("EXTERNAL_AUTH_EMAIL")
	password := os.Getenv("EXTERNAL_AUTH_PASSWORD")

	if serverURL == "" || email == "" || password == "" {
		return "", time.Time{}, fmt.Errorf("missing external service credentials (EXTERNAL_SERVER_URL, EXTERNAL_AUTH_EMAIL, EXTERNAL_AUTH_PASSWORD)")
	}

	loginURL := fmt.Sprintf("%s/api/v1/auth/login", strings.TrimRight(serverURL, "/"))
	payload := map[string]string{
		"email":    email,
		"password": password,
	}
	bodyBytes, err := json.Marshal(payload)
	if err != nil {
		return "", time.Time{}, err
	}

	req, err := http.NewRequest("POST", loginURL, bytes.NewBuffer(bodyBytes))
	if err != nil {
		return "", time.Time{}, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("x-client-type", "mobile")

	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return "", time.Time{}, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		var errResp struct {
			Message interface{} `json:"message"`
		}
		_ = json.NewDecoder(resp.Body).Decode(&errResp)
		return "", time.Time{}, fmt.Errorf("login failed with status %d: %v", resp.StatusCode, errResp.Message)
	}

	var loginResp struct {
		AccessToken string `json:"accessToken"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&loginResp); err != nil {
		return "", time.Time{}, err
	}

	if loginResp.AccessToken == "" {
		return "", time.Time{}, fmt.Errorf("no access token returned in response")
	}

	expiry, err := parseJWTExpiry(loginResp.AccessToken)
	if err != nil {
		log.Printf("Warning: failed to parse JWT expiry: %v. Defaulting expiry to 23 hours.", err)
		expiry = time.Now().Add(23 * time.Hour)
	}

	return loginResp.AccessToken, expiry, nil
}

// getAuthToken retrieves a valid cached JWT token or requests a new one
func getAuthToken() (string, error) {
	tokenMutex.RLock()
	if cachedToken != "" && time.Now().Add(5*time.Minute).Before(tokenExpiry) {
		defer tokenMutex.RUnlock()
		return cachedToken, nil
	}
	tokenMutex.RUnlock()

	tokenMutex.Lock()
	defer tokenMutex.Unlock()

	// Double-check inside the write lock
	if cachedToken != "" && time.Now().Add(5*time.Minute).Before(tokenExpiry) {
		return cachedToken, nil
	}

	token, expiry, err := fetchNewToken()
	if err != nil {
		return "", err
	}

	cachedToken = token
	tokenExpiry = expiry
	return cachedToken, nil
}

// parseNumericPrice converts local display price string into a float64
func parseNumericPrice(priceStr string) float64 {
	if priceStr == "" {
		return 0
	}

	lower := strings.ToLower(priceStr)
	if strings.Contains(lower, "free") {
		return 0
	}

	var sb strings.Builder
	for _, ch := range priceStr {
		if (ch >= '0' && ch <= '9') || ch == '.' {
			sb.WriteRune(ch)
		}
	}

	val, err := strconv.ParseFloat(sb.String(), 64)
	if err != nil {
		return 0
	}
	return val
}

// formatSessionDate builds an ISO-8601 string for the session date
func formatSessionDate(event models.Event) string {
	// If Date starts with a digit, assume it is already a formatted string
	if len(event.Date) >= 10 && event.Date[0] >= '0' && event.Date[0] <= '9' {
		if !strings.Contains(event.Date, "T") {
			return event.Date + "T00:00:00.000Z"
		}
		return event.Date
	}

	if event.Year != "" && event.Month != "" && event.Day != "" {
		monthMap := map[string]string{
			"jan": "01", "feb": "02", "mar": "03", "apr": "04", "may": "05", "jun": "06",
			"jul": "07", "aug": "08", "sep": "09", "oct": "10", "nov": "11", "dec": "12",
			"january": "01", "february": "02", "march": "03", "april": "04", "june": "06",
			"july": "07", "august": "08", "september": "09", "october": "10", "november": "11", "december": "12",
		}
		mLower := strings.ToLower(event.Month)
		mNum, exists := monthMap[mLower]
		if !exists {
			mNum = "01"
		}

		dayNum, _ := strconv.Atoi(event.Day)
		dayStr := fmt.Sprintf("%02d", dayNum)
		if dayNum <= 0 {
			dayStr = "01"
		}

		return fmt.Sprintf("%s-%s-%sT09:00:00.000Z", event.Year, mNum, dayStr)
	}

	// Fallback to 1 month in the future
	return time.Now().AddDate(0, 1, 0).Format("2006-01-02T15:04:05.000Z")
}

// to24HourTime parses a time string in various formats and returns standard HH:MM 24-hour format
func to24HourTime(timeStr string) string {
	timeStr = strings.TrimSpace(timeStr)
	if timeStr == "" {
		return "09:00"
	}

	layouts := []string{
		"03:04 PM MST",
		"03:04 PM",
		"15:04",
		"3:04 PM",
		"15:04:05",
	}

	for _, layout := range layouts {
		if t, err := time.Parse(layout, timeStr); err == nil {
			return t.Format("15:04")
		}
	}

	// Try extracting the first two fields (e.g. "09:00 AM" from "09:00 AM WAT")
	parts := strings.Fields(timeStr)
	if len(parts) >= 2 {
		candidate := parts[0] + " " + parts[1]
		for _, layout := range []string{"03:04 PM", "3:04 PM"} {
			if t, err := time.Parse(layout, candidate); err == nil {
				return t.Format("15:04")
			}
		}
	}

	// Fallback check if it starts with a valid time structure (e.g., "09:00")
	if len(timeStr) >= 5 && timeStr[2] == ':' {
		// Clean up non-digits
		cleanTime := timeStr[:5]
		if _, err := time.Parse("15:04", cleanTime); err == nil {
			return cleanTime
		}
	}

	return "09:00"
}

// mapEventToExternalPayload creates the JSON payload for the external service
func mapEventToExternalPayload(event models.Event) map[string]interface{} {
	ticketPrice := parseNumericPrice(event.Price)
	sessionDate := formatSessionDate(event)

	sessionTime := to24HourTime(event.Time)

	sessions := []map[string]interface{}{
		{
			"name":  "Main Session",
			"date":  sessionDate,
			"time":  sessionTime,
			"venue": event.Location,
		},
	}

	capacity := event.SeatsTotal
	if capacity <= 0 {
		capacity = 50
	}

	categories := []string{}
	if event.Category != "" {
		categories = append(categories, event.Category)
	}

	payload := map[string]interface{}{
		"name":            event.Title,
		"description":     event.Excerpt,
		"fullDescription": event.Description,
		"entryType":       "Ticket",
		"capacity":        capacity,
		"tickets": []map[string]interface{}{
			{
				"name":          "Access Pass",
				"price":         ticketPrice,
				"totalQuantity": capacity,
			},
		},
		"sessions": sessions,
		"info": map[string]interface{}{
			"address":    event.Location,
			"nature":     "physical",
			"categories": categories,
		},
	}

	if event.Image != "" {
		payload["flyer"] = event.Image
	}

	return payload
}

// CreateExternalEvent creates the event on the external service and returns its ID
func CreateExternalEvent(event models.Event) (string, error) {
	serverURL := os.Getenv("EXTERNAL_SERVER_URL")
	if serverURL == "" {
		return "", fmt.Errorf("EXTERNAL_SERVER_URL is not set")
	}

	token, err := getAuthToken()
	if err != nil {
		return "", fmt.Errorf("failed to authenticate with external service: %w", err)
	}

	payload := mapEventToExternalPayload(event)
	url := fmt.Sprintf("%s/api/v1/events", strings.TrimRight(serverURL, "/"))
	bodyBytes, err := json.Marshal(payload)
	if err != nil {
		return "", err
	}

	req, err := http.NewRequest("POST", url, bytes.NewBuffer(bodyBytes))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", token))

	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusCreated && resp.StatusCode != http.StatusOK {
		var errResp struct {
			Message interface{} `json:"message"`
		}
		_ = json.NewDecoder(resp.Body).Decode(&errResp)
		return "", fmt.Errorf("failed to create external event: status %d: %v", resp.StatusCode, errResp.Message)
	}

	var createResp struct {
		ID string `json:"_id"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&createResp); err != nil {
		return "", err
	}

	return createResp.ID, nil
}

// UpdateExternalEvent synchronizes an event update with the external service
func UpdateExternalEvent(externalID string, event models.Event) error {
	serverURL := os.Getenv("EXTERNAL_SERVER_URL")
	if serverURL == "" {
		return fmt.Errorf("EXTERNAL_SERVER_URL is not set")
	}

	token, err := getAuthToken()
	if err != nil {
		return fmt.Errorf("failed to authenticate with external service: %w", err)
	}

	payload := mapEventToExternalPayload(event)
	url := fmt.Sprintf("%s/api/v1/events/%s", strings.TrimRight(serverURL, "/"), externalID)
	bodyBytes, err := json.Marshal(payload)
	if err != nil {
		return err
	}

	req, err := http.NewRequest("PATCH", url, bytes.NewBuffer(bodyBytes))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", token))

	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusNoContent {
		var errResp struct {
			Message interface{} `json:"message"`
		}
		_ = json.NewDecoder(resp.Body).Decode(&errResp)
		return fmt.Errorf("failed to update external event: status %d: %v", resp.StatusCode, errResp.Message)
	}

	return nil
}

// DeleteExternalEvent deletes an event on the external service
func DeleteExternalEvent(externalID string) error {
	serverURL := os.Getenv("EXTERNAL_SERVER_URL")
	if serverURL == "" {
		return fmt.Errorf("EXTERNAL_SERVER_URL is not set")
	}

	token, err := getAuthToken()
	if err != nil {
		return fmt.Errorf("failed to authenticate with external service: %w", err)
	}

	url := fmt.Sprintf("%s/api/v1/events/%s", strings.TrimRight(serverURL, "/"), externalID)
	req, err := http.NewRequest("DELETE", url, nil)
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", token))

	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusNoContent {
		var errResp struct {
			Message interface{} `json:"message"`
		}
		_ = json.NewDecoder(resp.Body).Decode(&errResp)
		return fmt.Errorf("failed to delete external event: status %d: %v", resp.StatusCode, errResp.Message)
	}

	return nil
}
