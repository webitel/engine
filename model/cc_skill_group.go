package model

import "time"

type SkillGroup struct {
	Id          int64      `json:"id" db:"id"`
	DomainId    int64      `json:"domain_id" db:"domain_id"`
	Name        string     `json:"name" db:"name"`
	Description string     `json:"description" db:"description"`
	Skills      []*Lookup  `json:"skills" db:"skills"`
	CreatedAt   *time.Time `json:"created_at" db:"created_at"`
	CreatedBy   *Lookup    `json:"created_by" db:"created_by"`
	UpdatedAt   *time.Time `json:"updated_at" db:"updated_at"`
	UpdatedBy   *Lookup    `json:"updated_by" db:"updated_by"`
}

type SearchSkillGroup struct {
	ListRequest
	Ids []uint32
}

func (SkillGroup) DefaultOrder() string {
	return "name"
}

func (SkillGroup) AllowFields() []string {
	return []string{
		"id", "domain_id", "name", "description", "skills",
		"updated_at", "created_at", "created_by", "updated_by",
	}
}

func (SkillGroup) DefaultFields() []string {
	return []string{"id", "name", "description", "skills", "created_by", "updated_by"}
}

func (SkillGroup) EntityName() string {
	return "cc_skill_group_view"
}

func (s SkillGroup) IsValid() AppError {
	if s.Name == "" {
		return NewBadRequestError("model.skill_group.is_valid.name.app_error", "name is required")
	}
	return nil
}

type SkillGroupSkill struct {
	Id        int64   `json:"id" db:"id"`
	Skill     *Lookup `json:"skill" db:"skill"`
	Capacity  *int    `json:"capacity" db:"capacity"`
	CreatedAt int64   `json:"created_at" db:"created_at"`
	CreatedBy *Lookup `json:"created_by" db:"created_by"`
	UpdatedAt int64   `json:"updated_at" db:"updated_at"`
	UpdatedBy *Lookup `json:"updated_by" db:"updated_by"`
}

func (s *SkillGroupSkill) IsValid() AppError {
	if s.Skill.GetSafeId() == nil {
		return NewBadRequestError("model.skill_group_skill.is_valid.skill.app_error", "skill is required")
	}
	if s.Capacity == nil || *s.Capacity < 0 || *s.Capacity > 100 {
		return NewBadRequestError("model.skill_group_skill.is_valid.capacity.app_error", "capacity must be between 0 and 100")
	}
	return nil
}

type SearchSkillGroupSkill struct {
	ListRequest
	SkillGroupId int64
	Ids          []int64
}

type SkillGroupAgent struct {
	Id        int64   `json:"id" db:"id"`
	Agent     *Lookup `json:"agent" db:"agent"`
	Team      *Lookup `json:"team" db:"team"`
	CreatedAt int64   `json:"created_at" db:"created_at"`
	CreatedBy *Lookup `json:"created_by" db:"created_by"`
}

type SearchSkillGroupAgent struct {
	ListRequest
	SkillGroupId int64
	Ids          []int64
	AgentIds     []int64
}

type AgentSkillGroup struct {
	Id          int64     `json:"id" db:"id"`
	SkillGroup  *Lookup   `json:"skill_group" db:"skill_group"`
	Description string    `json:"description" db:"description"`
	Skills      []*Lookup `json:"skills" db:"skills"`
}

type SearchAgentSkillGroup struct {
	ListRequest
	AgentId int64
	Ids     []int64
}

func (SkillGroupSkill) EntityName() string {
	return "cc_skill_in_group_view"
}

func (SkillGroupSkill) DefaultOrder() string {
	return "skill"
}

func (SkillGroupSkill) AllowFields() []string {
	return []string{"id", "skill", "capacity"}
}

func (SkillGroupSkill) DefaultFields() []string {
	return []string{"id", "skill", "capacity"}
}

func (SkillGroupAgent) EntityName() string {
	return "cc_agent_in_skill_group_view"
}

func (SkillGroupAgent) DefaultOrder() string {
	return "agent"
}

func (SkillGroupAgent) AllowFields() []string {
	return []string{"id", "agent", "team"}
}

func (SkillGroupAgent) DefaultFields() []string {
	return []string{"id", "agent", "team"}
}

func (AgentSkillGroup) EntityName() string {
	return "cc_agent_in_skill_group_view"
}

func (AgentSkillGroup) DefaultOrder() string {
	return "skill_group"
}

func (AgentSkillGroup) AllowFields() []string {
	return []string{"id", "skill_group", "description", "skills"}
}

func (AgentSkillGroup) DefaultFields() []string {
	return []string{"id", "skill_group", "description", "skills"}
}
