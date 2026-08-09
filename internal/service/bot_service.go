package service

import (
	"context"
	"errors"
	"fmt"
	"log"
	"strconv"
	"strings"
	"sync"

	"github.com/jackc/pgx/v5"

	"github.com/google/uuid"

	"github.com/esuEdu/whatsapp-food-bot/internal/domain"
	"github.com/esuEdu/whatsapp-food-bot/internal/repository"
	"github.com/esuEdu/whatsapp-food-bot/internal/whatsapp"
)

type step int

const (
	stepSelectingItem step = iota
	stepSelectingQty
	stepTypingQty
	stepConfirming
)

type session struct {
	step         step
	customer     *domain.Customer
	selectedItem *domain.MenuItem
	quantity     int
}

type BotService struct {
	wa        *whatsapp.Client
	customers *repository.CustomerRepository
	menu      *repository.MenuItemRepository
	orders    *repository.OrderRepository
	sessions  sync.Map
}

func NewBotService(
	wa *whatsapp.Client,
	customers *repository.CustomerRepository,
	menu *repository.MenuItemRepository,
	orders *repository.OrderRepository,
) *BotService {
	return &BotService{
		wa:        wa,
		customers: customers,
		menu:      menu,
		orders:    orders,
	}
}

func (s *BotService) HandleMessage(ctx context.Context, msg whatsapp.Message, contactName string) error {
	phone := msg.From

	customer, err := s.resolveCustomer(ctx, phone, contactName)
	if err != nil {
		return fmt.Errorf("resolve customer: %w", err)
	}

	raw, _ := s.sessions.Load(phone)
	sess, ok := raw.(*session)
	if !ok {
		return s.startFlow(ctx, phone, customer)
	}

	switch sess.step {
	case stepSelectingItem:
		return s.handleItemSelection(ctx, phone, sess, msg)
	case stepSelectingQty:
		return s.handleQtyButton(ctx, phone, sess, msg)
	case stepTypingQty:
		return s.handleQtyText(ctx, phone, sess, msg)
	case stepConfirming:
		return s.handleConfirmation(ctx, phone, sess, msg)
	default:
		return s.startFlow(ctx, phone, customer)
	}
}

func (s *BotService) NotifyStatusUpdate(ctx context.Context, to string, status domain.OrderStatus) error {
	var text string
	switch status {
	case domain.OrderStatusConfirmed:
		text = "Your order has been confirmed! We are preparing it now."
	case domain.OrderStatusPreparing:
		text = "Your order is being prepared."
	case domain.OrderStatusReady:
		text = "Your order is ready and will be delivered soon."
	case domain.OrderStatusDelivered:
		text = "Your order has been delivered. Enjoy your meal!"
	case domain.OrderStatusCancelled:
		text = "Your order has been cancelled."
	default:
		return nil
	}
	return s.wa.SendText(ctx, to, text)
}

func (s *BotService) resolveCustomer(ctx context.Context, phone, name string) (*domain.Customer, error) {
	customer, err := s.customers.GetByPhone(ctx, phone)
	if err == nil {
		return customer, nil
	}

	if !errors.Is(err, pgx.ErrNoRows) {
		return nil, err
	}

	if strings.TrimSpace(name) == "" {
		name = "Customer"
	}

	customer, err = domain.NewCustomer(name, "", phone)
	if err != nil {
		return nil, err
	}

	if err := s.customers.Create(ctx, customer); err != nil {
		return nil, err
	}

	return customer, nil
}

func (s *BotService) startFlow(ctx context.Context, phone string, customer *domain.Customer) error {
	items, err := s.menu.List(ctx, 10, 0)
	if err != nil {
		return s.sendError(ctx, phone, err)
	}

	rows := make([]whatsapp.Row, len(items))
	for i, item := range items {
		rows[i] = whatsapp.Row{
			ID:          item.ID.String(),
			Title:       truncate(item.Name, 24),
			Description: fmt.Sprintf("$%.2f - %s", item.Price, truncate(item.Description, 60)),
		}
	}

	greeting := fmt.Sprintf("Hello, %s! Welcome to our restaurant.", customer.Name)
	if err := s.wa.SendText(ctx, phone, greeting); err != nil {
		return err
	}

	err = s.wa.SendList(ctx, phone,
		"Our Menu",
		"Choose an item from our menu to get started.",
		"Prices include taxes.",
		"View Menu",
		[]whatsapp.Section{{Title: "Items", Rows: rows}},
	)
	if err != nil {
		return err
	}

	s.sessions.Store(phone, &session{
		step:     stepSelectingItem,
		customer: customer,
	})

	return nil
}

func (s *BotService) handleItemSelection(ctx context.Context, phone string, sess *session, msg whatsapp.Message) error {
	if msg.Type != whatsapp.MessageTypeInteractive ||
		msg.Interactive == nil ||
		msg.Interactive.Type != whatsapp.InteractiveReplyTypeList {
		return s.wa.SendText(ctx, phone, "Please select an item from the menu list.")
	}

	itemID := msg.Interactive.ListReply.ID
	item, err := s.menu.Get(ctx, itemID)
	if err != nil {
		return s.sendError(ctx, phone, err)
	}

	sess.selectedItem = item

	if item.Image != "" {
		if err := s.wa.SendImage(ctx, phone, item.Image, item.Name); err != nil {
			log.Printf("send item image: %v", err)
		}
	}

	err = s.wa.SendButtons(ctx, phone,
		fmt.Sprintf("How many %s would you like?", item.Name),
		[]whatsapp.Button{
			{Type: "reply", Reply: whatsapp.ButtonReply{ID: "qty_1", Title: "1"}},
			{Type: "reply", Reply: whatsapp.ButtonReply{ID: "qty_2", Title: "2"}},
			{Type: "reply", Reply: whatsapp.ButtonReply{ID: "qty_custom", Title: "Other quantity"}},
		},
	)
	if err != nil {
		return err
	}

	sess.step = stepSelectingQty
	s.sessions.Store(phone, sess)

	return nil
}

func (s *BotService) handleQtyButton(ctx context.Context, phone string, sess *session, msg whatsapp.Message) error {
	if msg.Type != whatsapp.MessageTypeInteractive ||
		msg.Interactive == nil ||
		msg.Interactive.Type != whatsapp.InteractiveReplyTypeButton {
		return s.wa.SendText(ctx, phone, "Please use the buttons to select a quantity.")
	}

	switch msg.Interactive.ButtonReply.ID {
	case "qty_1":
		sess.quantity = 1
	case "qty_2":
		sess.quantity = 2
	case "qty_custom":
		sess.step = stepTypingQty
		s.sessions.Store(phone, sess)
		return s.wa.SendText(ctx, phone,
			"Please type the quantity you want (a whole number between 1 and 20).")
	default:
		return s.wa.SendText(ctx, phone, "Please use the buttons to select a quantity.")
	}

	return s.sendConfirmationPrompt(ctx, phone, sess)
}

func (s *BotService) handleQtyText(ctx context.Context, phone string, sess *session, msg whatsapp.Message) error {
	if msg.Type != whatsapp.MessageTypeText || msg.Text == nil {
		return s.wa.SendText(ctx, phone,
			"Please type a whole number between 1 and 20.")
	}

	qty, err := strconv.Atoi(strings.TrimSpace(msg.Text.Body))
	if err != nil || qty < 1 || qty > 20 {
		return s.wa.SendText(ctx, phone,
			"That doesn't look right. Please type a whole number between 1 and 20.")
	}

	sess.quantity = qty
	return s.sendConfirmationPrompt(ctx, phone, sess)
}

func (s *BotService) sendConfirmationPrompt(ctx context.Context, phone string, sess *session) error {
	item := sess.selectedItem
	total := float64(sess.quantity) * item.Price

	body := fmt.Sprintf("%dx %s at $%.2f each.\nTotal: $%.2f\n\nConfirm your order?",
		sess.quantity, item.Name, item.Price, total)

	err := s.wa.SendButtons(ctx, phone, body,
		[]whatsapp.Button{
			{Type: "reply", Reply: whatsapp.ButtonReply{ID: "order_confirm", Title: "Confirm"}},
			{Type: "reply", Reply: whatsapp.ButtonReply{ID: "order_cancel", Title: "Cancel"}},
		},
	)
	if err != nil {
		return err
	}

	sess.step = stepConfirming
	s.sessions.Store(phone, sess)

	return nil
}

func (s *BotService) handleConfirmation(ctx context.Context, phone string, sess *session, msg whatsapp.Message) error {
	if msg.Type != whatsapp.MessageTypeInteractive ||
		msg.Interactive == nil ||
		msg.Interactive.Type != whatsapp.InteractiveReplyTypeButton {
		return s.wa.SendText(ctx, phone, "Please use the buttons to confirm or cancel.")
	}

	switch msg.Interactive.ButtonReply.ID {
	case "order_confirm":
		return s.placeOrder(ctx, phone, sess)
	case "order_cancel":
		s.sessions.Delete(phone)
		return s.wa.SendText(ctx, phone, "Order cancelled. Send us a message any time to start a new order.")
	default:
		return s.wa.SendText(ctx, phone, "Please use the buttons to confirm or cancel.")
	}
}

func (s *BotService) placeOrder(ctx context.Context, phone string, sess *session) error {
	orderItem, err := domain.NewOrderItem(
		uuid.Nil,
		sess.selectedItem.ID,
		sess.quantity,
		sess.selectedItem.Price,
	)
	if err != nil {
		return s.sendError(ctx, phone, err)
	}

	order, err := domain.NewOrder(sess.customer.ID, []domain.OrderItem{*orderItem})
	if err != nil {
		return s.sendError(ctx, phone, err)
	}

	if err := s.orders.Create(ctx, order); err != nil {
		return s.sendError(ctx, phone, err)
	}

	s.sessions.Delete(phone)

	return s.wa.SendText(ctx, phone,
		fmt.Sprintf("Your order has been placed! We will notify you as it progresses."))
}

func (s *BotService) sendError(ctx context.Context, phone string, err error) error {
	log.Printf("bot error for %s: %v", phone, err)
	s.sessions.Delete(phone)
	_ = s.wa.SendText(ctx, phone, "Something went wrong. Please send us a message to try again.")
	return err
}

func truncate(s string, max int) string {
	if len(s) <= max {
		return s
	}
	return s[:max-1] + "…"
}
