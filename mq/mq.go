package mq

import (
	"context"

	"github.com/webitel/engine/model"
)

type DomainEventHandler func(ctx context.Context, e *model.DomainEvent) error

type SystemSettingsEventHandler func(ctx context.Context, e *model.SystemSettingEvent) error

type MQ interface {
	SendJSON(name string, data []byte) model.AppError
	BindCallEvents(domainId, userId int64) error
	UnBindCallEvents(domainId, userId int64) error

	Start()
	Close()
	// Ping reports whether the broker connection is usable.
	Ping(ctx context.Context) error
	NewDomainQueue(domainId int64, bindings model.GetAllBindings) (DomainQueue, model.AppError)

	RegisterWebsocket(domainId int64, event *model.RegisterToWebsocketEvent) model.AppError
	UnRegisterWebsocket(domainId int64, event *model.RegisterToWebsocketEvent) model.AppError
	SendNotification(domainId int64, event *model.Notification) model.AppError

	SendStickingCall(e *model.CallServiceHangup) model.AppError

	Send(ctx context.Context, exchange string, rk string, body []byte) error

	SendStartFlow(ctx context.Context, domainId int64, schemaId int32, in interface{}) model.AppError
	SetDomainsEventHandler(h DomainEventHandler)
	SetSystemSettingsEventHandler(h SystemSettingsEventHandler)
}

type DomainQueue interface {
	Start()
	Stop()
	Events() <-chan *model.WebSocketEvent
	CallEvents() <-chan *model.CallEvent
	UserStateEvents() <-chan *model.UserState
	ChatEvents() <-chan *model.ChatEvent
	NotificationEvents() <-chan *model.Notification
	EmailEvents() <-chan *model.EmailEvent

	BindUserCall(id string, userId int64) *model.BindQueueEvent
	BindUserChat(id string, userId int64) *model.BindQueueEvent
	BindUserEmailWait(ctx context.Context, id string, userId int64) (*model.BindQueueEvent, error)
	UnbindEmail(b *model.BindQueueEvent)
	Rebound() <-chan struct{}
	BulkUnbind(b []*model.BindQueueEvent) model.AppError
	Unbind(bind *model.BindQueueEvent) model.AppError

	BindUsersStatus(id string, userId int64) *model.BindQueueEvent
	BindAgentStatusEvents(id string, userId int64, agentId int) *model.BindQueueEvent
	BindAgentChannelEvents(id string, userId int64, agentId int) *model.BindQueueEvent

	Listen() error
}
