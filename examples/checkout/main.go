package main

import (
	"context"
	"fmt"
	"log"

	cambill "github.com/cubetiqlabs/cambill-sdk-go"
)

func main() {
	ctx := context.Background()

	// Reads CAMBILL_API_KEY (khpay_test_... or khpay_live_...) and optional CAMBILL_BASE_URL.
	client, err := cambill.NewFromEnv()
	if err != nil {
		log.Fatal(err)
	}

	// Create a $12.50 USD PaymentIntent (amounts are in minor units: USD cents / KHR riel).
	pi, err := client.PaymentIntents.Create(ctx, cambill.PaymentIntentInput{
		Amount:      1250,
		Currency:    cambill.CurrencyUSD,
		ExternalID:  "order_1001",
		Description: "Pro subscription checkout",
		ExpiresIn:   30,
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("PaymentIntent %s (%s)\nPayment Link: %s\n", pi.ID, pi.Status, pi.PaymentLink)

	if pi.QRString != "" {
		qrURL, err := cambill.KHQRImageURL(pi.QRString, &cambill.KHQROptions{Format: cambill.KHQRFormatPNG})
		if err != nil {
			log.Fatal(err)
		}
		fmt.Printf("KHQR PNG URL: %s\n", qrURL)
	}
}
