package main

import (
	"log"
	"net/http"
	"os"

	cambill "github.com/cubetiqlabs/cambill-sdk-go"
)

func main() {
	secret := os.Getenv(cambill.EnvWebhookSecret)
	if secret == "" {
		log.Fatal("CAMBILL_WEBHOOK_SECRET is required")
	}

	mux := http.NewServeMux()
	mux.HandleFunc("POST /webhooks/cambill", func(w http.ResponseWriter, r *http.Request) {
		evt, err := cambill.VerifyHTTPRequest(r, secret, nil)
		if err != nil {
			http.Error(w, "invalid webhook signature", http.StatusBadRequest)
			return
		}

		switch evt.Type {
		case cambill.EventPaymentIntentSucceeded:
			pi, err := cambill.DecodeEventData[cambill.PaymentIntent](evt)
			if err != nil {
				http.Error(w, "invalid event data", http.StatusBadRequest)
				return
			}
			log.Printf("Payment succeeded: id=%s amount=%d %s", pi.ID, pi.Amount, pi.Currency)
		case cambill.EventInvoicePaid:
			inv, err := cambill.DecodeEventData[cambill.Invoice](evt)
			if err != nil {
				http.Error(w, "invalid event data", http.StatusBadRequest)
				return
			}
			log.Printf("Invoice paid: id=%s number=%s total=%d %s", inv.ID, inv.Number, inv.Total, inv.Currency)
		default:
			log.Printf("Received event: %s (%s)", evt.Type, evt.ID)
		}

		w.WriteHeader(http.StatusOK)
	})

	log.Println("Listening on :8080")
	log.Fatal(http.ListenAndServe(":8080", mux))
}
