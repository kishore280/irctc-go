package main

import (
	"flag"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/kishore280/irctc-go/internal/client"
	"github.com/kishore280/irctc-go/internal/models"
)

func main() {
	// Command line flags
	userID := flag.String("user", "", "IRCTC User ID")
	password := flag.String("pass", "", "IRCTC Password")
	action := flag.String("action", "login", "Action: login, search, book, pnr")

	// Search flags
	from := flag.String("from", "", "From station code (e.g., NDLS)")
	to := flag.String("to", "", "To station code (e.g., BCT)")
	date := flag.String("date", "", "Journey date (DD-MM-YYYY)")
	class := flag.String("class", "SL", "Travel class (1A, 2A, 3A, SL, CC, 2S)")
	quota := flag.String("quota", "GN", "Quota (GN, TQ, PT)")

	// PNR flag
	pnr := flag.String("pnr", "", "PNR number for status check")

	flag.Parse()

	// Validate required flags
	if *userID == "" || *password == "" {
		fmt.Println("❌ Error: IRCTC credentials required")
		fmt.Println("\nUsage:")
		flag.PrintDefaults()
		fmt.Println("\nExamples:")
		fmt.Println("  Login:  irctc-go -user YOUR_ID -pass YOUR_PASS -action login")
		fmt.Println("  Search: irctc-go -user YOUR_ID -pass YOUR_PASS -action search -from NDLS -to BCT -date 01-01-2026")
		fmt.Println("  PNR:    irctc-go -user YOUR_ID -pass YOUR_PASS -action pnr -pnr 1234567890")
		os.Exit(1)
	}

	// Create client
	irctc, err := client.NewClient(*userID, *password)
	if err != nil {
		fmt.Printf("❌ Failed to create client: %v\n", err)
		os.Exit(1)
	}

	fmt.Println("🚂 IRCTC Go Client")
	fmt.Println("==================")

	switch *action {
	case "login":
		actionLogin(irctc)

	case "search":
		if *from == "" || *to == "" || *date == "" {
			fmt.Println("❌ Search requires -from, -to, and -date flags")
			os.Exit(1)
		}
		actionSearch(irctc, *from, *to, *date, *class, *quota)

	case "book":
		actionBook(irctc)

	case "pnr":
		if *pnr == "" {
			fmt.Println("❌ PNR check requires -pnr flag")
			os.Exit(1)
		}
		actionPNR(irctc, *pnr)

	default:
		fmt.Printf("❌ Unknown action: %s\n", *action)
		os.Exit(1)
	}
}

func actionLogin(irctc *client.IRCTCClient) {
	fmt.Println("\n🔐 Starting login flow...")
	
	if err := irctc.LoginInteractive(); err != nil {
		fmt.Printf("❌ Login failed: %v\n", err)
		os.Exit(1)
	}

	fmt.Println("✅ Login successful!")
	fmt.Printf("   Token: %s...\n", irctc.GetBearerToken()[:20])
}

func actionSearch(irctc *client.IRCTCClient, from, to, date, class, quota string) {
	// First login
	fmt.Println("\n🔐 Please login first...")
	if err := irctc.LoginInteractive(); err != nil {
		fmt.Printf("❌ Login failed: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("\n🔍 Searching trains from %s to %s on %s...\n", from, to, date)

	req := models.TrainSearchRequest{
		FromStation: from,
		ToStation:   to,
		JourneyDate: date,
		Class:       class,
		Quota:       quota,
	}

	trains, err := irctc.SearchTrains(req)
	if err != nil {
		fmt.Printf("❌ Search failed: %v\n", err)
		os.Exit(1)
	}

	if len(trains) == 0 {
		fmt.Println("📭 No trains found for this route/date")
		return
	}

	fmt.Printf("\n📋 Found %d trains:\n", len(trains))
	fmt.Println(strings.Repeat("─", 80))
	fmt.Printf("%-8s %-25s %-8s %-8s %-10s\n", "Train#", "Name", "Depart", "Arrive", "Duration")
	fmt.Println(strings.Repeat("─", 80))

	for _, train := range trains {
		fmt.Printf("%-8s %-25s %-8s %-8s %-10s\n",
			train.TrainNo,
			truncate(train.TrainName, 25),
			train.DepartTime,
			train.ArrivalTime,
			train.Duration,
		)
		
		// Show availability for each class
		for _, avl := range train.Classes {
			fmt.Printf("         └─ %s: %s (₹%d)\n", avl.ClassType, avl.Availability, avl.Fare)
		}
	}
}

func actionBook(irctc *client.IRCTCClient) {
	fmt.Println("\n📝 Interactive Booking")
	fmt.Println("=====================")
	
	// First login
	if err := irctc.LoginInteractive(); err != nil {
		fmt.Printf("❌ Login failed: %v\n", err)
		os.Exit(1)
	}

	// Get booking details from user
	var trainNo, from, to, date, class, quota, mobile, upiID string
	
	fmt.Print("Train Number: ")
	fmt.Scanln(&trainNo)
	
	fmt.Print("From Station Code: ")
	fmt.Scanln(&from)
	
	fmt.Print("To Station Code: ")
	fmt.Scanln(&to)
	
	fmt.Print("Journey Date (YYYYMMDD): ")
	fmt.Scanln(&date)
	
	fmt.Print("Class (2A/3A/SL/CC/2S): ")
	fmt.Scanln(&class)
	
	fmt.Print("Quota (GN/TQ/PT): ")
	fmt.Scanln(&quota)
	
	fmt.Print("Mobile Number: ")
	fmt.Scanln(&mobile)
	
	fmt.Print("UPI ID (or 'wallet' for IRCTC wallet): ")
	fmt.Scanln(&upiID)

	// Get passenger details
	var numPassengers int
	fmt.Print("Number of passengers (1-6): ")
	fmt.Scanln(&numPassengers)

	passengers := make([]models.Passenger, numPassengers)
	for i := 0; i < numPassengers; i++ {
		fmt.Printf("\n--- Passenger %d ---\n", i+1)
		
		fmt.Print("Name: ")
		fmt.Scanln(&passengers[i].Name)
		
		fmt.Print("Age: ")
		fmt.Scanln(&passengers[i].Age)
		
		fmt.Print("Gender (M/F/T): ")
		fmt.Scanln(&passengers[i].Gender)
		
		fmt.Print("Berth Preference (LB/MB/UB/SL/SU or leave empty): ")
		fmt.Scanln(&passengers[i].Berth)
	}

	// Build booking request
	paymentType := "UPI"
	if upiID == "wallet" {
		paymentType = "WALLET"
		upiID = ""
	}

	req := models.BookingRequest{
		TrainNo:     trainNo,
		FromStation: from,
		ToStation:   to,
		JourneyDate: date,
		Class:       class,
		Quota:       quota,
		Mobile:      mobile,
		Passengers:  passengers,
		PaymentType: paymentType,
		UPIID:       upiID,
	}

	fmt.Println("\n🎫 Initiating booking...")
	
	result, err := irctc.Book(req)
	if err != nil {
		fmt.Printf("❌ Booking failed: %v\n", err)
		os.Exit(1)
	}

	if result.PaymentURI != "" {
		fmt.Printf("\n💳 Complete payment using UPI:\n")
		fmt.Printf("   UPI URI: %s\n", result.PaymentURI)
	}

	// Wait for payment
	fmt.Println("\n⏳ Waiting for payment (3 minutes timeout)...")
	finalResult, err := irctc.WaitForPayment(result.TransactionID, 3*time.Minute)
	if err != nil {
		fmt.Printf("❌ Payment failed: %v\n", err)
		os.Exit(1)
	}

	fmt.Println("\n✅ Booking successful!")
	fmt.Printf("   PNR: %s\n", finalResult.PNR)
	fmt.Printf("   Status: %s\n", finalResult.Status)
	fmt.Printf("   Total Fare: ₹%d\n", finalResult.TotalFare)
}

func actionPNR(irctc *client.IRCTCClient, pnrNum string) {
	// First login
	if err := irctc.LoginInteractive(); err != nil {
		fmt.Printf("❌ Login failed: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("\n🔍 Checking PNR: %s\n", pnrNum)

	status, err := irctc.GetPNRStatus(pnrNum)
	if err != nil {
		fmt.Printf("❌ PNR check failed: %v\n", err)
		os.Exit(1)
	}

	fmt.Println("\n📋 PNR Status:")
	fmt.Println(strings.Repeat("─", 50))
	fmt.Printf("PNR:       %s\n", status.PNR)
	fmt.Printf("Train:     %s - %s\n", status.TrainNo, status.TrainName)
	fmt.Printf("Route:     %s → %s\n", status.FromStation, status.ToStation)
	fmt.Printf("Date:      %s\n", status.JourneyDate)
	fmt.Printf("Class:     %s\n", status.Class)
	fmt.Printf("Chart:     %s\n", status.ChartStatus)
	fmt.Println(strings.Repeat("─", 50))
	
	fmt.Println("\nPassengers:")
	for _, p := range status.Passengers {
		coach := ""
		if p.Coach != "" {
			coach = fmt.Sprintf(" (%s/%s)", p.Coach, p.Berth)
		}
		fmt.Printf("  %d. %s → %s%s\n", p.Number, p.BookingStatus, p.CurrentStatus, coach)
	}
}

// Helper functions
func truncate(s string, maxLen int) string {
	if len(s) <= maxLen {
		return s
	}
	return s[:maxLen-3] + "..."
}
