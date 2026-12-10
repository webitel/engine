package model

import (
	"time"

	"github.com/webitel/webitel-go-kit/pkg/sqlkit/order"
)

type QuickReply struct {
	AclRecord

	Id      int       `json:"id" db:"id"`
	Name    string    `json:"name" db:"name"`
	Text    string    `json:"text" db:"text"`
	Queues  []*Lookup `json:"queue" db:"queues"`
	Teams   []*Lookup `json:"team" db:"teams"`
	Article *Lookup   `json:"article" db:"article"`
	Channel string    `json:"channel" db:"channel"`
	Html    string    `json:"html" db:"html"`
}

type SearchQuickReply struct {
	ListRequest

	Queue   []uint32
	Ids     []uint32
	Name    *string
	Channel string

	RestrictToAgent bool
}

type QuickReplyPatch struct {
	UpdatedAt *time.Time `json:"updated_at"`
	UpdatedBy Lookup     `json:"updated_by"`
	Name      *string    `json:"name"`
	Text      *string    `json:"text"`
	Queues    []*Lookup  `json:"queue" db:"queues"`
	Teams     []*Lookup  `json:"team" db:"teams"`
	Article   *Lookup    `json:"article" db:"article"`
	Html      *string    `json:"html"`
	// Fields is the PATCH mask; only Email replies use it.
	Fields []string `json:"fields"`
}

func (QuickReply) SortExprs() map[string]order.ExprFunc {
	return map[string]order.ExprFunc{
		"agent_priority": func(d order.Direction) order.Clauses {
			return order.Clauses{{Expr: "agent_priority", Dir: d}}
		},
	}
}

func (QuickReply) AllowFields() []string {
	return []string{"id", "created_by", "created_at", "updated_by", "updated_at", "name", "text", "teams", "queues", "channel", "html"}
}

func (QuickReply) DefaultOrder() string {
	return "-created_at"
}

func (QuickReply) DefaultFields() []string {
	return []string{"id", "created_at", "created_by", "updated_at", "updated_by", "name", "text", "teams", "queues"}
}

func (QuickReply) EntityName() string {
	return "cc_quick_reply_list"
}

func (p *QuickReply) Patch(patch *QuickReplyPatch) {
	p.UpdatedAt = patch.UpdatedAt
	p.UpdatedBy = &patch.UpdatedBy

	if patch.Name != nil {
		p.Name = *patch.Name
	}

	if patch.Text != nil {
		p.Text = *patch.Text
	}

	if patch.Queues != nil {
		p.Queues = patch.Queues
	}

	if patch.Teams != nil {
		p.Teams = patch.Teams
	}

	if patch.Article != nil {
		p.Article = patch.Article
	}
}

// Todo
func (r *QuickReply) IsValid() AppError {
	return nil
}
