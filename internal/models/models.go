package models

// Passenger represents a passenger for booking
type Passenger struct {
	Name     string `json:"passengerName"`
	Age      int    `json:"passengerAge"`
	Gender   string `json:"passengerGender"` // M, F, T
	Berth    string `json:"passengerBerthChoice,omitempty"` // LB, UB, SL, SU, MB, WS
	Nationality string `json:"passengerNationality,omitempty"` // Default: IN
	
	// For foreign passengers
	PassportNo string `json:"passportNo,omitempty"`
	DOB        string `json:"dateOfBirth,omitempty"` // YYYYMMDD
	
	// For infant
	IsInfant bool `json:"infantFlag,omitempty"`
}

// BookingRequest represents a ticket booking request
type BookingRequest struct {
	TrainNo       string      `json:"trainNumber"`
	FromStation   string      `json:"fromStnCode"`
	ToStation     string      `json:"toStnCode"`
	BoardingPoint string      `json:"boardingPoint,omitempty"`
	JourneyDate   string      `json:"journeyDate"` // YYYYMMDD
	Class         string      `json:"journeyClass"` // 2A, 3A, SL, CC, 2S, FC, 1A, 3E
	Quota         string      `json:"journeyQuota"` // GN, TQ, PT
	Mobile        string      `json:"mobileNumber"`
	Passengers    []Passenger `json:"passengerList"`
	
	// Payment
	PaymentType string `json:"paymentType"` // "UPI" or "WALLET"
	UPIID       string `json:"upiId,omitempty"`
	
	// Optional
	CoachPref string `json:"coachPreference,omitempty"`
	GST       string `json:"gstNumber,omitempty"`
	
	// Auto-populated
	TransactionID string `json:"transactionId,omitempty"`
}

// TrainClass represents available train classes
type TrainClass string

const (
	Class1A TrainClass = "1A" // First AC
	Class2A TrainClass = "2A" // Second AC
	Class3A TrainClass = "3A" // Third AC
	Class3E TrainClass = "3E" // Third AC Economy
	ClassSL TrainClass = "SL" // Sleeper
	ClassCC TrainClass = "CC" // AC Chair Car
	Class2S TrainClass = "2S" // Second Sitting
	ClassFC TrainClass = "FC" // First Class
)

// BookingQuota represents booking quotas
type BookingQuota string

const (
	QuotaGeneral       BookingQuota = "GN" // General
	QuotaTatkal        BookingQuota = "TQ" // Tatkal
	QuotaPremiumTatkal BookingQuota = "PT" // Premium Tatkal
	QuotaLadies        BookingQuota = "LD" // Ladies
	QuotaSeniorCitizen BookingQuota = "SS" // Senior Citizen
	QuotaDefence       BookingQuota = "DF" // Defence
)

// BerthPreference represents berth preferences
type BerthPreference string

const (
	BerthLower      BerthPreference = "LB"
	BerthMiddle     BerthPreference = "MB"
	BerthUpper      BerthPreference = "UB"
	BerthSideLower  BerthPreference = "SL"
	BerthSideUpper  BerthPreference = "SU"
	BerthWindowSide BerthPreference = "WS"
)

// TrainSearchRequest for searching trains
type TrainSearchRequest struct {
	FromStation string `json:"source"`
	ToStation   string `json:"destination"`
	JourneyDate string `json:"journeyDate"` // DD-MM-YYYY
	Class       string `json:"classType,omitempty"`
	Quota       string `json:"quota,omitempty"`
	Flexible    bool   `json:"flexibleDate,omitempty"`
}

// Train represents a train from search results
type Train struct {
	TrainNo      string `json:"trainNumber"`
	TrainName    string `json:"trainName"`
	FromStation  string `json:"fromStnCode"`
	ToStation    string `json:"toStnCode"`
	DepartTime   string `json:"departureTime"`
	ArrivalTime  string `json:"arrivalTime"`
	Duration     string `json:"duration"`
	RunsOn       string `json:"runningDays"` // Mon,Tue,Wed...
	Classes      []ClassAvailability `json:"avlClasses"`
}

// ClassAvailability shows availability for a class
type ClassAvailability struct {
	ClassType    string `json:"classType"`
	Availability string `json:"availability"` // AVAILABLE-0045, WL12, etc.
	Fare         int    `json:"fare"`
	Date         string `json:"date"`
}

// BookingResponse represents the response after booking
type BookingResponse struct {
	PNR           string `json:"pnrNumber"`
	TransactionID string `json:"transactionId"`
	Status        string `json:"bookingStatus"`
	TotalFare     int    `json:"totalFare"`
	Error         string `json:"error,omitempty"`
	
	// Payment details
	PaymentStatus string `json:"paymentStatus,omitempty"`
	PaymentURI    string `json:"paymentUri,omitempty"` // For UPI deep link
}

// PNRStatus represents PNR enquiry response
type PNRStatus struct {
	PNR          string           `json:"pnrNumber"`
	TrainNo      string           `json:"trainNumber"`
	TrainName    string           `json:"trainName"`
	FromStation  string           `json:"source"`
	ToStation    string           `json:"destination"`
	JourneyDate  string           `json:"dateOfJourney"`
	Class        string           `json:"journeyClass"`
	ChartStatus  string           `json:"chartStatus"`
	Passengers   []PassengerStatus `json:"passengers"`
}

// PassengerStatus shows current status of each passenger
type PassengerStatus struct {
	Number        int    `json:"serialNo"`
	BookingStatus string `json:"bookingStatus"` // CNF, RAC, WL
	CurrentStatus string `json:"currentStatus"`
	Coach         string `json:"coach,omitempty"`
	Berth         string `json:"berth,omitempty"`
}

// Station represents a railway station
type Station struct {
	Code string `json:"stationCode"`
	Name string `json:"stationName"`
	City string `json:"city,omitempty"`
	State string `json:"state,omitempty"`
}
