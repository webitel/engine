package model

import (
	"encoding/json"
	"fmt"
	"unicode/utf8"
)

const (
	RoutingSchemaModuleKindModule = "module"
	RoutingSchemaModuleKindGroup  = "group"
	RoutingSchemaMainModuleId     = "main"
	RoutingSchemaModulesLimit     = 1000
	RoutingSchemaModuleNameMaxLen = 100
)

type RoutingSchema struct {
	DomainRecord
	Name        string                     `json:"name" db:"name"`
	Type        string                     `json:"type" db:"type"`
	Schema      json.RawMessage            `json:"schema" db:"schema"`
	Payload     json.RawMessage            `json:"payload" db:"payload"`
	Description string                     `json:"description" db:"description"`
	Debug       bool                       `json:"debug" db:"debug"`
	Editor      bool                       `json:"editor" db:"editor"`
	Tags        StringArray                `json:"tags" db:"tags"`
	Note        string                     `json:"note" db:"note"`
	Modules     []*RoutingSchemaModuleItem `json:"modules" db:"modules"`
}

type RoutingSchemaModule struct {
	Id   string `json:"id"`
	Name string `json:"name"`
}

type RoutingSchemaModuleItem struct {
	Kind      string                `json:"kind"`
	Id        string                `json:"id"`
	Name      string                `json:"name"`
	Color     string                `json:"color,omitempty"`
	Collapsed bool                  `json:"collapsed,omitempty"`
	Modules   []RoutingSchemaModule `json:"modules,omitempty"`
}

type RoutingSchemaModuleListItem struct {
	Id      string  `json:"id" db:"id"`
	Name    string  `json:"name" db:"name"`
	Kind    string  `json:"kind" db:"kind"`
	GroupId *string `json:"group_id" db:"group_id"`
}

type SearchRoutingSchemaModule struct {
	ListRequest

	SchemaId int64
	Kind     *string
}

type SearchRoutingSchema struct {
	ListRequest
	Ids    []uint32
	Name   *string
	Editor bool
	Type   []string
	Tags   StringArray
}

type RoutingSchemaTag struct {
	Name string `json:"name" db:"name"`
	//Count uint32 `json:"count" db:"count"`
}

type SearchRoutingSchemaTag struct {
	ListRequest
	Type []string
}

func (RoutingSchema) DefaultOrder() string {
	return "-created_at"
}

func (a RoutingSchema) AllowFields() []string {
	return []string{"id", "domain_id", "name", "created_at", "created_by", "updated_at", "updated_by",
		"debug", "schema", "payload", "editor", "type", "tags", "modules"}
}

func (a RoutingSchema) DefaultFields() []string {
	return []string{"id", "name", "editor", "type", "tags"}
}

func (a RoutingSchema) EntityName() string {
	return "acr_routing_scheme_view"
}

type RoutingSchemaPath struct {
	UpdatedById int
	Name        *string                    `json:"name" db:"name"`
	Type        *string                    `json:"type" db:"type"`
	Schema      []byte                     `json:"schema" db:"scheme"`
	Payload     []byte                     `json:"payload" db:"payload"`
	Description *string                    `json:"description" db:"description"`
	Debug       *bool                      `json:"debug" db:"debug"`
	Editor      *bool                      `json:"editor" db:"editor"`
	Tags        []string                   `json:"tags" db:"tags"`
	Note        *string                    `json:"note" db:"note"`
	Modules     []*RoutingSchemaModuleItem `json:"modules" db:"modules"`
}

func (s *RoutingSchema) IsValid() AppError {
	return validateRoutingSchemaModules(s.Modules)
}

func (in *RoutingSchemaPath) IsValid() AppError {
	return validateRoutingSchemaModules(in.Modules)
}

func (s *RoutingSchema) ModulesToJson() string {
	if s.Modules == nil {
		return "[]"
	}

	b, _ := json.Marshal(s.Modules)

	return string(b)
}

func validateRoutingSchemaModules(items []*RoutingSchemaModuleItem) AppError {
	count := 0
	ids := make(map[string]struct{})

	addID := func(id string) AppError {
		if id == "" {
			return modulesError("id is required")
		}

		if _, ok := ids[id]; ok {
			return modulesError(fmt.Sprintf("duplicate id %q", id))
		}

		ids[id] = struct{}{}
		count++

		if count > RoutingSchemaModulesLimit {
			return modulesError(fmt.Sprintf("more than %d modules and groups", RoutingSchemaModulesLimit))
		}

		return nil
	}

	checkName := func(id, name string) AppError {
		if name == "" {
			return modulesError(fmt.Sprintf("name of %q is required", id))
		}

		if utf8.RuneCountInString(name) > RoutingSchemaModuleNameMaxLen {
			return modulesError(fmt.Sprintf("name of %q is longer than %d", id, RoutingSchemaModuleNameMaxLen))
		}

		return nil
	}

	for i, item := range items {
		if item == nil {
			return modulesError("empty item")
		}

		if err := addID(item.Id); err != nil {
			return err
		}

		if err := checkName(item.Id, item.Name); err != nil {
			return err
		}

		switch item.Kind {
		case RoutingSchemaModuleKindModule:
			if item.Id == RoutingSchemaMainModuleId && i != 0 {
				return modulesError("main module must be first")
			}
		case RoutingSchemaModuleKindGroup:
			if item.Color == "" {
				return modulesError(fmt.Sprintf("color of group %q is required", item.Id))
			}

			if len(item.Modules) == 0 {
				return modulesError(fmt.Sprintf("group %q has no modules", item.Id))
			}

			for _, m := range item.Modules {
				if m.Id == RoutingSchemaMainModuleId {
					return modulesError("main module can't be grouped")
				}

				if err := addID(m.Id); err != nil {
					return err
				}

				if err := checkName(m.Id, m.Name); err != nil {
					return err
				}
			}
		default:
			return modulesError(fmt.Sprintf("unknown kind %q", item.Kind))
		}
	}

	return nil
}

func modulesError(details string) AppError {
	return NewBadRequestError("model.routing_schema.is_valid.modules.app_error", details)
}

func (s *RoutingSchema) Patch(in *RoutingSchemaPath) {
	if in.Name != nil {
		s.Name = *in.Name
	}

	if in.Type != nil {
		s.Type = *in.Type
	}

	if in.Schema != nil {
		s.Schema = in.Schema
	}

	if in.Payload != nil {
		s.Payload = in.Payload
	}

	if in.Description != nil {
		s.Description = *in.Description
	}

	if in.Note != nil {
		s.Note = *in.Note
	}

	if in.Debug != nil {
		s.Debug = *in.Debug
	}

	if in.Editor != nil {
		s.Editor = *in.Editor
	}

	if in.Tags != nil {
		s.Tags = in.Tags
	}

	if in.Modules != nil {
		s.Modules = in.Modules
	}
}

type RoutingVariable struct {
	Id       int64  `json:"id" db:"id"`
	DomainId int64  `json:"domain_id" db:"domain_id"`
	Key      string `json:"key" db:"key"`
	Value    string `json:"value" db:"value"`
}

func (r *RoutingVariable) IsValid() AppError {
	//FIXME
	return nil
}

type RoutingOutboundCall struct {
	DomainRecord
	Name          string `json:"name" db:"name"`
	Description   string `json:"description" db:"description"`
	Schema        Lookup `json:"schema" db:"schema"`
	Position      int    `json:"position" db:"position"`
	Pattern       string `json:"pattern" db:"pattern"`
	Disabled      bool   `json:"disabled" db:"disabled"`
	AllowTransfer bool   `json:"allow_transfer" db:"allow_transfer"`
}

type SearchRoutingOutboundCall struct {
	ListRequest
	Ids           []uint32
	Name          *string
	SchemaIds     []uint32
	Pattern       *string
	Description   *string
	AllowTransfer *bool
}

func (RoutingOutboundCall) DefaultOrder() string {
	return "+position"
}

func (a RoutingOutboundCall) AllowFields() []string {
	return []string{"id", "domain_id", "name", "description", "created_at", "created_by", "updated_at", "updated_by",
		"pattern", "disabled", "allow_transfer", "schema", "position"}
}

func (a RoutingOutboundCall) DefaultFields() []string {
	return []string{"id", "name", "description",
		"pattern", "disabled", "allow_transfer", "schema", "position"}
}

func (a RoutingOutboundCall) EntityName() string {
	return "acr_routing_outbound_call_view"
}

type RoutingOutboundCallPatch struct {
	UpdatedById   int
	Name          *string `json:"name" db:"name"`
	Description   *string `json:"description" db:"description"`
	Schema        *Lookup `json:"schema" db:"scheme"`
	Pattern       *string `json:"pattern" db:"pattern"`
	Disabled      *bool   `json:"disabled" db:"disabled"`
	AllowTransfer *bool   `json:"allow_transfer" db:"allow_transfer"`
}

func (r *RoutingOutboundCall) Patch(patch *RoutingOutboundCallPatch) {
	if patch.Name != nil {
		r.Name = *patch.Name
	}

	if patch.Description != nil {
		r.Description = *patch.Description
	}

	if patch.Schema != nil {
		r.Schema = *patch.Schema
	}

	if patch.Pattern != nil {
		r.Pattern = *patch.Pattern
	}

	if patch.Disabled != nil {
		r.Disabled = *patch.Disabled
	}

	if patch.AllowTransfer != nil {
		r.AllowTransfer = *patch.AllowTransfer
	}
}

func (r *RoutingOutboundCall) GetSchemaId() *int {
	if r.Schema.Id == 0 {
		return nil
	}
	return &r.Schema.Id
}

func (s *RoutingOutboundCall) IsValid() AppError {
	//FIXME
	return nil
}
