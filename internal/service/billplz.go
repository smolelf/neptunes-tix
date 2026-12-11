package service

import (
	"encoding/json"
	"fmt"
	"io"
	"math"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"
)

type billplzResponse struct {
	ID  string `json:"id"`
	URL string `json:"url"`
}

func createBillplzBill(orderID uint, name, email string, amountRM float64, callbackBaseURL string) (string, string, error) {
	baseURL := strings.TrimRight(os.Getenv("BILLPLZ_BASE_URL"), "/")
	if baseURL == "" {
		baseURL = "https://www.billplz-sandbox.com/api/v3"
	}

	apiKey := os.Getenv("BILLPLZ_API_KEY")
	collectionID := os.Getenv("BILLPLZ_COLLECTION_ID")
	if apiKey == "" || collectionID == "" {
		return "", "", fmt.Errorf("missing BILLPLZ_API_KEY or BILLPLZ_COLLECTION_ID")
	}

	// Billplz expects amount in sen (integer). Minimum RM 1.00 (100 sen).
	amountSen := int(math.Round(amountRM * 100))

	form := url.Values{}
	form.Set("collection_id", collectionID)
	form.Set("email", email)
	form.Set("name", name)
	form.Set("amount", fmt.Sprint(amountSen))
	// Attach order_id in query string so /payments/webhook knows which order to finalize
	form.Set("callback_url", fmt.Sprintf("%s/payments/webhook?order_id=%d", callbackBaseURL, orderID))
	form.Set("redirect_url", fmt.Sprintf("%s/payments/complete?order_id=%d", callbackBaseURL, orderID))
	form.Set("description", fmt.Sprintf("Neptune's Tix Order #%d", orderID))

	req, err := http.NewRequest("POST", baseURL+"/bills", strings.NewReader(form.Encode()))
	if err != nil {
		return "", "", err
	}
	req.SetBasicAuth(apiKey, "")
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	client := &http.Client{Timeout: 15 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return "", "", err
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusCreated {
		return "", "", fmt.Errorf("billplz error (%d): %s", resp.StatusCode, string(body))
	}

	var result billplzResponse
	if err := json.Unmarshal(body, &result); err != nil {
		return "", "", err
	}

	return result.ID, result.URL, nil
}
