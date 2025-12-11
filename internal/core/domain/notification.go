package domain

import (
	"time"

	"github.com/google/uuid"
)

type MapType map[string]any
type Notification struct {
	ID         uuid.UUID `json:"id"`
	Title      string    `json:"title"`
	Subtitle   string    `json:"subtitle"`
	Channel    string    `json:"channel"`    //e.g email,sms,in-app,push
	EventType  string    `json:"event_type"` //e.g enrollement, review , revenue
	Category   string    `json:"category"`   //e.g "activity" , "system" , "message"
	Status     string    `json:"status"`     //unread,read,archived
	ReceiverID uuid.UUID `json:"receiver_id"`
	Receiver   MapType   `json:"receiver"` //snapshot of receiver data
	Target     MapType   `json:"target"`   // course/review/etc
	Sender     MapType   `json:"sender"`
	Metadata   MapType   `json:"metadata"`
	CreatedAt  time.Time `json:"created_at"`
}
type SMS struct {
	From string `json:"from"`
	To   string `json:"to"`
	Text string `json:"text"`
}
