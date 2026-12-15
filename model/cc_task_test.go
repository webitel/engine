package model_test

import (
	"encoding/json"
	"testing"

	"github.com/webitel/engine/model"
)

func TestCCTask_AcceptTimeoutJSON(t *testing.T) {
	t.Parallel()

	offeringAt := int64(1700000000000)
	timeout := 45

	tests := []struct {
		name           string
		task           model.CCTask
		wantOfferingAt any
		wantTimeout    any
	}{
		{
			name: "task with accept timeout",
			task: model.CCTask{
				Channel:           "task",
				OfferingAt:        &offeringAt,
				TeamAcceptTimeout: &timeout,
			},
			wantOfferingAt: float64(offeringAt),
			wantTimeout:    float64(timeout),
		},
		{
			name: "non-task channel omits accept timeout",
			task: model.CCTask{
				Channel:    "call",
				OfferingAt: &offeringAt,
			},
			wantOfferingAt: float64(offeringAt),
		},
		{
			name: "nothing set omits both",
			task: model.CCTask{Channel: "chat"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			raw, err := json.Marshal(tt.task)
			if err != nil {
				t.Fatalf("marshal: %v", err)
			}

			var got map[string]any
			if err := json.Unmarshal(raw, &got); err != nil {
				t.Fatalf("unmarshal: %v", err)
			}

			assertField(t, got, "offering_at", tt.wantOfferingAt)
			assertField(t, got, "team_accept_timeout", tt.wantTimeout)
		})
	}
}

func assertField(t *testing.T, got map[string]any, key string, want any) {
	t.Helper()

	v, ok := got[key]
	if want == nil {
		if ok {
			t.Fatalf("%s = %v, want absent", key, v)
		}

		return
	}

	if v != want {
		t.Fatalf("%s = %v, want %v", key, v, want)
	}
}

func TestCCTask_CommunicationThreadConversationID(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name        string
		destination string
		want        any
	}{
		{
			name:        "new attempt",
			destination: `{"destination":"client","thread":{"id":"t1","conversation_id":"c1","subject":"s","members":null,"last_msg":"hi"},"api_sub":"bot"}`,
			want:        "c1",
		},
		{
			name:        "attempt before conversations",
			destination: `{"destination":"client","thread":{"id":"t1","subject":"s","members":null,"last_msg":"hi"},"api_sub":"bot"}`,
			want:        nil,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			var comm model.MemberCommunication
			if err := json.Unmarshal([]byte(tc.destination), &comm); err != nil {
				t.Fatalf("unmarshal destination: %v", err)
			}

			data, err := json.Marshal(model.CCTask{Destination: &comm})
			if err != nil {
				t.Fatalf("marshal task: %v", err)
			}

			var got struct {
				Communication struct {
					Thread map[string]any `json:"thread"`
				} `json:"communication"`
			}
			if err := json.Unmarshal(data, &got); err != nil {
				t.Fatalf("unmarshal task: %v", err)
			}

			if got.Communication.Thread["id"] != "t1" {
				t.Fatalf("communication.thread.id = %v, want t1", got.Communication.Thread["id"])
			}
			if got.Communication.Thread["conversation_id"] != tc.want {
				t.Fatalf("communication.thread.conversation_id = %v, want %v", got.Communication.Thread["conversation_id"], tc.want)
			}
		})
	}
}
