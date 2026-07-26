package handler

import (
	"net/http"
)

type WebhookHandler struct {
	verifyToken string
}

func NewWebhookHandler(verifyToken string) *WebhookHandler {
	return &WebhookHandler{verifyToken: verifyToken}
}

// Verify handles the GET challenge sent by Meta when registering the webhook.
func (h *WebhookHandler) Verify(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	if q.Get("hub.mode") == "subscribe" && q.Get("hub.verify_token") == h.verifyToken {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(q.Get("hub.challenge")))
		return
	}
	http.Error(w, "forbidden", http.StatusForbidden)
}

// Receive handles inbound message events posted by Meta.
func (h *WebhookHandler) Receive(w http.ResponseWriter, r *http.Request) {
	// TODO: parse body, dispatch to bot service
	w.WriteHeader(http.StatusOK)
}
