package client

import (
	"encoding/json"
	"fmt"
	"time"

	"github.com/kishore280/irctc-go/internal/models"
)

const (
	TrainSearchURL     = APIBaseURL + "/mapps1/altabordiginalistrains"
	AvailabilityURL    = APIBaseURL + "/mapps1/avlFarenquiry"
	BookingInitURL     = APIBaseURL + "/mapps1/bookticket"
	PaymentInitURL     = APIBaseURL + "/mapps1/payment/init"
	PaymentConfirmURL  = APIBaseURL + "/mapps1/payment/confirm"
	PNRStatusURL       = APIBaseURL + "/mapps1/pnrenq"
	MasterPassengerURL = APIBaseURL + "/mapps1/masterpassengers"
)

// SearchTrains searches for available trains
func (c *IRCTCClient) SearchTrains(req models.TrainSearchRequest) ([]models.Train, error) {
	if c.GetBearerToken() == "" {
		return nil, fmt.Errorf("not logged in")
	}

	payload := map[string]interface{}{
		"concessionBooking":  false,
		"srcStn":             req.FromStation,
		"destStn":            req.ToStation,
		"jrnyClass":          req.Class,
		"jrnyDate":           req.JourneyDate,
		"quotaCode":          req.Quota,
		"currentBooking":     "false",
		"flexiFlag":          req.Flexible,
		"handicapFlag":       false,
		"ticketType":         "E",
		"loyaltyRedemptionBooking": false,
		"ftBooking":          false,
	}

	resp, body, err := c.DoRequest("POST", TrainSearchURL, payload)
	if err != nil {
		return nil, fmt.Errorf("search request failed: %w", err)
	}

	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("search failed with status %d: %s", resp.StatusCode, string(body))
	}

	var result struct {
		TrainsList []models.Train `json:"trainBtwnStnsList"`
		Error      string         `json:"errorMessage,omitempty"`
	}

	if err := json.Unmarshal(body, &result); err != nil {
		return nil, fmt.Errorf("failed to parse search response: %w", err)
	}

	if result.Error != "" {
		return nil, fmt.Errorf("search error: %s", result.Error)
	}

	return result.TrainsList, nil
}

// CheckAvailability checks seat availability for a specific train
func (c *IRCTCClient) CheckAvailability(trainNo, fromStn, toStn, date, class, quota string) (*models.ClassAvailability, error) {
	if c.GetBearerToken() == "" {
		return nil, fmt.Errorf("not logged in")
	}

	payload := map[string]interface{}{
		"trainNumber":      trainNo,
		"fromStnCode":      fromStn,
		"toStnCode":        toStn,
		"journeyDate":      date,
		"journeyClass":     class,
		"journeyQuota":     quota,
		"paymentEnqFlag":   "Y",
	}

	resp, body, err := c.DoRequest("POST", AvailabilityURL, payload)
	if err != nil {
		return nil, fmt.Errorf("availability request failed: %w", err)
	}

	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("availability check failed with status %d: %s", resp.StatusCode, string(body))
	}

	var result models.ClassAvailability
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, fmt.Errorf("failed to parse availability response: %w", err)
	}

	return &result, nil
}

// Book initiates a ticket booking
func (c *IRCTCClient) Book(req models.BookingRequest) (*models.BookingResponse, error) {
	if c.GetBearerToken() == "" {
		return nil, fmt.Errorf("not logged in")
	}

	// Generate transaction ID if not provided
	if req.TransactionID == "" {
		req.TransactionID = generateTransactionID()
	}

	// Build passenger list in IRCTC format
	passengerList := make([]map[string]interface{}, len(req.Passengers))
	for i, p := range req.Passengers {
		passenger := map[string]interface{}{
			"passengerSerialNumber": i + 1,
			"passengerName":         p.Name,
			"passengerAge":          p.Age,
			"passengerGender":       p.Gender,
			"passengerBerthChoice":  p.Berth,
			"passengerNationality":  "IN",
			"passengerFoodChoice":   "N", // No food
		}

		if p.Nationality != "" && p.Nationality != "IN" {
			passenger["passengerNationality"] = p.Nationality
			passenger["passportNo"] = p.PassportNo
			passenger["dateOfBirth"] = p.DOB
		}

		passengerList[i] = passenger
	}

	// Build booking payload
	payload := map[string]interface{}{
		"trainNumber":       req.TrainNo,
		"fromStnCode":       req.FromStation,
		"toStnCode":         req.ToStation,
		"boardingStation":   req.BoardingPoint,
		"journeyDate":       req.JourneyDate,
		"journeyClass":      req.Class,
		"journeyQuota":      req.Quota,
		"mobileNumber":      req.Mobile,
		"transactionId":     req.TransactionID,
		"passengerList":     passengerList,
		"reservationChoice": "99", // Auto-upgrade
		"ticketType":        "E",
		"wsFlag":            "N",
		"autoUpgradation":   true,
		"gnToCkOpt":         false,
		"paymentType":       req.PaymentType,
	}

	if req.UPIID != "" {
		payload["upiId"] = req.UPIID
	}

	if req.CoachPref != "" {
		payload["coachPreference"] = req.CoachPref
	}

	if req.GST != "" {
		payload["gstNumber"] = req.GST
	}

	fmt.Println("📤 Sending booking request...")
	
	resp, body, err := c.DoRequest("POST", BookingInitURL, payload)
	if err != nil {
		return nil, fmt.Errorf("booking request failed: %w", err)
	}

	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("booking failed with status %d: %s", resp.StatusCode, string(body))
	}

	var result models.BookingResponse
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, fmt.Errorf("failed to parse booking response: %w", err)
	}

	if result.Error != "" {
		return nil, fmt.Errorf("booking error: %s", result.Error)
	}

	return &result, nil
}

// InitiatePayment starts the payment process
func (c *IRCTCClient) InitiatePayment(transactionID, paymentType, upiID string) (*PaymentInfo, error) {
	payload := map[string]interface{}{
		"transactionId": transactionID,
		"paymentType":   paymentType,
	}

	if paymentType == "UPI" {
		payload["upiId"] = upiID
	}

	resp, body, err := c.DoRequest("POST", PaymentInitURL, payload)
	if err != nil {
		return nil, fmt.Errorf("payment init failed: %w", err)
	}

	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("payment init failed with status %d: %s", resp.StatusCode, string(body))
	}

	var result PaymentInfo
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, fmt.Errorf("failed to parse payment response: %w", err)
	}

	return &result, nil
}

// PaymentInfo contains payment initialization response
type PaymentInfo struct {
	TransactionID string `json:"transactionId"`
	PaymentStatus string `json:"paymentStatus"`
	UPIRef        string `json:"upiRef,omitempty"`
	PaymentURI    string `json:"paymentUri,omitempty"`
	Amount        int    `json:"amount"`
	Error         string `json:"error,omitempty"`
}

// WaitForPayment polls for payment completion
func (c *IRCTCClient) WaitForPayment(transactionID string, timeout time.Duration) (*models.BookingResponse, error) {
	start := time.Now()
	
	fmt.Println("⏳ Waiting for payment completion...")
	fmt.Println("   Complete the UPI payment on your phone")
	
	for time.Since(start) < timeout {
		// Check payment status
		resp, body, err := c.DoRequest("POST", PaymentConfirmURL, map[string]string{
			"transactionId": transactionID,
		})
		
		if err != nil {
			time.Sleep(2 * time.Second)
			continue
		}

		if resp.StatusCode == 200 {
			var result models.BookingResponse
			if json.Unmarshal(body, &result) == nil {
				if result.PNR != "" || result.Status == "SUCCESS" {
					return &result, nil
				}
			}
		}

		time.Sleep(3 * time.Second)
		fmt.Print(".")
	}

	return nil, fmt.Errorf("payment timeout after %v", timeout)
}

// GetPNRStatus checks PNR status
func (c *IRCTCClient) GetPNRStatus(pnr string) (*models.PNRStatus, error) {
	if c.GetBearerToken() == "" {
		return nil, fmt.Errorf("not logged in")
	}

	payload := map[string]string{
		"pnrNumber": pnr,
	}

	resp, body, err := c.DoRequest("POST", PNRStatusURL, payload)
	if err != nil {
		return nil, fmt.Errorf("PNR request failed: %w", err)
	}

	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("PNR check failed with status %d: %s", resp.StatusCode, string(body))
	}

	var result models.PNRStatus
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, fmt.Errorf("failed to parse PNR response: %w", err)
	}

	return &result, nil
}

// GetMasterPassengers gets saved passenger list
func (c *IRCTCClient) GetMasterPassengers() ([]models.Passenger, error) {
	if c.GetBearerToken() == "" {
		return nil, fmt.Errorf("not logged in")
	}

	resp, body, err := c.DoRequest("GET", MasterPassengerURL, nil)
	if err != nil {
		return nil, fmt.Errorf("master passengers request failed: %w", err)
	}

	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("master passengers failed with status %d: %s", resp.StatusCode, string(body))
	}

	var result struct {
		Passengers []models.Passenger `json:"masterPsgnList"`
	}
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, fmt.Errorf("failed to parse master passengers: %w", err)
	}

	return result.Passengers, nil
}
