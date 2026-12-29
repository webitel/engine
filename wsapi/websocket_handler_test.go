package wsapi

import (
	"context"
	"testing"

	"github.com/webitel/wlog"

	"github.com/webitel/engine/app"
	"github.com/webitel/engine/model"
	"github.com/webitel/engine/pkg/wbt/auth_manager"
)

type fakeSessionApp struct{}

func (fakeSessionApp) GetSessionWitchContext(_ context.Context, _ string) (*auth_manager.Session, model.AppError) {
	return &auth_manager.Session{UserId: 3, DomainId: 1}, nil
}

func (fakeSessionApp) Tracer() *app.Tracer {
	return app.NewTrace()
}

func TestWebSocketHandlerServeWebSocketPanic(t *testing.T) {
	cases := []struct {
		name       string
		handler    func(context.Context, *app.WebConn, *model.WebSocketRequest) (map[string]any, model.AppError)
		closedSend bool
		wantErrId  string
	}{
		{
			name: "panic in handler",
			handler: func(context.Context, *app.WebConn, *model.WebSocketRequest) (map[string]any, model.AppError) {
				panic("boom")
			},
			wantErrId: "api.websocket_handler.panic.app_error",
		},
		{
			name: "closed send",
			handler: func(context.Context, *app.WebConn, *model.WebSocketRequest) (map[string]any, model.AppError) {
				return map[string]any{}, nil
			},
			closedSend: true,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			conn := &app.WebConn{Ctx: t.Context(), Send: make(chan model.WebSocketMessage, 1)}
			conn.SetLog(wlog.NewLogger(&wlog.LoggerConfiguration{}))
			conn.SetSessionToken("token")

			if tc.closedSend {
				close(conn.Send)
			}

			wh := webSocketHandler{app: fakeSessionApp{}, handlerFunc: tc.handler}
			wh.ServeWebSocket(conn, &model.WebSocketRequest{Seq: 7, Action: "test"})

			if tc.closedSend {
				return
			}

			var msg model.WebSocketMessage
			select {
			case msg = <-conn.Send:
			default:
				t.Fatal("no reply for the request seq")
			}

			resp, ok := msg.(*model.WebSocketResponse)
			if !ok {
				t.Fatalf("got %T, want *model.WebSocketResponse", msg)
			}

			if resp.SeqReply != 7 || resp.Status != model.STATUS_FAIL {
				t.Fatalf("got seq %d status %q, want seq 7 status %q", resp.SeqReply, resp.Status, model.STATUS_FAIL)
			}

			appErr, ok := resp.Error.(model.AppError)
			if !ok || appErr.GetId() != tc.wantErrId {
				t.Fatalf("got error %v, want %s", resp.Error, tc.wantErrId)
			}
		})
	}
}
