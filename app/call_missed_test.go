package app

import (
	"context"
	"slices"
	"testing"

	"github.com/webitel/wlog"

	"github.com/webitel/engine/model"
	"github.com/webitel/engine/mq"
	"github.com/webitel/engine/store"
)

type fakeMissedStore struct {
	store.Store
	store.CallStore

	unseen   int64
	err      model.AppError
	domainID int64
	userID   int64
}

func (f *fakeMissedStore) Call() store.CallStore { return f }

func (f *fakeMissedStore) MarkMissedSeen(_ context.Context, domainID, userID int64) (int64, model.AppError) {
	f.domainID, f.userID = domainID, userID
	if f.err != nil {
		return 0, f.err
	}

	count := f.unseen
	f.unseen = 0

	return count, nil
}

type fakeNotificationQueue struct {
	mq.MQ

	err      model.AppError
	domainID int64
	sent     []*model.Notification
}

func (f *fakeNotificationQueue) SendNotification(domainID int64, n *model.Notification) model.AppError {
	f.domainID = domainID
	f.sent = append(f.sent, n)

	return f.err
}

func TestApp_MarkSeenMissedCall(t *testing.T) {
	const (
		domainID int64 = 1
		userID   int64 = 7
	)

	failure := model.NewInternalError("test", "failure")

	tests := []struct {
		name       string
		unseen     int64
		storeErr   model.AppError
		queueErr   model.AppError
		wantCount  int64
		wantErr    bool
		wantNotify bool
	}{
		{name: "unseen calls notify the user", unseen: 3, wantCount: 3, wantNotify: true},
		{name: "nothing unseen stays silent"},
		{name: "store error is returned", unseen: 3, storeErr: failure, wantErr: true},
		{name: "queue error keeps the mark", unseen: 2, queueErr: failure, wantCount: 2, wantNotify: true},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			st := &fakeMissedStore{unseen: tc.unseen, err: tc.storeErr}
			queue := &fakeNotificationQueue{err: tc.queueErr}
			app := &App{Store: st, MessageQueue: queue, Log: wlog.NewLogger(&wlog.LoggerConfiguration{})}

			count, err := app.MarkSeenMissedCall(context.Background(), domainID, userID)
			if (err != nil) != tc.wantErr {
				t.Fatalf("error = %v, want error %v", err, tc.wantErr)
			}

			if count != tc.wantCount {
				t.Errorf("count = %d, want %d", count, tc.wantCount)
			}

			if st.domainID != domainID || st.userID != userID {
				t.Errorf("marked domain %d user %d, want %d and %d", st.domainID, st.userID, domainID, userID)
			}

			if !tc.wantNotify {
				if len(queue.sent) != 0 {
					t.Fatalf("sent %d notifications, want none", len(queue.sent))
				}

				return
			}

			if len(queue.sent) != 1 {
				t.Fatalf("sent %d notifications, want 1", len(queue.sent))
			}

			n := queue.sent[0]
			if queue.domainID != domainID || n.DomainId != domainID {
				t.Errorf("notified domain %d/%d, want %d", queue.domainID, n.DomainId, domainID)
			}

			if n.Action != "refresh_missed" || !slices.Equal(n.ForUsers, []int64{userID}) {
				t.Errorf("notification = %s for %v, want refresh_missed for [%d]", n.Action, n.ForUsers, userID)
			}
		})
	}
}

func TestApp_MarkSeenMissedCall_RepeatIsSilent(t *testing.T) {
	queue := &fakeNotificationQueue{}
	app := &App{Store: &fakeMissedStore{unseen: 1}, MessageQueue: queue}

	for range 3 {
		if _, err := app.MarkSeenMissedCall(context.Background(), 1, 7); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
	}

	if len(queue.sent) != 1 {
		t.Fatalf("sent %d notifications, want 1", len(queue.sent))
	}
}
