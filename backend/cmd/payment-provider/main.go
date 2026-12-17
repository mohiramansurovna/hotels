package main

import (
	"bytes"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"html/template"
	"log"
	"net/http"
	"os"
	"time"
)

var page = template.Must(template.New("page").Parse(`<!doctype html>
<meta charset="utf-8">
<title>FakeProvider</title>
<body style="font-family: sans-serif; text-align: center; margin-top: 80px">
<h1>FakeProvider</h1>
{{if .Message}}
<p>{{.Message}}</p>
{{else}}
<p>Order {{.OrderID}}</p>
<form method="post">
  <input type="hidden" name="order_id" value="{{.OrderID}}">
  <button formaction="/pay">Pay</button>
  <button formaction="/not-pay">Not pay</button>
</form>
{{end}}
`))

type view struct {
	OrderID string
	Message string
}

var (
	callbackURL = os.Getenv("CALLBACK_URL")
	secret      = os.Getenv("WEBHOOK_SECRET")
	client      = &http.Client{Timeout: 5 * time.Second}
)

func main() {
	if callbackURL == "" || secret == "" {
		log.Fatal("CALLBACK_URL and WEBHOOK_SECRET are required")
	}

	http.HandleFunc("GET /{$}", checkout)
	http.HandleFunc("POST /pay", pay)
	http.HandleFunc("POST /not-pay", notPay)

	log.Println("fake provider listening on :8081")
	log.Fatal(http.ListenAndServe(":8081", nil))
}

func checkout(w http.ResponseWriter, r *http.Request) {
	orderID := r.URL.Query().Get("order_id")
	if orderID == "" {
		http.Error(w, "order_id is required", http.StatusBadRequest)
		return
	}
	render(w, view{OrderID: orderID})
}

func pay(w http.ResponseWriter, r *http.Request) {
	if err := notify(r.FormValue("order_id")); err != nil {
		log.Printf("callback: %v", err)
		render(w, view{Message: "Payment failed. Go back and try again."})
		return
	}
	render(w, view{Message: "Paid. You can close this tab."})
}

func notPay(w http.ResponseWriter, r *http.Request) {
	render(w, view{Message: "Not paid. You can close this tab."})
}

func notify(orderID string) error {
	body, err := json.Marshal(map[string]string{"orderId": orderID, "status": "paid"})
	if err != nil {
		return err
	}

	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write(body)

	req, err := http.NewRequest(http.MethodPost, callbackURL, bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Signature", hex.EncodeToString(mac.Sum(nil)))

	res, err := client.Do(req)
	if err != nil {
		return err
	}
	defer func() {
		if err := res.Body.Close(); err != nil {
			log.Fatal(err)
		}
	}()

	if res.StatusCode != http.StatusOK {
		return fmt.Errorf("backend returned %d", res.StatusCode)
	}
	return nil
}

func render(w http.ResponseWriter, v view) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := page.Execute(w, v); err != nil {
		log.Printf("render: %v", err)
	}
}
