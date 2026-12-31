package sqlstore

import (
	"testing"

	"github.com/webitel/engine/model"
)

func TestUserNotification_CreatedAtSortHasTiebreaker(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		sort string
		want string
	}{
		{name: "default", sort: model.UserNotification{}.DefaultOrder(), want: "t.created_at DESC, t.id DESC"},
		{name: "ascending", sort: "+created_at", want: "t.created_at ASC, t.id ASC"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			got, err := sorterFor(model.UserNotification{}).SQL([]string{tc.sort})
			mustNoErr(t, err)
			mustEqual(t, got, tc.want)
		})
	}
}
