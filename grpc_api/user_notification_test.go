package grpc_api

import (
	"testing"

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

			got := transformUserNotification(&model.UserNotification{Type: tc.typ}).GetType()
			if got != tc.want {
				t.Fatalf("type %q: got %v, want %v", tc.typ, got, tc.want)
			}
		})
	}
}
