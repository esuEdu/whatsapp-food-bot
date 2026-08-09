package handler

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"time"

	"github.com/esuEdu/whatsapp-food-bot/internal/service"
	"github.com/esuEdu/whatsapp-food-bot/internal/whatsapp"
)

type WebhookHandler struct {
	verifyToken string
	bot         *service.BotService
}

func NewWebhookHandler(verifyToken string, bot *service.BotService) *WebhookHandler {
	return &WebhookHandler{verifyToken: verifyToken, bot: bot}
}

func (h *WebhookHandler) Verify(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	if q.Get("hub.mode") == "subscribe" && q.Get("hub.verify_token") == h.verifyToken {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(q.Get("hub.challenge")))
		return
	}
	http.Error(w, "forbidden", http.StatusForbidden)
}

func (h *WebhookHandler) Receive(w http.ResponseWriter, r *http.Request) {
	var payload whatsapp.WebhookPayload
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}

	// Meta expects a fast 200 — process asynchronously
	w.WriteHeader(http.StatusOK)

	// The request context is cancelled once this handler returns, so give the
	// background processing its own context with a bounded lifetime.
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()

		for _, entry := range payload.Entry {
			for _, change := range entry.Changes {
				if change.Field != "messages" {
					continue
				}
				val := change.Value

				nameByWaID := make(map[string]string, len(val.Contacts))
				for _, c := range val.Contacts {
					nameByWaID[c.WaID] = c.Profile.Name
				}

				for _, msg := range val.Messages {
					if err := h.bot.HandleMessage(ctx, msg, nameByWaID[msg.From]); err != nil {
						log.Printf("handle message from %s: %v", msg.From, err)
					}
				}
			}
		}
	}()
}
