package model_test

import (
	"strconv"
	"strings"
	"testing"

	"github.com/webitel/engine/model"
)

func module(id string) *model.RoutingSchemaModuleItem {
	return &model.RoutingSchemaModuleItem{Kind: model.RoutingSchemaModuleKindModule, Id: id, Name: id}
}

func group(id string, modules ...string) *model.RoutingSchemaModuleItem {
	g := &model.RoutingSchemaModuleItem{Kind: model.RoutingSchemaModuleKindGroup, Id: id, Name: id, Color: "#e26a6a"}
	for _, m := range modules {
		g.Modules = append(g.Modules, model.RoutingSchemaModule{Id: m, Name: m})
	}

	return g
}

func TestRoutingSchema_IsValid_Modules(t *testing.T) {
	t.Parallel()

	overLimit := make([]*model.RoutingSchemaModuleItem, 0, model.RoutingSchemaModulesLimit+1)
	for i := range model.RoutingSchemaModulesLimit + 1 {
		overLimit = append(overLimit, module("m"+strconv.Itoa(i)))
	}

	tests := []struct {
		name    string
		modules []*model.RoutingSchemaModuleItem
		wantErr bool
	}{
		{name: "not sent", modules: nil},
		{name: "main, module and group", modules: []*model.RoutingSchemaModuleItem{module("main"), module("a"), group("g1", "b", "c")}},
		{name: "duplicate id", modules: []*model.RoutingSchemaModuleItem{module("main"), module("a"), group("g1", "a")}, wantErr: true},
		{name: "group id clashes with module", modules: []*model.RoutingSchemaModuleItem{module("a"), group("a", "b")}, wantErr: true},
		{name: "empty id", modules: []*model.RoutingSchemaModuleItem{module("")}, wantErr: true},
		{name: "empty group", modules: []*model.RoutingSchemaModuleItem{module("main"), group("g1")}, wantErr: true},
		{name: "empty group name", modules: []*model.RoutingSchemaModuleItem{{Kind: model.RoutingSchemaModuleKindGroup, Id: "g1", Color: "#fff", Modules: []model.RoutingSchemaModule{{Id: "a", Name: "a"}}}}, wantErr: true},
		{name: "long group name", modules: []*model.RoutingSchemaModuleItem{{Kind: model.RoutingSchemaModuleKindGroup, Id: "g1", Name: strings.Repeat("я", model.RoutingSchemaModuleNameMaxLen+1), Color: "#fff", Modules: []model.RoutingSchemaModule{{Id: "a", Name: "a"}}}}, wantErr: true},
		{name: "group without color", modules: []*model.RoutingSchemaModuleItem{{Kind: model.RoutingSchemaModuleKindGroup, Id: "g1", Name: "g1", Modules: []model.RoutingSchemaModule{{Id: "a", Name: "a"}}}}, wantErr: true},
		{name: "main not first", modules: []*model.RoutingSchemaModuleItem{module("a"), module("main")}, wantErr: true},
		{name: "main inside group", modules: []*model.RoutingSchemaModuleItem{group("g1", "main")}, wantErr: true},
		{name: "unknown kind", modules: []*model.RoutingSchemaModuleItem{{Id: "a", Name: "a"}}, wantErr: true},
		{name: "nil item", modules: []*model.RoutingSchemaModuleItem{nil}, wantErr: true},
		{name: "over limit", modules: overLimit, wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			s := &model.RoutingSchema{Modules: tt.modules}
			err := s.IsValid()

			if (err != nil) != tt.wantErr {
				t.Fatalf("IsValid() error = %v, wantErr %v", err, tt.wantErr)
			}

			if err != nil && err.GetId() != "model.routing_schema.is_valid.modules.app_error" {
				t.Errorf("IsValid() err.Id = %v", err.GetId())
			}

			if pErr := (&model.RoutingSchemaPath{Modules: tt.modules}).IsValid(); (pErr != nil) != tt.wantErr {
				t.Errorf("RoutingSchemaPath.IsValid() error = %v, wantErr %v", pErr, tt.wantErr)
			}
		})
	}
}

func TestRoutingSchema_ModulesToJson(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		modules []*model.RoutingSchemaModuleItem
		want    string
	}{
		{name: "nil", modules: nil, want: `[]`},
		{
			name:    "module and group",
			modules: []*model.RoutingSchemaModuleItem{module("main"), group("g1", "a")},
			want:    `[{"kind":"module","id":"main","name":"main"},{"kind":"group","id":"g1","name":"g1","color":"#e26a6a","modules":[{"id":"a","name":"a"}]}]`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			if got := (&model.RoutingSchema{Modules: tt.modules}).ModulesToJson(); got != tt.want {
				t.Errorf("ModulesToJson() = %s, want %s", got, tt.want)
			}
		})
	}
}
