package patterns

import "fmt"

type Notification interface {
	Send(message string)
}

type EmailNotification struct{}

func (e EmailNotification) Send(message string) {
	fmt.Printf("EmailFactory enviando: \"%s\"\n", message)
}

type SMSNotification struct{}

func (s SMSNotification) Send(message string) {
	fmt.Printf("SMSFactory enviando: \"%s\"\n", message)
}

type PushNotification struct{}

func (p PushNotification) Send(message string) {
	fmt.Printf("PushFactory enviando: \"%s\"\n", message)
}

type NotificationFactory interface {
	CreateNotification() Notification
}

type EmailNotificationFactory struct{}

func (f EmailNotificationFactory) CreateNotification() Notification {
	return EmailNotification{}
}

type SMSNotificationFactory struct{}

func (f SMSNotificationFactory) CreateNotification() Notification {
	return SMSNotification{}
}

type PushNotificationFactory struct{}

func (f PushNotificationFactory) CreateNotification() Notification {
	return PushNotification{}
}

type NotificationService struct {
	factory NotificationFactory
}

func NewNotificationService(factory NotificationFactory) *NotificationService {
	return &NotificationService{
		factory: factory,
	}
}

func (s *NotificationService) SendNotification(message string) {
	notification := s.factory.CreateNotification()
	notification.Send(message)
}

func main() {
	message := "Bem-vindo ao sistema!"

	emailService := NewNotificationService(
		EmailNotificationFactory{},
	)

	smsService := NewNotificationService(
		SMSNotificationFactory{},
	)

	pushService := NewNotificationService(
		PushNotificationFactory{},
	)

	emailService.SendNotification(message)
	smsService.SendNotification(message)
	pushService.SendNotification(message)
}
