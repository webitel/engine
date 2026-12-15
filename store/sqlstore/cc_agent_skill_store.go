package sqlstore

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/go-gorp/gorp"
	"github.com/lib/pq"
	"github.com/webitel/engine/model"
	"github.com/webitel/engine/store"
)

type SqlAgentSkillStore struct {
	SqlStore
}

func NewSqlAgentSkillStore(sqlStore SqlStore) store.AgentSkillStore {
	us := &SqlAgentSkillStore{sqlStore}
	return us
}

func (s SqlAgentSkillStore) Create(ctx context.Context, in *model.AgentSkill) (*model.AgentSkill, model.AppError) {
	var out *model.AgentSkill

	if err := inMasterTx(s.GetMaster(), func(tx *gorp.Transaction) error {
		if err := tx.WithContext(ctx).SelectOne(&out, `with tmp as (
    insert into call_center.cc_skill_in_agent (skill_id, agent_id, capacity, created_at, created_by, updated_at, updated_by, enabled)
    values (:SkillId, :AgentId, :Capacity, :CreatedAt, :CreatedBy, :UpdatedAt, :UpdatedBy, :Enabled)
    returning *
)
select tmp.id, call_center.cc_get_lookup(s.id, s.name) as skill, call_center.cc_get_lookup(a.id, wu.name) as agent, tmp.capacity, tmp.created_at,
	call_center.cc_get_lookup(c.id, c.name) as created_by, tmp.updated_at, call_center.cc_get_lookup(u.id, u.name) as updated_by, tmp.enabled
from tmp
    inner join call_center.cc_skill s on s.id = tmp.skill_id
    inner join call_center.cc_agent a on a.id = tmp.agent_id
    inner join directory.wbt_user wu on a.user_id = wu.id
    left join directory.wbt_user c on c.id = tmp.created_by
    left join directory.wbt_user u on u.id = tmp.updated_by`,
			map[string]any{
				"SkillId":   in.Skill.Id,
				"AgentId":   in.Agent.Id,
				"Capacity":  in.Capacity,
				"CreatedAt": in.CreatedAt,
				"CreatedBy": in.CreatedBy.GetSafeId(),
				"UpdatedAt": in.UpdatedAt,
				"UpdatedBy": in.UpdatedBy.GetSafeId(),
				"Enabled":   in.Enabled,
			}); err != nil {
			return err
		}

		return refreshSkillInAgentEffective(ctx, tx, []int64{int64(in.Agent.Id)})
	}); err != nil {
		return nil, model.NewCustomCodeError(
			"store.sql_skill_in_agent.create.app_error",
			fmt.Sprintf("AgentId=%v, SkillId=%v %s", in.Agent.Id, in.Skill.Id, err.Error()),
			extractCodeFromErr(err),
		)
	}

	return out, nil
}

func (s SqlAgentSkillStore) BulkCreate(ctx context.Context, domainId, agentId int64, skills []*model.AgentSkill) ([]int64, model.AppError) {
	var err error
	var stmp *sql.Stmt
	var tx *gorp.Transaction
	tx, err = s.GetMaster().Begin()
	if err != nil {
		if tx != nil {
			tx.Rollback()
		}
		return nil, model.NewInternalError("store.sql_skill_in_agent.bulk_save.app_error", err.Error())
	}

	_, err = tx.WithContext(ctx).Exec("CREATE temp table cc_skill_in_agent_tmp ON COMMIT DROP as table call_center.cc_skill_in_agent with no data")
	if err != nil {
		if tx != nil {
			tx.Rollback()
		}
		return nil, model.NewInternalError("store.sql_skill_in_agent.bulk_save.app_error", err.Error())
	}

	stmp, err = tx.Prepare(pq.CopyIn("cc_skill_in_agent_tmp", "id", "skill_id", "agent_id", "capacity", "created_at", "created_by",
		"updated_at", "updated_by", "enabled"))
	if err != nil {
		return nil, model.NewInternalError("store.sql_skill_in_agent.bulk_save.app_error", err.Error())
	}

	defer stmp.Close()
	result := make([]int64, 0, len(skills))
	for k, v := range skills {
		_, err = stmp.Exec(k, v.Skill.GetSafeId(), agentId, v.Capacity, v.CreatedAt, v.CreatedBy.GetSafeId(), v.CreatedAt,
			v.CreatedBy.GetSafeId(), v.Enabled)
		if err != nil {
			goto _error
		}
	}

	_, err = stmp.Exec()
	if err != nil {
		goto _error
	} else {

		_, err = tx.Select(&result, `with i as (
			insert into call_center.cc_skill_in_agent (skill_id, agent_id, capacity, created_at, created_by, updated_at, updated_by, enabled)
			select t.skill_id, t.agent_id, t.capacity, t.created_at, t.created_by, t.updated_at, t.updated_by, t.enabled
			from cc_skill_in_agent_tmp t
				inner join call_center.cc_skill s on s.id = t.skill_id
			where s.domain_id = :DomainId
			returning id
		)
		select id from i`, map[string]interface{}{
			"DomainId": domainId,
		})
		if err != nil {
			goto _error
		}
	}

	if err = refreshSkillInAgentEffective(ctx, tx, []int64{agentId}); err != nil {
		goto _error
	}

	err = tx.Commit()
	if err != nil {
		return nil, model.NewCustomCodeError("store.sql_skill_in_agent.bulk_save.app_error", err.Error(), extractCodeFromErr(err))
	}

	return result, nil

_error:
	tx.Rollback()
	return nil, model.NewCustomCodeError("store.sql_skill_in_agent.bulk_save.app_error", err.Error(), extractCodeFromErr(err))
}

func (s SqlAgentSkillStore) GetAllPage(ctx context.Context, domainId int64, search *model.SearchAgentSkillList) ([]*model.AgentSkill, model.AppError) {
	var (
		filters = map[string]any{
			"DomainID":   domainId,
			"AgentIDs":   pq.Array(search.AgentIds),
			"IDs":        pq.Array(search.Ids),
			"SkillIDs":   pq.Array(search.SkillIds),
			"Q":          search.GetQ(),
			"AgentScope": model.AGENT,
			"SkillScope": model.SKILL,
			"QScopes":    pq.Array(search.QScopes),
		}

		query = `
			domain_id = :DomainID
			and (:AgentIDs::int[] isnull or agent_id = any(:AgentIDs))
			and (:IDs::int[] isnull or id = any(:IDs))
			and (:SkillIDs::int[] isnull or skill_id = any(:SkillIDs))
			and (:SkillIDs::int[] isnull or not exists(
				select 1
				from call_center.cc_agent a
					inner join directory.wbt_user u on u.id = a.user_id
				where a.id = t.agent_id and u.deleted_at notnull
			))
			and (
				:Q::varchar isnull
				or (:AgentScope::int = any(:QScopes::int[]) and agent_name ilike :Q::varchar)
				or (:SkillScope::int = any(:QScopes::int[]) and skill_name ilike :Q::varchar)
			)
		`

		agentSkill []*model.AgentSkill
	)

	if err := s.ListQuery(ctx, &agentSkill, search.ListRequest, query, new(model.AgentSkill), filters); err != nil {
		return nil, model.NewCustomCodeError(
			"store.sql_skill_in_agent.get_all.app_error",
			err.Error(),
			extractCodeFromErr(err),
		)
	}

	return agentSkill, nil
}

func (s SqlAgentSkillStore) HasDisabledSkill(ctx context.Context, domainId int64, skillId int64, q *string) (bool, uint32, model.AppError) {
	query := `
		with filtered_cte as (
			select s.enabled
			from call_center.cc_skill_in_agent_view s
			where s.domain_id = :DomainId::int8
			and s.skill_id = :SkillId::int
			and (:Q::varchar is null or s.agent_name ilike :Q::varchar)
		)
		select
			coalesce(bool_or(f.enabled = false), false) exists_disabled,
			coalesce(case when bool_and(f.enabled) then count(*) filter (where f.enabled = true)
				else count(*) filter (where f.enabled = false)
			end, 0) as potential_rows
		from filtered_cte f
	`

	response := struct {
		ExistsDisabled bool   `json:"exists_disabled" db:"exists_disabled"`
		PotentialRows  uint32 `json:"potential_rows" db:"potential_rows"`
	}{}

	err := s.GetReplica().WithContext(ctx).SelectOne(&response, query, map[string]any{
		"DomainId": domainId,
		"SkillId":  skillId,
		"Q":        q,
	})
	if err != nil {
		return false, 0, model.NewCustomCodeError("store.sql_skill_in_agent.has_disabled.app_error", err.Error(), extractCodeFromErr(err))
	}

	return response.ExistsDisabled, response.PotentialRows, nil
}

func (s SqlAgentSkillStore) GetById(ctx context.Context, domainId, agentId, id int64) (*model.AgentSkill, model.AppError) {
	var agentSkill *model.AgentSkill

	if err := s.GetReplica().WithContext(ctx).SelectOne(&agentSkill,
		`select tmp.id, call_center.cc_get_lookup(s.id, s.name) as skill, call_center.cc_get_lookup(a.id, wu.name) as agent, tmp.capacity, tmp.created_at,
	call_center.cc_get_lookup(c.id, c.name) as created_by, tmp.updated_at, call_center.cc_get_lookup(u.id, u.name) as updated_by, tmp.enabled
from call_center.cc_skill_in_agent tmp
    inner join call_center.cc_skill s on s.id = tmp.skill_id
    inner join call_center.cc_agent a on a.id = tmp.agent_id
    inner join directory.wbt_user wu on a.user_id = wu.id
    left join directory.wbt_user c on c.id = tmp.created_by
    left join directory.wbt_user u on u.id = tmp.updated_by
where tmp.id = :Id and tmp.agent_id = :AgentId and a.domain_id = :DomainId
`, map[string]interface{}{"DomainId": domainId, "Id": id, "AgentId": agentId}); err != nil {
		return nil, model.NewCustomCodeError("store.sql_skill_in_agent.get_all.app_error", err.Error(), extractCodeFromErr(err))
	} else {
		return agentSkill, nil
	}
}

func (s SqlAgentSkillStore) Update(ctx context.Context, agentSkill *model.AgentSkill) (*model.AgentSkill, model.AppError) {
	var out *model.AgentSkill

	err := inMasterTx(s.GetMaster(), func(tx *gorp.Transaction) error {
		if err := tx.WithContext(ctx).SelectOne(&out, `with tmp as (
    update call_center.cc_skill_in_agent s
        set updated_at = :UpdatedAt,
            updated_by = :UpdatedBy,
            skill_id = :SkillId,
            capacity = :Capacity,
			enabled = :Enabled
    where s.id = :Id and s.agent_id = :AgentId
    returning *
)
select tmp.id, call_center.cc_get_lookup(s.id, s.name) as skill, call_center.cc_get_lookup(a.id, wu.name) as agent, tmp.capacity, tmp.created_at,
	call_center.cc_get_lookup(c.id, c.name) as created_by, tmp.updated_at, call_center.cc_get_lookup(u.id, u.name) as updated_by, tmp.enabled
from tmp
    inner join call_center.cc_skill s on s.id = tmp.skill_id
    inner join call_center.cc_agent a on a.id = tmp.agent_id
    inner join directory.wbt_user wu on a.user_id = wu.id
    left join directory.wbt_user c on c.id = tmp.created_by
    left join directory.wbt_user u on u.id = tmp.updated_by`, map[string]interface{}{
			"UpdatedAt": agentSkill.UpdatedAt,
			"UpdatedBy": agentSkill.UpdatedBy.GetSafeId(),
			"SkillId":   agentSkill.Skill.Id,
			"Capacity":  agentSkill.Capacity,
			"Id":        agentSkill.Id,
			"AgentId":   agentSkill.Agent.Id,
			"Enabled":   agentSkill.Enabled,
		}); err != nil {
			return err
		}

		return refreshSkillInAgentEffective(ctx, tx, []int64{int64(agentSkill.Agent.Id)})
	})
	if err != nil {
		return nil, model.NewCustomCodeError("store.sql_skill_in_agent.update.app_error", fmt.Sprintf("Id=%v, %s", agentSkill.Id, err.Error()), extractCodeFromErr(err))
	}
	return out, nil
}

func (s SqlAgentSkillStore) UpdateMany(ctx context.Context, domainId int64, search model.SearchAgentSkill, path model.AgentSkillPatch) ([]*model.AgentSkill, model.AppError) {
	var res []*model.AgentSkill

	err := inMasterTx(s.GetMaster(), func(tx *gorp.Transaction) error {
		if _, err := tx.WithContext(ctx).Select(&res, `with tmp as (
    update call_center.cc_skill_in_agent
        set capacity = coalesce(:Capacity, capacity),
            enabled = coalesce(:Enabled, enabled),
			skill_id = coalesce(:SkillId, skill_id),
            updated_by = :UpdatedBy,
            updated_at = :UpdatedAt
    where id in (
            select sa.id
            from call_center.cc_skill_in_agent sa
                inner join call_center.cc_skill s on s.id = sa.skill_id
				inner join call_center.cc_agent ca on ca.id = sa.agent_id
				inner join directory.wbt_user wu on wu.id = ca.user_id
            where s.domain_id = :DomainId
                            and (:AgentIds::int[] isnull or agent_id = any(:AgentIds))
                            and (:Ids::int[] isnull or sa.id = any(:Ids))
                            and (:SkillIds::int[] isnull or sa.skill_id = any(:SkillIds))
							and (:Q::varchar is null or coalesce(wu.name, wu.username) ilike :Q::varchar)
							and wu.deleted_at isnull
    )
   returning *
)
select tmp.id, call_center.cc_get_lookup(s.id, s.name) as skill, call_center.cc_get_lookup(a.id, wu.name) as agent, tmp.capacity, tmp.created_at,
	call_center.cc_get_lookup(c.id, c.name) as created_by, tmp.updated_at, call_center.cc_get_lookup(u.id, u.name) as updated_by, tmp.enabled
from tmp
    inner join call_center.cc_skill s on s.id = tmp.skill_id
    inner join call_center.cc_agent a on a.id = tmp.agent_id
    inner join directory.wbt_user wu on a.user_id = wu.id
    left join directory.wbt_user c on c.id = tmp.created_by
    left join directory.wbt_user u on u.id = tmp.updated_by`, map[string]interface{}{
			"DomainId":  domainId,
			"AgentIds":  pq.Array(search.AgentIds),
			"Ids":       pq.Array(search.Ids),
			"SkillIds":  pq.Array(search.SkillIds),
			"Capacity":  path.Capacity,
			"Enabled":   path.Enabled,
			"UpdatedBy": path.UpdatedBy.GetSafeId(),
			"UpdatedAt": path.UpdatedAt,
			"SkillId":   path.Skill.GetSafeId(),
			"Q":         path.GetQ(),
		}); err != nil {
			return err
		}

		return refreshSkillInAgentEffective(ctx, tx, agentSkillAgentIds(res))
	})

	if err != nil {
		return nil, model.NewCustomCodeError("store.sql_skill_in_agent.update_many.app_error", fmt.Sprintf("Query=%v, %s", search, err.Error()), extractCodeFromErr(err))
	}

	return res, nil
}

func (s SqlAgentSkillStore) DeleteById(ctx context.Context, agentId, id int64) model.AppError {
	if err := inMasterTx(s.GetMaster(), func(tx *gorp.Transaction) error {
		if _, err := tx.WithContext(ctx).Exec(`delete from call_center.cc_skill_in_agent a
where a.id = :Id and a.agent_id = :AgentId`,
			map[string]interface{}{"Id": id, "AgentId": agentId}); err != nil {
			return err
		}

		return refreshSkillInAgentEffective(ctx, tx, []int64{agentId})
	}); err != nil {
		return model.NewCustomCodeError("store.sql_skill_in_agent.delete.app_error", fmt.Sprintf("Id=%v, %s", id, err.Error()), extractCodeFromErr(err))
	}
	return nil
}

func (s SqlAgentSkillStore) Delete(ctx context.Context, domainId int64, search model.SearchAgentSkill) ([]*model.AgentSkill, model.AppError) {
	var res []*model.AgentSkill

	err := inMasterTx(s.GetMaster(), func(tx *gorp.Transaction) error {
		if _, err := tx.WithContext(ctx).Select(&res, `with tmp as (
    delete from call_center.cc_skill_in_agent
    where id in (
            select sa.id
            from call_center.cc_skill_in_agent sa
                inner join call_center.cc_skill s on s.id = sa.skill_id
				inner join call_center.cc_agent ca on ca.id = sa.agent_id
				inner join directory.wbt_user wu on wu.id = ca.user_id
            where s.domain_id = :DomainId
                            and (:AgentIds::int[] isnull or sa.agent_id = any(:AgentIds))
                            and (:Ids::int[] isnull or sa.id = any(:Ids))
                            and (:SkillIds::int[] isnull or sa.skill_id = any(:SkillIds))
							and wu.deleted_at isnull
    )
   returning *
)
select tmp.id, call_center.cc_get_lookup(s.id, s.name) as skill, call_center.cc_get_lookup(a.id, wu.name) as agent, tmp.capacity, tmp.created_at,
	call_center.cc_get_lookup(c.id, c.name) as created_by, tmp.updated_at, call_center.cc_get_lookup(u.id, u.name) as updated_by, tmp.enabled
from tmp
    inner join call_center.cc_skill s on s.id = tmp.skill_id
    inner join call_center.cc_agent a on a.id = tmp.agent_id
    inner join directory.wbt_user wu on a.user_id = wu.id
    left join directory.wbt_user c on c.id = tmp.created_by
    left join directory.wbt_user u on u.id = tmp.updated_by`, map[string]interface{}{
			"DomainId": domainId,
			"AgentIds": pq.Array(search.AgentIds),
			"Ids":      pq.Array(search.Ids),
			"SkillIds": pq.Array(search.SkillIds),
		}); err != nil {
			return err
		}

		return refreshSkillInAgentEffective(ctx, tx, agentSkillAgentIds(res))
	})

	if err != nil {
		return nil, model.NewCustomCodeError("store.sql_skill_in_agent.delete.app_error", fmt.Sprintf("Query=%v, %s", search, err.Error()), extractCodeFromErr(err))
	}

	return res, nil
}

func (s SqlAgentSkillStore) CreateMany(ctx context.Context, domainId int64, in *model.AgentsSkills) ([]*model.AgentSkill, model.AppError) {
	var items []*model.AgentSkill

	err := inMasterTx(s.GetMaster(), func(tx *gorp.Transaction) error {
		if _, err := tx.WithContext(ctx).Select(&items, `with tmp as (
    insert into call_center.cc_skill_in_agent (skill_id, agent_id, capacity, created_at, created_by, updated_at,
                                               updated_by, enabled)
        select s as skill_id,
               a as agent_id,
               :Capacity,
               :CreatedAt,
               :CreatedBy,
               :UpdatedAt,
               :UpdatedBy,
               :Enabled
        from unnest(:Agents::int[]) a,
             unnest(:Skill::int[]) s
        where exists(select 1 from call_center.cc_skill ss where ss.id = s and ss.domain_id = :DomainId)
            and exists(select 1 from call_center.cc_agent aa where aa.id = a and aa.domain_id = :DomainId)
		returning *
	)
select tmp.id, call_center.cc_get_lookup(s.id, s.name) as skill, call_center.cc_get_lookup(a.id, wu.name) as agent, tmp.capacity, tmp.created_at,
	call_center.cc_get_lookup(c.id, c.name) as created_by, tmp.updated_at, call_center.cc_get_lookup(u.id, u.name) as updated_by, tmp.enabled
from tmp
    inner join call_center.cc_skill s on s.id = tmp.skill_id
    inner join call_center.cc_agent a on a.id = tmp.agent_id
    inner join directory.wbt_user wu on a.user_id = wu.id
    left join directory.wbt_user c on c.id = tmp.created_by
    left join directory.wbt_user u on u.id = tmp.updated_by`, map[string]interface{}{
			"DomainId":  domainId,
			"Agents":    pq.Array(in.AgentIds),
			"Skill":     pq.Array(in.SkillIds),
			"Capacity":  in.Capacity,
			"Enabled":   in.Enabled,
			"CreatedAt": in.CreatedAt,
			"CreatedBy": in.CreatedBy.GetSafeId(),
			"UpdatedAt": in.UpdatedAt,
			"UpdatedBy": in.UpdatedBy.GetSafeId(),
		}); err != nil {
			return err
		}

		return refreshSkillInAgentEffective(ctx, tx, agentSkillAgentIds(items))
	})

	if err != nil {
		return nil, model.NewCustomCodeError("store.sql_skill_in_agent.create_many.app_error", fmt.Sprintf("AgentIds=%v, SkillIds=%v %s", in.AgentIds, in.SkillIds, err.Error()), extractCodeFromErr(err))
	}

	return items, nil
}

func agentSkillAgentIds(items []*model.AgentSkill) []int64 {
	ids := make([]int64, 0, len(items))
	for _, v := range items {
		if v.Agent != nil {
			ids = append(ids, int64(v.Agent.Id))
		}
	}

	return ids
}
