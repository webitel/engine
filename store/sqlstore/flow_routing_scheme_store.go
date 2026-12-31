package sqlstore

import (
	"context"
	"fmt"

	"github.com/lib/pq"

	"github.com/webitel/engine/model"
	"github.com/webitel/engine/store"
	"github.com/webitel/webitel-go-kit/pkg/sqlkit/order"
)

type SqlRoutingSchemaStore struct {
	SqlStore
}

func NewSqlRoutingSchemaStore(sqlStore SqlStore) store.RoutingSchemaStore {
	us := &SqlRoutingSchemaStore{sqlStore}
	return us
}

func (s SqlRoutingSchemaStore) Create(ctx context.Context, scheme *model.RoutingSchema) (*model.RoutingSchema, model.AppError) {
	var out *model.RoutingSchema
	if err := s.GetMaster().WithContext(ctx).SelectOne(&out, `with s as (
    insert into flow.acr_routing_scheme (domain_id, name, scheme, payload, type, created_at, created_by, updated_at, updated_by, debug, editor, tags, modules)
    values (:DomainId, :Name, :Scheme, :Payload, :Type, :CreatedAt, :CreatedBy, :UpdatedAt, :UpdatedBy, :Debug, :Editor, call_center.cc_array_merge(:Tags::varchar[], '{}'), :Modules::jsonb)
    returning *
)
select s.id, s.domain_id, s.name, s.created_at, call_center.cc_get_lookup(c.id, c.name) as created_by,
    s.updated_at, call_center.cc_get_lookup(u.id, u.name) as updated_by, s.scheme as schema, s.payload, debug, s.type, s.editor, s.modules
from s
    left join directory.wbt_user c on c.id = s.created_by
    left join directory.wbt_user u on u.id = s.updated_by`,
		map[string]any{
			"DomainId":  scheme.DomainId,
			"Name":      scheme.Name,
			"Scheme":    scheme.Schema,
			"Payload":   scheme.Payload,
			"Type":      scheme.Type,
			"CreatedAt": scheme.CreatedAt,
			"CreatedBy": scheme.CreatedBy.GetSafeId(),
			"UpdatedAt": scheme.UpdatedAt,
			"UpdatedBy": scheme.UpdatedBy.GetSafeId(),
			"Debug":     scheme.Debug,
			"Editor":    scheme.Editor,
			"Tags":      pq.Array(scheme.Tags),
			"Modules":   scheme.ModulesToJson(),
		}); err != nil {
		if isDuplicationViolationErrorCode(err) {
			return nil, model.NewCustomCodeError("store.sql_routing_schema.save.valid.name", fmt.Sprintf("name=\"%v\" already exists", scheme.Name), extractCodeFromErr(err))
		}
		return nil, model.NewCustomCodeError("store.sql_routing_schema.save.app_error", fmt.Sprintf("name=%v", scheme.Name), extractCodeFromErr(err))
	} else {
		return out, nil
	}
}

func (s SqlRoutingSchemaStore) GetAllPage(ctx context.Context, domainId int64, search *model.SearchRoutingSchema) ([]*model.RoutingSchema, model.AppError) {
	var schemes []*model.RoutingSchema

	f := map[string]any{
		"DomainId": domainId,
		"Q":        search.GetQ(),
		"Ids":      pq.Array(search.Ids),
		"Name":     search.Name,
		"Types":    pq.Array(search.Type),
		"Editor":   search.Editor,
		"Tags":     pq.Array(search.Tags),
	}

	err := s.ListQueryFromSchema(ctx, &schemes, "flow", search.ListRequest,
		`domain_id = :DomainId
				and (:Q::text isnull or ( name ilike :Q::varchar  ))
				and (:Ids::int4[] isnull or id = any(:Ids))
				and (:Types::varchar[] isnull or "type" = any(:Types::varchar[]))
				and (not :Editor::bool is true or editor = true)
				and (:Name::text isnull or name = :Name)
				and (:Tags::varchar[] isnull or tags && :Tags::varchar[])
			`,
		model.RoutingSchema{}, f)

	if err != nil {
		return nil, model.NewCustomCodeError("store.sql_routing_schema.get_all.app_error", err.Error(), extractCodeFromErr(err))
	} else {
		return schemes, nil
	}
}

func (s SqlRoutingSchemaStore) Get(ctx context.Context, domainId, id int64) (*model.RoutingSchema, model.AppError) {
	var rScheme *model.RoutingSchema
	if err := s.GetReplica().WithContext(ctx).SelectOne(&rScheme, `select s.id,
       s.domain_id,
       s.name,
       s.created_at,
       call_center.cc_get_lookup(c.id, c.name) as created_by,
       s.updated_at,
       call_center.cc_get_lookup(u.id, u.name) as updated_by,
       s.scheme                                as schema,
       s.payload,
       debug,
       editor,
       s.type,
       s.tags,
       s.modules
from flow.acr_routing_scheme s
         left join directory.wbt_user c on c.id = s.created_by
         left join directory.wbt_user u on u.id = s.updated_by
where s.id = :Id
  and s.domain_id = :DomainId
order by s.id`, map[string]any{"Id": id, "DomainId": domainId}); err != nil {
		return nil, model.NewCustomCodeError("store.sql_routing_schema.get.app_error", fmt.Sprintf("Id=%v, %s", id, err.Error()), extractCodeFromErr(err))
	} else {
		return rScheme, nil
	}
}

func (s SqlRoutingSchemaStore) Update(ctx context.Context, scheme *model.RoutingSchema) (*model.RoutingSchema, model.AppError) {
	err := s.GetMaster().WithContext(ctx).SelectOne(&scheme, `with s as (
    update flow.acr_routing_scheme s
    set name = :Name,
        scheme = :Scheme,
        payload = :Payload,
        type = :Type,
        updated_at = :UpdatedAt,
        updated_by = :UpdatedBy,
		description = :Description,
		debug = :Debug,
		editor = :Editor,
		tags = call_center.cc_array_merge(:Tags::varchar[], '{}'),
		note = :Note,
		modules = :Modules::jsonb
    where s.id = :Id and s.domain_id = :Domain
    returning *
)
select s.id, s.domain_id, s.description, s.name, s.created_at, call_center.cc_get_lookup(c.id, c.name) as created_by,
    s.updated_at, call_center.cc_get_lookup(u.id, u.name) as updated_by, s.scheme as schema, s.payload, s.debug, s.type, s.tags, s.editor, s.modules
from s
    left join directory.wbt_user c on c.id = s.created_by
    left join directory.wbt_user u on u.id = s.updated_by`, map[string]any{
		"Name":        scheme.Name,
		"Scheme":      scheme.Schema,
		"Payload":     scheme.Payload,
		"Type":        scheme.Type,
		"UpdatedAt":   scheme.UpdatedAt,
		"UpdatedBy":   scheme.UpdatedBy.GetSafeId(),
		"Id":          scheme.Id,
		"Domain":      scheme.DomainId,
		"Description": scheme.Description,
		"Debug":       scheme.Debug,
		"Editor":      scheme.Editor,
		"Tags":        pq.Array(scheme.Tags),
		"Note":        scheme.Note,
		"Modules":     scheme.ModulesToJson(),
	})
	if err != nil {
		if isDuplicationViolationErrorCode(err) {
			return nil, model.NewCustomCodeError("store.sql_routing_schema.save.valid.name", fmt.Sprintf("name=\"%v\" already exists", scheme.Name), extractCodeFromErr(err))
		}
		return nil, model.NewCustomCodeError("store.sql_routing_schema.update.app_error", fmt.Sprintf("Id=%v, %s", scheme.Id, err.Error()), extractCodeFromErr(err))
	}
	return scheme, nil
}

func (s SqlRoutingSchemaStore) Delete(ctx context.Context, domainId, id int64) model.AppError {
	if _, err := s.GetMaster().WithContext(ctx).Exec(`delete from flow.acr_routing_scheme c where c.id=:Id and c.domain_id = :DomainId`,
		map[string]any{"Id": id, "DomainId": domainId}); err != nil {
		return model.NewInternalError("store.sql_routing_schema.delete.app_error", fmt.Sprintf("Id=%v, %s", id, err.Error()))
	}
	return nil
}

var routingSchemaTagSort = order.New(order.Columns(map[string]string{
	"name": "name",
}), order.WithDefaults(order.Field{Name: "name", Dir: order.Asc}))

// todo
func (s SqlRoutingSchemaStore) ListTags(ctx context.Context, domainId int64, search *model.SearchRoutingSchemaTag) ([]*model.RoutingSchemaTag, model.AppError) {
	sort, err := routingSchemaTagSort.SQL([]string{search.Sort})
	if err != nil {
		return nil, model.NewBadRequestError("sqlstore.flow_routing_scheme_store.list", err.Error())
	}

	var res []*model.RoutingSchemaTag
	q := `with tags as (
    select distinct tag as name
    from flow.acr_routing_scheme s,
         unnest(s.tags) tag
    where s.domain_id = :DomainId
        and (:Q::varchar isnull or tag ilike :Q::varchar)
        and (:Type::varchar[] isnull or s.type = any(:Type::varchar[]))
)
select *
from tags
order by %s
limit :Limit
offset :Offset`

	_, err = s.GetReplica().WithContext(ctx).Select(&res, fmt.Sprintf(q, sort), map[string]any{
		"DomainId": domainId,
		"Q":        search.GetQ(),
		"Limit":    search.GetLimit(),
		"Offset":   search.GetOffset(),
		"Type":     pq.Array(search.Type),
	})
	if err != nil {
		return nil, model.NewCustomCodeError("store.sql_routing_schema.tag_list.app_error", err.Error(), extractCodeFromErr(err))
	}

	return res, nil
}

var routingSchemaModuleSort = order.New(order.Columns(map[string]string{
	"name": "name",
	"kind": "kind",
}), order.WithDefaults(order.Field{Name: "name", Dir: order.Asc}))

func (s SqlRoutingSchemaStore) SearchModules(ctx context.Context, domainId int64, search *model.SearchRoutingSchemaModule) ([]*model.RoutingSchemaModuleListItem, model.AppError) {
	sort, err := routingSchemaModuleSort.SQL([]string{search.Sort})
	if err != nil {
		return nil, model.NewBadRequestError("sqlstore.flow_routing_scheme_store.search_modules", err.Error())
	}

	var res []*model.RoutingSchemaModuleListItem

	q := `with s as (
    select s.modules
    from flow.acr_routing_scheme s
    where s.id = :SchemaId
        and s.domain_id = :DomainId
),
items as (
    select i ->> 'id' as id, i ->> 'name' as name, i ->> 'kind' as kind, null::text as group_id
    from s,
         jsonb_array_elements(s.modules) i
    union all
    select m ->> 'id', m ->> 'name', 'module', g ->> 'id'
    from s,
         jsonb_array_elements(s.modules) g,
         jsonb_array_elements(g -> 'modules') m
    where g ->> 'kind' = 'group'
)
select id, name, kind, group_id
from items
where (:Q::varchar isnull or name ilike :Q::varchar)
    and (:Kind::varchar isnull or kind = :Kind::varchar)
order by %s, id
limit :Limit
offset :Offset`

	_, err = s.GetReplica().WithContext(ctx).Select(&res, fmt.Sprintf(q, sort), map[string]any{
		"DomainId": domainId,
		"SchemaId": search.SchemaId,
		"Q":        search.GetQ(),
		"Kind":     search.Kind,
		"Limit":    search.GetLimit(),
		"Offset":   search.GetOffset(),
	})
	if err != nil {
		return nil, model.NewCustomCodeError("store.sql_routing_schema.search_modules.app_error", err.Error(), extractCodeFromErr(err))
	}

	return res, nil
}
