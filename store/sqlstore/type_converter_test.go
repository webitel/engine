package sqlstore

import (
	"reflect"
	"testing"

	"github.com/webitel/engine/model"
)

func TestTypeConverter_AgentActivityTypes(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		raw  []byte
		want []*model.AgentActivityTypeTime
	}{
		{
			name: "json array from jsonb_agg",
			raw:  []byte(`[{"status": {"id": 5, "name": "Calls only"}, "duration": 1800}, {"status": {"id": 6, "name": "Chats only"}, "duration": 60}]`),
			want: []*model.AgentActivityTypeTime{
				{Status: model.Lookup{Id: 5, Name: "Calls only"}, Duration: 1800},
				{Status: model.Lookup{Id: 6, Name: "Chats only"}, Duration: 60},
			},
		},
		{
			name: "null when the agent used no online status today",
			raw:  nil,
			want: nil,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			var got []*model.AgentActivityTypeTime

			scanner, ok := typeConverter{}.FromDb(&got)
			if !ok {
				t.Fatal("no scanner for []*model.AgentActivityTypeTime")
			}

			holder, isBytes := scanner.Holder.(*[]byte)
			if !isBytes {
				t.Fatalf("holder is %T, want *[]byte", scanner.Holder)
			}

			*holder = tc.raw

			if err := scanner.Binder(scanner.Holder, scanner.Target); err != nil {
				t.Fatalf("bind: %v", err)
			}

			if !reflect.DeepEqual(got, tc.want) {
				t.Errorf("got %+v, want %+v", got, tc.want)
			}
		})
	}
}
