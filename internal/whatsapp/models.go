package whatsapp

type WebhookPayload struct {
	Object string  `json:"object"`
	Entry  []Entry `json:"entry"`
}

type Entry struct {
	ID      string   `json:"id"`
	Changes []Change `json:"changes"`
}

type Change struct {
	Value ChangeValue `json:"value"`
	Field string      `json:"field"`
}

type ChangeValue struct {
	MessagingProduct string    `json:"messaging_product"`
	Metadata         Metadata  `json:"metadata"`
	Contacts         []Contact `json:"contacts"`
	Messages         []Message `json:"messages"`
}

type Metadata struct {
	DisplayPhoneNumber string `json:"display_phone_number"`
	PhoneNumberID      string `json:"phone_number_id"`
}

type Contact struct {
	Profile Profile `json:"profile"`
	WaID    string  `json:"wa_id"`
}

type Profile struct {
	Name string `json:"name"`
}

type Message struct {
	From        string       `json:"from"`
	ID          string       `json:"id"`
	Timestamp   string       `json:"timestamp"`
	Type        MessageType  `json:"type"`
	Text        *TextBody    `json:"text,omitempty"`
	Interactive *Interactive `json:"interactive,omitempty"`
}

type MessageType string

const (
	MessageTypeText        MessageType = "text"
	MessageTypeInteractive MessageType = "interactive"
	MessageTypeImage       MessageType = "image"
)

type Interactive struct {
	Type        InteractiveReplyType `json:"type"`
	ButtonReply *ButtonReply         `json:"button_reply,omitempty"`
	ListReply   *ListReply           `json:"list_reply,omitempty"`
}

type InteractiveReplyType string

const (
	InteractiveReplyTypeButton InteractiveReplyType = "button_reply"
	InteractiveReplyTypeList   InteractiveReplyType = "list_reply"
)

type ButtonReply struct {
	ID    string `json:"id"`
	Title string `json:"title"`
}

type ListReply struct {
	ID          string `json:"id"`
	Title       string `json:"title"`
	Description string `json:"description"`
}

type outboundMessage struct {
	MessagingProduct string               `json:"messaging_product"`
	RecipientType    string               `json:"recipient_type"`
	To               string               `json:"to"`
	Type             MessageType          `json:"type"`
	Text             *TextBody            `json:"text,omitempty"`
	Interactive      *outboundInteractive `json:"interactive,omitempty"`
	Image            *imageContent        `json:"image,omitempty"`
}

type TextBody struct {
	Body string `json:"body"`
}

type outboundInteractive struct {
	Type    interactiveType    `json:"type"`
	Header  *interactiveHeader `json:"header,omitempty"`
	Body    interactiveBody    `json:"body"`
	Footer  *interactiveFooter `json:"footer,omitempty"`
	Action  interactiveAction  `json:"action"`
}

type interactiveType string

const (
	interactiveTypeList   interactiveType = "list"
	interactiveTypeButton interactiveType = "button"
)

type interactiveHeader struct {
	Type string `json:"type"`
	Text string `json:"text"`
}

type interactiveBody struct {
	Text string `json:"text"`
}

type interactiveFooter struct {
	Text string `json:"text"`
}

type interactiveAction struct {
	Button   string    `json:"button,omitempty"`
	Sections []Section `json:"sections,omitempty"`
	Buttons  []Button  `json:"buttons,omitempty"`
}

type Section struct {
	Title string `json:"title"`
	Rows  []Row  `json:"rows"`
}

type Row struct {
	ID          string `json:"id"`
	Title       string `json:"title"`
	Description string `json:"description,omitempty"`
}

type Button struct {
	Type  string      `json:"type"`
	Reply ButtonReply `json:"reply"`
}

type imageContent struct {
	Link    string `json:"link"`
	Caption string `json:"caption,omitempty"`
}

func newTextMessage(to, body string) outboundMessage {
	return outboundMessage{
		MessagingProduct: "whatsapp",
		RecipientType:    "individual",
		To:               to,
		Type:             MessageTypeText,
		Text:             &TextBody{Body: body},
	}
}

func newListMessage(to, header, body, footer, buttonLabel string, sections []Section) outboundMessage {
	msg := outboundMessage{
		MessagingProduct: "whatsapp",
		RecipientType:    "individual",
		To:               to,
		Type:             MessageTypeInteractive,
		Interactive: &outboundInteractive{
			Type: interactiveTypeList,
			Body: interactiveBody{Text: body},
			Action: interactiveAction{
				Button:   buttonLabel,
				Sections: sections,
			},
		},
	}
	if header != "" {
		msg.Interactive.Header = &interactiveHeader{Type: "text", Text: header}
	}
	if footer != "" {
		msg.Interactive.Footer = &interactiveFooter{Text: footer}
	}
	return msg
}

func newButtonMessage(to, body string, buttons []Button) outboundMessage {
	return outboundMessage{
		MessagingProduct: "whatsapp",
		RecipientType:    "individual",
		To:               to,
		Type:             MessageTypeInteractive,
		Interactive: &outboundInteractive{
			Type:   interactiveTypeButton,
			Body:   interactiveBody{Text: body},
			Action: interactiveAction{Buttons: buttons},
		},
	}
}

func newImageMessage(to, link, caption string) outboundMessage {
	return outboundMessage{
		MessagingProduct: "whatsapp",
		RecipientType:    "individual",
		To:               to,
		Type:             MessageTypeImage,
		Image:            &imageContent{Link: link, Caption: caption},
	}
}
