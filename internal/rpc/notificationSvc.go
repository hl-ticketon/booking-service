package rpc

import (
	"fmt"
	"time"

	"github.com/go-resty/resty/v2"
)

type NotificationServiceRPC interface {
	SendSMS(phoneNumber string, message string) error
	SendEmail(email string, message string) error
}

type notificationServiceRPC struct {
	client *resty.Client
}

func NewNotificationServiceRPC(baseURL string) NotificationServiceRPC {
	client := resty.New()
	client.SetBaseURL(baseURL)
	client.SetTimeout(5 * time.Second)

	return &notificationServiceRPC{
		client: client,
	}
}

func (r *notificationServiceRPC) SendEmail(email string, message string) error {
	fmt.Printf("email: %s, message: %s\n", email, message)
	return nil
	// r.client.R().
	// 	SetBody(map[string]string{}).
	// 	Post("/implement")
}

func (r *notificationServiceRPC) SendSMS(phoneNumber string, message string) error {
	fmt.Printf("phoneNumber: %s, message: %s\n", phoneNumber, message)
	return nil
	// r.client.R().
	// 	SetBody(map[string]string{}).
	// 	Post("/implement")
}
