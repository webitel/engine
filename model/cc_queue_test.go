package model_test

import (
	"strings"
	"testing"

	"github.com/webitel/engine/model"
)

func TestQueue_IsValid(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		queue   *model.Queue
		wantErr bool
		errCode string
	}{
		{
			name:    "nil queue",
			queue:   nil,
			wantErr: true,
			errCode: "model.cc_queue.validate.empty",
		},
		{
			name: "nil payload",
			queue: &model.Queue{
				Payload: nil,
			},
			wantErr: true,
			errCode: "model.cc_queue.validate.payload.empty",
		},
		{
			name: "valid inbound queue without calendar",
			queue: &model.Queue{
				Type:    model.QueueTypeInboundCall,
				Payload: model.StringInterface{},
			},
			wantErr: false,
		},
		{
			name: "valid progressive queue with valid payload and calendar",
			queue: &model.Queue{
				Type: model.QueueTypeProgressiveCall,
				Payload: model.StringInterface{
					model.QueuePayloadProgressiveCountKey: 2,
					model.QueuePayloadMaxAgentLineKey:     5,
				},
				Calendar: &model.Lookup{Id: 1, Name: "Default"},
			},
			wantErr: false,
		},
		{
			name: "progressive queue sets default progressive count when missing",
			queue: &model.Queue{
				Type: model.QueueTypeProgressiveCall,
				Payload: model.StringInterface{
					model.QueuePayloadMaxAgentLineKey: 3,
				},
				Calendar: &model.Lookup{Id: 1},
			},
			wantErr: false,
		},
		{
			name: "progressive queue sets default progressive count when non-positive",
			queue: &model.Queue{
				Type: model.QueueTypeProgressiveCall,
				Payload: model.StringInterface{
					model.QueuePayloadProgressiveCountKey: 0,
					model.QueuePayloadMaxAgentLineKey:     3,
				},
				Calendar: &model.Lookup{Id: 1},
			},
			wantErr: false,
		},
		{
			name: "progressive queue float decimal rejected in progressive count",
			queue: &model.Queue{
				Type: model.QueueTypeProgressiveCall,
				Payload: model.StringInterface{
					model.QueuePayloadProgressiveCountKey: 2.5,
					model.QueuePayloadMaxAgentLineKey:     3,
				},
				Calendar: &model.Lookup{Id: 1},
			},
			wantErr: true,
			errCode: "model.cc_queue.validate.config.decimal_not_allowed",
		},
		{
			name: "progressive queue float integer accepted in progressive count",
			queue: &model.Queue{
				Type: model.QueueTypeProgressiveCall,
				Payload: model.StringInterface{
					model.QueuePayloadProgressiveCountKey: float64(2),
					model.QueuePayloadMaxAgentLineKey:     3,
				},
				Calendar: &model.Lookup{Id: 1},
			},
			wantErr: false,
		},
		{
			name: "progressive queue string number accepted in progressive count",
			queue: &model.Queue{
				Type: model.QueueTypeProgressiveCall,
				Payload: model.StringInterface{
					model.QueuePayloadProgressiveCountKey: "3",
					model.QueuePayloadMaxAgentLineKey:     3,
				},
				Calendar: &model.Lookup{Id: 1},
			},
			wantErr: false,
		},
		{
			name: "progressive queue invalid string rejected in progressive count",
			queue: &model.Queue{
				Type: model.QueueTypeProgressiveCall,
				Payload: model.StringInterface{
					model.QueuePayloadProgressiveCountKey: "invalid",
					model.QueuePayloadMaxAgentLineKey:     3,
				},
				Calendar: &model.Lookup{Id: 1},
			},
			wantErr: true,
			errCode: "model.cc_queue.validate.config.invalid_string_number",
		},
		{
			name: "progressive queue unsupported type rejected in progressive count",
			queue: &model.Queue{
				Type: model.QueueTypeProgressiveCall,
				Payload: model.StringInterface{
					model.QueuePayloadProgressiveCountKey: true,
					model.QueuePayloadMaxAgentLineKey:     3,
				},
				Calendar: &model.Lookup{Id: 1},
			},
			wantErr: true,
			errCode: "model.cc_queue.validate.config.unsupported_type",
		},
		{
			name: "progressive queue missing max agent line",
			queue: &model.Queue{
				Type:     model.QueueTypeProgressiveCall,
				Payload:  model.StringInterface{},
				Calendar: &model.Lookup{Id: 1},
			},
			wantErr: false,
		},
		{
			name: "progressive queue non-positive max agent line",
			queue: &model.Queue{
				Type: model.QueueTypeProgressiveCall,
				Payload: model.StringInterface{
					model.QueuePayloadMaxAgentLineKey: 0,
				},
				Calendar: &model.Lookup{Id: 1},
			},
			wantErr: false,
		},
		{
			name: "predictive queue requires calendar",
			queue: &model.Queue{
				Type: model.QueueTypePredictCall,
				Payload: model.StringInterface{
					model.QueuePayloadMaxAgentLineKey: 1,
				},
				Calendar: nil,
			},
			wantErr: true,
			errCode: "model.cc_queue.validate.calendar.required",
		},
		{
			name: "predictive queue empty calendar struct",
			queue: &model.Queue{
				Type: model.QueueTypePredictCall,
				Payload: model.StringInterface{
					model.QueuePayloadMaxAgentLineKey: 1,
				},
				Calendar: &model.Lookup{Id: 0, Name: ""},
			},
			wantErr: true,
			errCode: "model.cc_queue.validate.calendar.required",
		},
		{
			name: "inbound queue valid agent ringtone",
			queue: &model.Queue{
				Type: model.QueueTypeInboundCall,
				Payload: model.StringInterface{
					model.QueuePayloadAgentRingtoneKey: "slow-ringtone.mp3",
				},
			},
			wantErr: false,
		},
		{
			name: "inbound queue empty agent ringtone",
			queue: &model.Queue{
				Type: model.QueueTypeInboundCall,
				Payload: model.StringInterface{
					model.QueuePayloadAgentRingtoneKey: "",
				},
			},
			wantErr: false,
		},
		{
			name: "inbound queue null agent ringtone",
			queue: &model.Queue{
				Type: model.QueueTypeInboundCall,
				Payload: model.StringInterface{
					model.QueuePayloadAgentRingtoneKey: nil,
				},
			},
			wantErr: false,
		},
		{
			name: "agent ringtone with path rejected",
			queue: &model.Queue{
				Type: model.QueueTypeInboundCall,
				Payload: model.StringInterface{
					model.QueuePayloadAgentRingtoneKey: "../x.mp3",
				},
			},
			wantErr: true,
			errCode: "model.cc_queue.validate.payload.agent_ringtone.invalid",
		},
		{
			name: "agent ringtone with url characters rejected",
			queue: &model.Queue{
				Type: model.QueueTypeInboundCall,
				Payload: model.StringInterface{
					model.QueuePayloadAgentRingtoneKey: "x.mp3?a=1",
				},
			},
			wantErr: true,
			errCode: "model.cc_queue.validate.payload.agent_ringtone.invalid",
		},
		{
			name: "agent ringtone too long rejected",
			queue: &model.Queue{
				Type: model.QueueTypeInboundCall,
				Payload: model.StringInterface{
					model.QueuePayloadAgentRingtoneKey: strings.Repeat("a", model.QueueAgentRingtoneMaxLength+1),
				},
			},
			wantErr: true,
			errCode: "model.cc_queue.validate.payload.agent_ringtone.invalid",
		},
		{
			name: "agent ringtone non string rejected",
			queue: &model.Queue{
				Type: model.QueueTypeInboundCall,
				Payload: model.StringInterface{
					model.QueuePayloadAgentRingtoneKey: 5,
				},
			},
			wantErr: true,
			errCode: "model.cc_queue.validate.payload.agent_ringtone.invalid",
		},
		{
			name: "predictive queue with valid communication timeouts",
			queue: &model.Queue{
				Type: model.QueueTypePredictCall,
				Payload: model.StringInterface{
					model.QueuePayloadCommunicationTimeoutsKey: []any{
						map[string]any{"type_id": float64(1), "timeout": float64(30)},
						map[string]any{"type_id": "5", "timeout": 60},
					},
					model.QueuePayloadSequentialCommunicationsKey: true,
				},
				Calendar: &model.Lookup{Id: 1},
			},
			wantErr: false,
		},
		{
			name: "communication timeouts is not a list",
			queue: &model.Queue{
				Type: model.QueueTypePredictCall,
				Payload: model.StringInterface{
					model.QueuePayloadCommunicationTimeoutsKey: map[string]any{"type_id": 1, "timeout": 30},
				},
				Calendar: &model.Lookup{Id: 1},
			},
			wantErr: true,
			errCode: "model.cc_queue.validate.payload.communication_timeouts.invalid",
		},
		{
			name: "communication timeout must be positive",
			queue: &model.Queue{
				Type: model.QueueTypePredictCall,
				Payload: model.StringInterface{
					model.QueuePayloadCommunicationTimeoutsKey: []any{
						map[string]any{"type_id": 1, "timeout": 0},
					},
				},
				Calendar: &model.Lookup{Id: 1},
			},
			wantErr: true,
			errCode: "model.cc_queue.validate.payload.communication_timeouts.invalid",
		},
		{
			name: "communication timeout without type",
			queue: &model.Queue{
				Type: model.QueueTypePredictCall,
				Payload: model.StringInterface{
					model.QueuePayloadCommunicationTimeoutsKey: []any{
						map[string]any{"timeout": 30},
					},
				},
				Calendar: &model.Lookup{Id: 1},
			},
			wantErr: true,
			errCode: "model.cc_queue.validate.payload.communication_timeouts.invalid",
		},
		{
			name: "communication timeouts with duplicated type",
			queue: &model.Queue{
				Type: model.QueueTypePredictCall,
				Payload: model.StringInterface{
					model.QueuePayloadCommunicationTimeoutsKey: []any{
						map[string]any{"type_id": 1, "timeout": 30},
						map[string]any{"type_id": 1, "timeout": 40},
					},
				},
				Calendar: &model.Lookup{Id: 1},
			},
			wantErr: true,
			errCode: "model.cc_queue.validate.payload.communication_timeouts.invalid",
		},
		{
			name: "sequential communications must be boolean",
			queue: &model.Queue{
				Type: model.QueueTypePredictCall,
				Payload: model.StringInterface{
					model.QueuePayloadSequentialCommunicationsKey: "true",
				},
				Calendar: &model.Lookup{Id: 1},
			},
			wantErr: true,
			errCode: "model.cc_queue.validate.payload.sequential_communications.invalid",
		},
		{
			name: "predictive queue with wait agent schema",
			queue: &model.Queue{
				Type: model.QueueTypePredictCall,
				Payload: model.StringInterface{
					model.QueuePayloadWaitAgentSchemaIdKey: float64(2663),
				},
				Calendar: &model.Lookup{Id: 1},
			},
			wantErr: false,
		},
		{
			name: "wait agent schema must be positive",
			queue: &model.Queue{
				Type: model.QueueTypePredictCall,
				Payload: model.StringInterface{
					model.QueuePayloadWaitAgentSchemaIdKey: 0,
				},
				Calendar: &model.Lookup{Id: 1},
			},
			wantErr: true,
			errCode: "model.cc_queue.validate.payload.wait_agent_schema_id.invalid",
		},
		{
			name: "wait agent schema must be a number",
			queue: &model.Queue{
				Type: model.QueueTypePredictCall,
				Payload: model.StringInterface{
					model.QueuePayloadWaitAgentSchemaIdKey: map[string]any{"id": 1},
				},
				Calendar: &model.Lookup{Id: 1},
			},
			wantErr: true,
			errCode: "model.cc_queue.validate.payload.wait_agent_schema_id.invalid",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			err := tt.queue.IsValid()

			if (err != nil) != tt.wantErr {
				t.Fatalf("IsValid() error = %v, wantErr %v", err, tt.wantErr)
			}

			if tt.wantErr && err != nil && tt.errCode != "" {
				if err.GetId() != tt.errCode {
					t.Errorf("IsValid() err.Id = %v, want %v", err.GetId(), tt.errCode)
				}
			}
		})
	}
}

func TestQueue_IsInbound(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		qType int8
		want  bool
	}{
		{name: "inbound call", qType: model.QueueTypeInboundCall, want: true},
		{name: "inbound chat", qType: model.QueueTypeInboundChat, want: true},
		{name: "inbound im", qType: model.QueueTypeInboundIM, want: true},
		{name: "offline call", qType: model.QueueTypeOfflineCall, want: false},
		{name: "ivr call", qType: model.QueueTypeIVRCall, want: false},
		{name: "preview call", qType: model.QueueTypePreviewCall, want: false},
		{name: "progressive call", qType: model.QueueTypeProgressiveCall, want: false},
		{name: "predict call", qType: model.QueueTypePredictCall, want: false},
		{name: "agent task", qType: model.QueueTypeAgentTask, want: false},
		{name: "outbound task", qType: model.QueueTypeOutboundTask, want: false},
		{name: "outbound call", qType: model.QueueTypeOutboundCall, want: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			q := &model.Queue{Type: tt.qType}
			if got := q.IsInbound(); got != tt.want {
				t.Errorf("IsInbound() = %v, want %v", got, tt.want)
			}

			if got := q.RequireCalendar(); got == tt.want {
				t.Errorf("RequireCalendar() = %v, want %v", got, !tt.want)
			}
		})
	}
}
