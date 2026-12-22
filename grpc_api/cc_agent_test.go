package grpc_api

import (
	"strings"
	"testing"

	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/wrapperspb"

	"github.com/webitel/engine/gen/engine"
	"github.com/webitel/engine/model"
)

func TestTransformAgent_ExtraChatCount(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		count uint32
		want  string
	}{
		{
			name:  "zero is emitted",
			count: 0,
			want:  `"extra_chat_count":0`,
		},
		{
			name:  "non-zero is emitted",
			count: 3,
			want:  `"extra_chat_count":3`,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			res := transformAgent(&model.Agent{ExtraChatCount: tc.count})

			data, err := protojson.MarshalOptions{UseProtoNames: true}.Marshal(res)
			if err != nil {
				t.Fatalf("marshal agent: %v", err)
			}

			if !strings.Contains(strings.ReplaceAll(string(data), " ", ""), tc.want) {
				t.Errorf("got %s, want it to contain %s", data, tc.want)
			}
		})
	}
}

func TestTransformAgentActivityTypes(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		in   []*model.AgentActivityTypeTime
		want []*engine.AgentStatusStatisticItem_ActivityType
	}{
		{
			name: "no online status used",
			in:   nil,
			want: nil,
		},
		{
			name: "order and durations are kept",
			in: []*model.AgentActivityTypeTime{
				{Status: model.Lookup{Id: 5, Name: "Calls only"}, Duration: 1200},
				{Status: model.Lookup{Id: 6, Name: "Chats only"}, Duration: 60},
			},
			want: []*engine.AgentStatusStatisticItem_ActivityType{
				{Status: &engine.Lookup{Id: 5, Name: "Calls only"}, Duration: 1200},
				{Status: &engine.Lookup{Id: 6, Name: "Chats only"}, Duration: 60},
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			got := transformAgentActivityTypes(tc.in)
			if (got == nil) != (tc.want == nil) || len(got) != len(tc.want) {
				t.Fatalf("got %d items, want %d", len(got), len(tc.want))
			}

			for i := range got {
				if !proto.Equal(got[i], tc.want[i]) {
					t.Errorf("item %d: got %v, want %v", i, got[i], tc.want[i])
				}
			}
		})
	}
}

func TestTransformAgentInQueue(t *testing.T) {
	t.Parallel()

	description := "first line support"
	allowPause := int32(2)

	tests := []struct {
		name string
		in   *model.AgentInQueue
		want *engine.AgentInQueue
	}{
		{
			name: "description and allow pause are set",
			in: &model.AgentInQueue{
				Queue:          model.Lookup{Id: 1, Name: "queue-a"},
				Priority:       10,
				Type:           1,
				Strategy:       "fifo",
				Enabled:        true,
				CountMembers:   5,
				WaitingMembers: 2,
				ActiveMembers:  1,
				MaxMemberLimit: 100,
				Agents: model.QueueAgentAgg{
					Online: 3, Pause: 1, Offline: 4, Free: 2, Total: 8, Busy: 1, AllowPause: &allowPause,
				},
				Description: &description,
			},
			want: &engine.AgentInQueue{
				Queue:          &engine.Lookup{Id: 1, Name: "queue-a"},
				Priority:       10,
				Type:           1,
				Strategy:       "fifo",
				Enabled:        true,
				CountMembers:   5,
				WaitingMembers: 2,
				ActiveMembers:  1,
				MaxMemberLimit: 100,
				Agents: &engine.AgentInQueue_AgentsInQueue{
					Online: 3, Pause: 1, Offline: 4, Free: 2, Total: 8, Busy: 1,
					AllowPause: &wrapperspb.Int32Value{Value: 2},
				},
				Description: description,
			},
		},
		{
			name: "description not requested",
			in: &model.AgentInQueue{
				Queue:   model.Lookup{Id: 2, Name: "queue-b"},
				Enabled: true,
			},
			want: &engine.AgentInQueue{
				Queue:   &engine.Lookup{Id: 2, Name: "queue-b"},
				Enabled: true,
				Agents:  &engine.AgentInQueue_AgentsInQueue{},
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			got := transformAgentInQueue(tc.in)
			if !proto.Equal(got, tc.want) {
				t.Errorf("got %v, want %v", got, tc.want)
			}
		})
	}
}

func TestTransformSupervisorAgentItem_HomePageFields(t *testing.T) {
	t.Parallel()

	got := transformSupervisorAgentItem(&model.SupervisorAgentItem{
		AgentId:            7,
		Online:             3600,
		ScoreRequiredAvg:   50,
		TeamAdmin:          []*model.Lookup{{Id: 2, Name: "qa-admin"}},
		MonthScoreRequired: 85,
		MonthScoreOptional: 15,
		MonthScoreCount:    2,
		ActivityTypes:      []*model.AgentActivityTypeTime{{Status: model.Lookup{Id: 5, Name: "Calls only"}, Duration: 1200}},
	})

	want := &engine.AgentStatusStatisticItem{
		AgentId:          7,
		User:             &engine.Lookup{},
		Online:           3600,
		ScoreRequiredAvg: 50,
		TeamAdmin:        []*engine.Lookup{{Id: 2, Name: "qa-admin"}},
		LastMonthScore:   &engine.AgentStatusStatisticItem_Score{RequiredAvg: 85, OptionalAvg: 15, Count: 2},
		ActivityTypes: []*engine.AgentStatusStatisticItem_ActivityType{
			{Status: &engine.Lookup{Id: 5, Name: "Calls only"}, Duration: 1200},
		},
	}

	if !proto.Equal(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestCreateAgentEmailDefaults(t *testing.T) {
	for _, tc := range []struct {
		input       string
		base, extra uint32
	}{
		{input: `{}`, base: 1},
		{input: `{"email_count":0}`},
		{input: `{"email_count":3}`, base: 3},
		{input: `{"email_count":0,"extra_email_count":2}`, extra: 2},
	} {
		t.Run(tc.input, func(t *testing.T) {
			var in engine.CreateAgentRequest
			if err := protojson.Unmarshal([]byte(tc.input), &in); err != nil {
				t.Fatal(err)
			}
			if base := createAgentEmailCount(in.EmailCount); *base != tc.base || in.GetExtraEmailCount() != tc.extra {
				t.Fatalf("Email limits = %d/%d, want %d/%d", *base, in.GetExtraEmailCount(), tc.base, tc.extra)
			}
		})
	}
}

func TestTransformAgentEmailLimits(t *testing.T) {
	for _, count := range []uint32{0, 3} {
		res := transformAgent(&model.Agent{EmailCount: model.NewUint32(2), ExtraEmailCount: model.NewUint32(count)})
		data, err := protojson.Marshal(res)
		if err != nil {
			t.Fatal(err)
		}
		var decoded engine.Agent
		if err := protojson.Unmarshal(data, &decoded); err != nil {
			t.Fatal(err)
		}
		if decoded.GetEmailCount() != 2 || decoded.GetExtraEmailCount() != count {
			t.Fatalf("response Email limits = %d/%d, want 2/%d", decoded.GetEmailCount(), decoded.GetExtraEmailCount(), count)
		}
	}
}

func TestTransformAgentEmailPostponedCount(t *testing.T) {
	zero, five := uint32(0), uint32(5)
	for _, limit := range []*uint32{nil, &zero, &five} {
		data, err := protojson.Marshal(transformAgent(&model.Agent{EmailPostponedCount: limit}))
		if err != nil {
			t.Fatal(err)
		}
		var decoded engine.Agent
		if err := protojson.Unmarshal(data, &decoded); err != nil {
			t.Fatal(err)
		}
		if (decoded.EmailPostponedCount == nil) != (limit == nil) || (limit != nil && *decoded.EmailPostponedCount != *limit) {
			t.Fatalf("response postponed limit = %v, want %v (%s)", decoded.EmailPostponedCount, limit, data)
		}
	}
}
