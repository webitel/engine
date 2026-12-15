package sqlstore

import (
	"context"
	"errors"
	"fmt"

	"github.com/go-gorp/gorp"
	"github.com/lib/pq"
)

const refreshSkillInAgentEffectiveQuery = `with src as (
    select sa.agent_id, sa.skill_id, sa.capacity, sa.enabled, '{}'::bigint[] as skill_group_ids
    from call_center.cc_skill_in_agent sa
    where sa.agent_id = any(:AgentIds::int[])
    union all
    select aig.agent_id, sig.skill_id, max(sig.capacity), true, array_agg(g.id order by g.id)
    from call_center.cc_agent_in_skill_group aig
        join call_center.cc_agent a on a.id = aig.agent_id
        join call_center.cc_skill_group g on g.id = aig.skill_group_id and g.domain_id = a.domain_id
        join call_center.cc_skill_in_group sig on sig.skill_group_id = g.id
    where aig.agent_id = any(:AgentIds::int[])
      and not exists(select 1
                     from call_center.cc_skill_in_agent sa
                     where sa.agent_id = aig.agent_id
                       and sa.skill_id = sig.skill_id)
    group by aig.agent_id, sig.skill_id
), del as (
    delete from call_center.cc_skill_in_agent_effective e
    where e.agent_id = any(:AgentIds::int[])
      and not exists(select 1 from src where src.agent_id = e.agent_id and src.skill_id = e.skill_id)
)
insert into call_center.cc_skill_in_agent_effective (agent_id, skill_id, capacity, enabled, skill_group_ids)
select src.agent_id, src.skill_id, src.capacity, src.enabled, src.skill_group_ids
from src
on conflict (agent_id, skill_id) do update
    set capacity        = excluded.capacity,
        enabled         = excluded.enabled,
        skill_group_ids = excluded.skill_group_ids
    where (cc_skill_in_agent_effective.capacity, cc_skill_in_agent_effective.enabled, cc_skill_in_agent_effective.skill_group_ids)
        is distinct from (excluded.capacity, excluded.enabled, excluded.skill_group_ids)`

func refreshSkillInAgentEffective(ctx context.Context, ex gorp.SqlExecutor, agentIds []int64) error {
	if len(agentIds) == 0 {
		return nil
	}

	if _, err := ex.WithContext(ctx).Exec(refreshSkillInAgentEffectiveQuery, map[string]any{
		"AgentIds": pq.Array(agentIds),
	}); err != nil {
		return fmt.Errorf("refresh effective agent skills: %w", err)
	}

	return nil
}

func inMasterTx(db *gorp.DbMap, fn func(tx *gorp.Transaction) error) error {
	tx, err := db.Begin()
	if err != nil {
		return err
	}

	if err = fn(tx); err != nil {
		return errors.Join(err, tx.Rollback())
	}

	return tx.Commit()
}
