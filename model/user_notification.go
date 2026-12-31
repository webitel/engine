package model

import (
	"encoding/json"
	"time"

	"github.com/webitel/webitel-go-kit/pkg/sqlkit/order"
)

type UserNotification struct {
	Id        int64      `json:"id" db:"id"`
	CreatedAt *time.Time `json:"created_at" db:"created_at"`
	Type      string     `json:"type" db:"type"`
	Message   string     `json:"message" db:"message"`
	ReadAt    *time.Time `json:"read_at" db:"read_at"`

	WarningID   *string          `json:"warning_id" db:"warning_id"`
	WarningData *json.RawMessage `json:"warning_data" db:"warning_data"`
}

type SearchUserNotification struct {
	ListRequest

	CreatedAt  *FilterBetween
	Read       *bool
	WarningIDs []string
}

func (UserNotification) DefaultOrder() string {
	return "-created_at"
}

func (UserNotification) SortExprs() map[string]order.ExprFunc {
	return map[string]order.ExprFunc{
		"created_at": func(d order.Direction) order.Clauses {
			return order.Clauses{
				{Expr: "t.created_at", Dir: d},
				{Expr: "t.id", Dir: d},
			}
		},
	}
}

func (UserNotification) AllowFields() []string {
	return []string{"id", "created_at", "type", "message", "read_at", "warning_id", "warning_data"}
}

func (s UserNotification) DefaultFields() []string {
	return s.AllowFields()
}

func (UserNotification) EntityName() string {
	return "cc_user_notification"
}
