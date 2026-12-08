package grpc_api

import (
	"testing"

	"google.golang.org/protobuf/proto"

	"github.com/webitel/engine/gen/engine"
	"github.com/webitel/engine/model"
)

func TestModulesProtoRoundTrip(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		in   []*engine.RoutingSchemaModuleItem
	}{
		{name: "empty", in: nil},
		{
			name: "module and group",
			in: []*engine.RoutingSchemaModuleItem{
				{Item: &engine.RoutingSchemaModuleItem_Module{Module: &engine.RoutingSchemaModule{Id: "main", Name: "main"}}},
				{Item: &engine.RoutingSchemaModuleItem_Group{Group: &engine.RoutingSchemaModuleGroup{
					Id:        "g1",
					Name:      "Group_1",
					Color:     "#e26a6a",
					Collapsed: true,
					Modules: []*engine.RoutingSchemaModule{
						{Id: "a", Name: "module_a"},
						{Id: "b", Name: "module_b"},
					},
				}}},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got := modulesToProto(modulesFromProto(tt.in))
			if len(got) != len(tt.in) {
				t.Fatalf("got %d items, want %d", len(got), len(tt.in))
			}

			for i := range tt.in {
				if !proto.Equal(got[i], tt.in[i]) {
					t.Errorf("item %d = %v, want %v", i, got[i], tt.in[i])
				}
			}
		})
	}
}

func TestModulesFromProtoEmptyItem(t *testing.T) {
	t.Parallel()

	got := modulesFromProto([]*engine.RoutingSchemaModuleItem{{}})
	if len(got) != 1 || got[0].Kind != "" {
		t.Fatalf("modulesFromProto() = %+v, want one item without kind", got)
	}

	if err := (&model.RoutingSchema{Modules: got}).IsValid(); err == nil {
		t.Error("IsValid() = nil, want error for an item without module or group")
	}
}
