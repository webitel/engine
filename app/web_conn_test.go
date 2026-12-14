package app

import (
	"context"
	"testing"

	"github.com/webitel/wlog"

	"github.com/webitel/engine/model"
	"github.com/webitel/engine/pkg/wbt/auth_manager"
)

type fakeAuthManager struct {
	auth_manager.AuthManager

	session *auth_manager.Session
	err     error
}

func (f *fakeAuthManager) GetSession(_ context.Context, _ string) (*auth_manager.Session, error) {
	return f.session, f.err
}

func TestWebConnIsAuthenticatedKeepsSession(t *testing.T) {
	cases := []struct {
		name      string
		session   *auth_manager.Session
		err       error
		wantToken string
	}{
		{name: "unauthenticated", err: auth_manager.ErrStatusUnauthenticated},
		{name: "internal error", err: auth_manager.ErrInternal, wantToken: "token"},
		{name: "no licenses", session: &auth_manager.Session{UserId: 3, DomainId: 1}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			a := &App{sessionManager: &fakeAuthManager{session: tc.session, err: tc.err}}
			conn := &WebConn{
				App:  a,
				Ctx:  t.Context(),
				Send: make(chan model.WebSocketMessage, 1),
				log:  wlog.NewLogger(&wlog.LoggerConfiguration{}),
			}
			conn.SetSession(&auth_manager.Session{UserId: 3, DomainId: 1, Token: "token"})
			conn.SetSessionToken("token")
			conn.SetSessionExpiresAt(0)

			if conn.IsAuthenticated() {
				t.Fatal("IsAuthenticated() = true, want false")
			}

			if got := conn.GetSessionToken(); got != tc.wantToken {
				t.Errorf("session token = %q, want %q", got, tc.wantToken)
			}

			sess := conn.GetSession()
			if sess == nil {
				t.Fatal("GetSession() = nil, in-flight handlers still read it")
			}

			if sess.UserId != 3 || sess.DomainId != 1 {
				t.Errorf("session = user %d domain %d, want user 3 domain 1", sess.UserId, sess.DomainId)
			}
		})
	}
}
