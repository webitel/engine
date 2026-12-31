package controller

import (
	"context"
	"testing"

	"github.com/webitel/engine/app"
	"github.com/webitel/engine/model"
	"github.com/webitel/engine/pkg/wbt/auth_manager"
	"github.com/webitel/engine/store"
)

type fakeMissedStore struct {
	store.Store
	store.CallStore

	calls    int
	domainID int64
	userID   int64
}

func (f *fakeMissedStore) Call() store.CallStore { return f }

func (f *fakeMissedStore) CountUnseenMissed(_ context.Context, domainID, userID int64) (int64, model.AppError) {
	f.calls++
	f.domainID, f.userID = domainID, userID

	return 5, nil
}

func (f *fakeMissedStore) MarkMissedSeen(_ context.Context, domainID, userID int64) (int64, model.AppError) {
	f.calls++
	f.domainID, f.userID = domainID, userID

	return 0, nil
}

func TestController_MissedCall(t *testing.T) {
	methods := map[string]struct {
		call func(*Controller, *auth_manager.Session) (int64, model.AppError)
		want int64
	}{
		"count": {
			call: func(c *Controller, s *auth_manager.Session) (int64, model.AppError) {
				return c.CountMissedCall(context.Background(), s)
			},
			want: 5,
		},
		"seen": {
			call: func(c *Controller, s *auth_manager.Session) (int64, model.AppError) {
				return c.MarkSeenMissedCall(context.Background(), s)
			},
		},
	}

	read := auth_manager.PERMISSION_ACCESS_READ.Value()
	create := auth_manager.PERMISSION_ACCESS_CREATE.Value()

	for name, m := range methods {
		t.Run(name, func(t *testing.T) {
			session := func(access uint32) *auth_manager.Session {
				return &auth_manager.Session{DomainId: 1, UserId: 7, Scopes: []auth_manager.SessionPermission{
					{Name: model.PERMISSION_SCOPE_CALL, Obac: true, Access: access},
				}}
			}

			st := &fakeMissedStore{}
			ctrl := NewController(&app.App{Store: st})

			if _, err := m.call(ctrl, session(create)); err == nil {
				t.Error("no error without the read permission")
			}

			if st.calls != 0 {
				t.Fatalf("store called %d times without the read permission", st.calls)
			}

			got, err := m.call(ctrl, session(read))
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if got != m.want || st.domainID != 1 || st.userID != 7 {
				t.Errorf("got %d for domain %d user %d, want %d for 1 and 7", got, st.domainID, st.userID, m.want)
			}
		})
	}
}
