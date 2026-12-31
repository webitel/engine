package grpc_api

import (
	"encoding/json"
	"errors"
	"testing"

	"google.golang.org/protobuf/proto"

	"github.com/webitel/engine/gen/engine"
	"github.com/webitel/engine/model"
)

func TestTransformUserNotification_Type(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		typ  string
		want engine.UserNotification_Type
	}{
		{name: "info", typ: "info", want: engine.UserNotification_info},
		{name: "error", typ: "error", want: engine.UserNotification_error},
		{name: "warning", typ: "warning", want: engine.UserNotification_warning},
		{name: "success", typ: "success", want: engine.UserNotification_success},
		{name: "unknown", typ: "custom", want: engine.UserNotification_unspecified},
		{name: "empty", typ: "", want: engine.UserNotification_unspecified},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			res, err := transformUserNotification(&model.UserNotification{Type: tc.typ})
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if got := res.GetType(); got != tc.want {
				t.Fatalf("type %q: got %v, want %v", tc.typ, got, tc.want)
			}
		})
	}
}

func TestTransformUserNotification_Warning(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		id   string
		data string
		want *engine.UserNotification
	}{
		{
			name: "flow notification",
			want: &engine.UserNotification{},
		},
		{
			name: "password",
			id:   "password_expires_soon",
			data: `{"password_expiry": {"days_remaining": "5", "expires_at": "1798970400000"}}`,
			want: &engine.UserNotification{
				WarningId: engine.UserNotification_password_expires_soon,
				WarningData: &engine.UserNotification_WarningData{
					PasswordExpiry: &engine.UserNotification_PasswordExpiry{DaysRemaining: 5, ExpiresAt: 1798970400000},
				},
			},
		},
		{
			name: "license expires in less than a day",
			id:   "license_expires_soon",
			data: `{"license_expiry": {"expires_at": "1798970400000", "license_name": "CALL_CENTER"}}`,
			want: &engine.UserNotification{
				WarningId: engine.UserNotification_license_expires_soon,
				WarningData: &engine.UserNotification_WarningData{
					LicenseExpiry: &engine.UserNotification_LicenseExpiry{ExpiresAt: 1798970400000, LicenseName: "CALL_CENTER"},
				},
			},
		},
		{
			name: "token with an unknown field",
			id:   "token_expires_soon",
			data: `{"token_expiry": {"days_remaining": "5", "token_id": "7", "usage": "crm", "owner": "x"}}`,
			want: &engine.UserNotification{
				WarningId: engine.UserNotification_token_expires_soon,
				WarningData: &engine.UserNotification_WarningData{
					TokenExpiry: &engine.UserNotification_TokenExpiry{DaysRemaining: 5, TokenId: "7", Usage: "crm"},
				},
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			src := &model.UserNotification{}

			if tc.id != "" {
				data := json.RawMessage(tc.data)
				src.WarningID = &tc.id
				src.WarningData = &data
			}

			got, err := transformUserNotification(src)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if !proto.Equal(got, tc.want) {
				t.Fatalf("got %v, want %v", got, tc.want)
			}
		})
	}
}

func TestTransformUserNotificationInvalidWarningData(t *testing.T) {
	t.Parallel()

	data := json.RawMessage(`{"token_expiry": 1}`)

	_, err := transformUserNotification(&model.UserNotification{Id: 7, WarningData: &data})

	var appErr model.AppError
	if !errors.As(err, &appErr) {
		t.Fatalf("got %v, want model.AppError", err)
	}

	if appErr.GetId() != "grpc.user_notification.warning_data" {
		t.Fatalf("got id %q", appErr.GetId())
	}
}
