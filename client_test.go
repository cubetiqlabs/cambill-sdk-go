package cambill_test

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	cambill "github.com/cubetiqlabs/cambill-sdk-go"
)

func TestAPIKeyValidationAndResourceIDGuard(t *testing.T) {
	if _, err := cambill.New("bad_key_123"); !errors.Is(err, cambill.ErrInvalidConfig) {
		t.Fatalf("expected ErrInvalidConfig for invalid API key prefix, got %v", err)
	}
	if _, err := cambill.New("khpay_live_ok", cambill.WithBaseURL("https://user:pass@cambill.cubis.tech")); !errors.Is(err, cambill.ErrInvalidConfig) {
		t.Fatalf("expected ErrInvalidConfig for embedded credentials, got %v", err)
	}

	client, err := cambill.New("khpay_test_abc123")
	if err != nil {
		t.Fatalf("New: %v", err)
	}

	for _, badID := range []string{"", ".", "..", "cus/123", "cus\\123", "cus%2f1", "cus 1"} {
		if _, err := client.Customers.Retrieve(context.Background(), badID); !errors.Is(err, cambill.ErrInvalidID) {
			t.Errorf("expected ErrInvalidID for %q, got %v", badID, err)
		}
	}
}

func TestIdempotencyKeyReusedAcrossRetries(t *testing.T) {
	var (
		mu       sync.Mutex
		seenKeys []string
	)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		seenKeys = append(seenKeys, r.Header.Get("Idempotency-Key"))
		attempt := len(seenKeys)
		mu.Unlock()

		if attempt < 2 {
			w.Header().Set("Retry-After", "0.01")
			w.Header().Set("x-trace-id", "tr_retry_1")
			w.WriteHeader(http.StatusTooManyRequests)
			_ = json.NewEncoder(w).Encode(cambill.ProblemBody{
				Title:  "Too Many Requests",
				Detail: "Slow down",
			})
			return
		}
		_ = json.NewEncoder(w).Encode(cambill.PaymentIntent{
			ID:       "pi_123",
			Object:   "payment_intent",
			Mode:     cambill.ModeTest,
			Amount:   500,
			Currency: cambill.CurrencyUSD,
			Status:   cambill.PaymentIntentRequiresPaymentMethod,
		})
	}))
	defer srv.Close()

	client, err := cambill.New("khpay_test_retry",
		cambill.WithBaseURL(srv.URL),
		cambill.WithMaxRetries(2),
	)
	if err != nil {
		t.Fatal(err)
	}

	pi, err := client.PaymentIntents.Create(context.Background(), cambill.PaymentIntentInput{
		Amount:   500,
		Currency: cambill.CurrencyUSD,
	})
	if err != nil {
		t.Fatalf("Create PaymentIntent: %v", err)
	}
	if pi.ID != "pi_123" {
		t.Fatalf("unexpected PaymentIntent: %+v", pi)
	}
	if len(seenKeys) != 2 || seenKeys[0] == "" || seenKeys[0] != seenKeys[1] {
		t.Fatalf("expected identical auto-generated Idempotency-Key across retries, got %v", seenKeys)
	}
}

func TestRedirectsAreRejected(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "https://evil.example.com/steal", http.StatusFound)
	}))
	defer srv.Close()

	client, _ := cambill.New("khpay_test_redir",
		cambill.WithBaseURL(srv.URL),
		cambill.WithMaxRetries(-1),
	)
	_, err := client.PaymentIntents.Retrieve(context.Background(), "pi_1")
	if err == nil {
		t.Fatal("expected redirect to be rejected")
	}
}

func TestResourcesCRUDAndSubscriptions(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("x-api-key") != "khpay_test_all" {
			t.Errorf("missing x-api-key header")
		}
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/v1/customers":
			if r.URL.Query().Get("email") != "a@example.com" || r.URL.Query().Get("limit") != "10" {
				t.Errorf("unexpected customer query: %s", r.URL.RawQuery)
			}
			_ = json.NewEncoder(w).Encode(cambill.Page[cambill.Customer]{
				Data:  []cambill.Customer{{ID: "cus_1", Name: "Alice"}},
				Total: 1, Page: 1, Limit: 10,
			})
		case r.Method == http.MethodPost && r.URL.Path == "/v1/invoices/inv_1/finalize":
			_ = json.NewEncoder(w).Encode(cambill.Invoice{
				ID: "inv_1", Status: cambill.InvoiceStatusOpen, Total: 1500, Currency: cambill.CurrencyUSD,
			})
		case r.Method == http.MethodPost && r.URL.Path == "/v1/subscriptions/sub_1/upgrade/preview":
			_ = json.NewEncoder(w).Encode(cambill.SubscriptionUpgradePreview{
				Currency: cambill.CurrencyUSD,
				Total:    2500,
			})
		case r.Method == http.MethodDelete && r.URL.Path == "/v1/tax_rates/txr_1":
			w.WriteHeader(http.StatusNoContent)
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()

	client, _ := cambill.New("khpay_test_all", cambill.WithBaseURL(srv.URL), cambill.WithTimeout(5*time.Second))
	ctx := context.Background()

	page, err := client.Customers.List(ctx, &cambill.CustomerListParams{
		ListParams: cambill.ListParams{Limit: 10},
		Email:      "a@example.com",
	})
	if err != nil || len(page.Data) != 1 || page.Data[0].ID != "cus_1" {
		t.Fatalf("Customers.List: %+v err=%v", page, err)
	}

	inv, err := client.Invoices.Finalize(ctx, "inv_1")
	if err != nil || inv.Status != cambill.InvoiceStatusOpen {
		t.Fatalf("Invoices.Finalize: %+v err=%v", inv, err)
	}

	preview, err := client.Subscriptions.PreviewUpgrade(ctx, "sub_1", cambill.SubscriptionUpgradeInput{
		Items: []cambill.SubscriptionItem{{Price: "price_pro", Quantity: 1}},
	})
	if err != nil || preview.Total != 2500 {
		t.Fatalf("Subscriptions.PreviewUpgrade: %+v err=%v", preview, err)
	}

	if err := client.TaxRates.Delete(ctx, "txr_1"); err != nil {
		t.Fatalf("TaxRates.Delete: %v", err)
	}
}

func TestPortalToken(t *testing.T) {
	var seen []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		seen = append(seen, r.Method+" "+r.URL.Path)
		if r.Method == http.MethodDelete {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		w.WriteHeader(http.StatusCreated)
		_ = json.NewEncoder(w).Encode(cambill.PortalToken{Object: "portal_token", Customer: "cus_1", Active: true, Link: "https://x/portal/t"})
	}))
	defer srv.Close()
	c, err := cambill.New("khpay_test_all", cambill.WithBaseURL(srv.URL))
	if err != nil {
		t.Fatal(err)
	}
	made, err := c.Customers.CreatePortalToken(context.Background(), "cus_1")
	if err != nil || made.Link != "https://x/portal/t" {
		t.Fatalf("create: %v %+v", err, made)
	}
	if err := c.Customers.RevokePortalToken(context.Background(), "cus_1"); err != nil {
		t.Fatal(err)
	}
	if len(seen) != 2 || seen[0] != "POST /v1/customers/cus_1/portal-token" || seen[1] != "DELETE /v1/customers/cus_1/portal-token" {
		t.Fatalf("calls: %v", seen)
	}
}

func TestSubscriptionAdvance(t *testing.T) {
	var seen string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		seen = r.Method + " " + r.URL.Path
		_ = json.NewEncoder(w).Encode(cambill.Subscription{ID: "sub_1"})
	}))
	defer srv.Close()
	c, err := cambill.New("khpay_test_all", cambill.WithBaseURL(srv.URL))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := c.Subscriptions.Advance(context.Background(), "sub_1"); err != nil || seen != "POST /v1/subscriptions/sub_1/advance" {
		t.Fatalf("advance: %v %q", err, seen)
	}
}

func TestPaymentIntentQRMethod(t *testing.T) {
	var sent map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewDecoder(r.Body).Decode(&sent)
		_ = json.NewEncoder(w).Encode(cambill.PaymentIntent{ID: "pi_1", QRError: "not enabled"})
	}))
	defer srv.Close()
	c, err := cambill.New("khpay_test_all", cambill.WithBaseURL(srv.URL))
	if err != nil {
		t.Fatal(err)
	}
	pi, err := c.PaymentIntents.Create(context.Background(), cambill.PaymentIntentInput{Amount: 100, Currency: cambill.CurrencyUSD, QRMethod: "aba_link"})
	if err != nil || sent["qr_method"] != "aba_link" || pi.QRError != "not enabled" {
		t.Fatalf("%v %v %+v", err, sent, pi)
	}
}

func TestPaymentIntentReissue(t *testing.T) {
	var sent map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewDecoder(r.Body).Decode(&sent)
		_, _ = w.Write([]byte(`{"id":"pi_1","reused":true,"warning":"already used"}`))
	}))
	defer srv.Close()
	c, err := cambill.New("khpay_test_all", cambill.WithBaseURL(srv.URL))
	if err != nil {
		t.Fatal(err)
	}
	pi, err := c.PaymentIntents.Create(context.Background(), cambill.PaymentIntentInput{Amount: 100, Currency: cambill.CurrencyUSD, ExternalID: "order_1", Reissue: true})
	if err != nil || sent["reissue"] != true || !pi.Reused || pi.Warning != "already used" {
		t.Fatalf("%v %v %+v", err, sent, pi)
	}
}

func TestOpenDataAndTerms(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/v1/opendata/days" {
			_, _ = w.Write([]byte(`{"data":["2026-01-02","2026-01-01"]}`))
			return
		}
		if r.URL.Query().Get("day") != "2026-01-01" || r.URL.Query().Get("mode") != "test" {
			t.Errorf("query: %s", r.URL.RawQuery)
		}
		_, _ = w.Write([]byte(`{"mode":"test","day":"2026-01-01","agents":{"connections":7,"tools":[{"tool":"whoami","calls":9}]}}`))
	}))
	defer srv.Close()
	o := &cambill.OpenDataOptions{BaseURL: srv.URL, Mode: cambill.OpenDataTest, Day: "2026-01-01"}
	d, err := cambill.GetOpenData(context.Background(), o)
	if err != nil || d.Agents == nil || d.Agents.Connections != 7 || d.Agents.Tools[0].Calls != 9 {
		t.Fatalf("open data: %+v %v", d, err)
	}
	days, err := cambill.ListOpenDataDays(context.Background(), &cambill.OpenDataOptions{BaseURL: srv.URL})
	if err != nil || len(days) != 2 {
		t.Fatalf("days: %v %v", days, err)
	}
	if _, err := cambill.GetOpenData(context.Background(), &cambill.OpenDataOptions{Day: "x"}); err == nil {
		t.Fatal("bad day accepted")
	}
	b, _ := json.Marshal(cambill.InvoiceInput{Currency: "USD", PaymentTerms: "net_30", Terms: []cambill.InvoiceTerm{{Label: "a", BPS: 10000}}})
	if !strings.Contains(string(b), `"payment_terms":"net_30"`) || !strings.Contains(string(b), `"bps":10000`) {
		t.Fatalf("terms json: %s", b)
	}
}

// A caller's http.Client follows redirects by default, and Go forwards custom
// headers across hosts, so the SDK must stop it or the key leaks.
func TestCustomHTTPClientNeverForwardsTheKey(t *testing.T) {
	var leaked bool
	other := httptest.NewServer(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		leaked = leaked || r.Header.Get("x-api-key") != ""
	}))
	defer other.Close()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, other.URL, http.StatusFound)
	}))
	defer srv.Close()

	custom := &http.Client{}
	c, err := cambill.New("khpay_test_redir", cambill.WithBaseURL(srv.URL), cambill.WithMaxRetries(-1), cambill.WithHTTPClient(custom))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := c.PaymentIntents.Retrieve(context.Background(), "pi_1"); err == nil {
		t.Error("expected the redirect to be rejected")
	}
	if leaked {
		t.Error("the API key reached the redirect's host")
	}
	if custom.CheckRedirect != nil {
		t.Error("the caller's client was changed")
	}
}

// Zero and [] mean something to the API, so they must be sent when set.
func TestZeroValuesThatMeanSomethingAreSent(t *testing.T) {
	zero := 0
	for _, tc := range []struct {
		in   any
		want string
	}{
		{cambill.SubscriptionInput{DaysUntilDue: &zero}, `{"days_until_due":0}`},
		{cambill.SubscriptionInput{}, `{}`},
		{cambill.InvoiceLineInput{Quantity: 1, TaxRates: []string{}}, `{"quantity":1,"tax_rates":[]}`},
		{cambill.InvoiceLineInput{Quantity: 1}, `{"quantity":1}`},
		{cambill.CouponUpdate{Products: []string{}}, `{"products":[]}`},
		{cambill.CouponUpdate{}, `{}`},
	} {
		got, err := json.Marshal(tc.in)
		if err != nil || string(got) != tc.want {
			t.Errorf("got %s, want %s (%v)", got, tc.want, err)
		}
	}
}

func TestCouponRedemptionDiscount(t *testing.T) {
	var got cambill.CouponRedemption
	if err := json.Unmarshal([]byte(`{"invoice":"inv_1","discount":500,"total":4500,"redeemed_at":null}`), &got); err != nil || got.Discount != 500 {
		t.Fatalf("%+v %v", got, err)
	}
}

func TestSubscriptionEventData(t *testing.T) {
	const sub = `"id":"sub_1","customer":"cus_1","customer_details":{"id":"cus_1","external_id":"user_42"},"items":[{"price":"price_1","quantity":1,"product":{"id":"prod_1","external_id":"plan_pro"}}]`
	evt := &cambill.Event{Data: json.RawMessage(`{` + sub + `,"subscription":"sub_1","invoice":"inv_1","invoice_details":{"total":900}}`)}
	made, err := cambill.DecodeEventData[cambill.SubscriptionInvoiceCreatedData](evt)
	if err != nil || made.ID != "sub_1" || made.InvoiceDetails.Total != 900 || made.CustomerDetails.ExternalID != "user_42" || made.Items[0].Product.ExternalID != "plan_pro" {
		t.Fatalf("invoice_created: %+v %v", made, err)
	}
	evt.Data = json.RawMessage(`{` + sub + `,"past_due_invoice":{"id":"inv_1","total":900,"due_at":null}}`)
	if due, err := cambill.DecodeEventData[cambill.SubscriptionPastDueData](evt); err != nil || due.PastDueInvoice.Total != 900 {
		t.Fatalf("past_due: %+v %v", due, err)
	}
	evt.Data = json.RawMessage(`{` + sub + `,"upgrade_invoice":{"id":"inv_1","total":900}}`)
	if up, err := cambill.DecodeEventData[cambill.SubscriptionUpgradeData](evt); err != nil || up.UpgradeInvoice.Total != 900 {
		t.Fatalf("upgraded: %+v %v", up, err)
	}
	evt.Data = json.RawMessage(`{"id":"inv_1","installment":{"installment":1,"of":2,"amount":450}}`)
	if inst, err := cambill.DecodeEventData[cambill.InvoiceInstallmentPaidData](evt); err != nil || inst.Installment.Of != 2 {
		t.Fatalf("installment_paid: %+v %v", inst, err)
	}
}
