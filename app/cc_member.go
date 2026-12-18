package app

import (
	"context"
	"net/http"

	"github.com/webitel/engine/gen/cc"
	"github.com/webitel/engine/model"
	"github.com/webitel/wlog"
	"golang.org/x/sync/errgroup"
)

func (app *App) resolveCommunicationTypeChannels(
	ctx context.Context,
	domainID int64,
	communications []*model.MemberCommunication,
	fillDefaults bool,
) (map[int]string, model.AppError) {
	ids := make([]uint32, 0, len(communications))
	seen := make(map[int]bool, len(communications))
	channelByID := make(map[int]string, len(communications))

	var def *model.CommunicationType

	for _, c := range communications {
		if c == nil {
			continue
		}

		if c.Type.Id < 1 && fillDefaults {
			if def == nil {
				var err model.AppError
				if def, err = app.defaultCommunicationType(ctx, domainID); err != nil {
					return nil, err
				}
			}

			c.Type = model.Lookup{Id: int(def.Id), Name: def.Name}
			channelByID[c.Type.Id] = def.Channel
			seen[c.Type.Id] = true

			continue
		}

		if c.Type.Id < 1 || seen[c.Type.Id] {
			continue
		}

		seen[c.Type.Id] = true
		ids = append(ids, uint32(c.Type.Id))
	}

	if len(ids) == 0 {
		return channelByID, nil
	}

	types, _, err := app.GetCommunicationTypePage(ctx, domainID, &model.SearchCommunicationType{
		ListRequest: model.ListRequest{PerPage: model.PER_PAGE_MAXIMUM},
		Ids:         ids,
	})
	if err != nil {
		return nil, err
	}

	for _, t := range types {
		channelByID[int(t.Id)] = t.Channel
	}

	return channelByID, nil
}

func (app *App) defaultCommunicationType(ctx context.Context, domainID int64) (*model.CommunicationType, model.AppError) {
	def, err := app.Store.CommunicationType().GetDefault(ctx, domainID, model.CommunicationChannelPhone)
	if err != nil {
		if err.GetStatusCode() == http.StatusNotFound {
			return nil, model.NewBadRequestError("app.member.communications.default_type.not_found",
				"channel="+model.CommunicationChannelPhone)
		}

		return nil, err
	}

	return def, nil
}

func (app *App) CreateMember(ctx context.Context, domainId int64, member *model.Member) (*model.Member, model.AppError) {
	q, err := app.GetQueueById(ctx, domainId, member.QueueId)
	if err != nil {
		return nil, err
	}

	if q.IsInbound() {
		return nil, model.NewBadRequestError("app.member.valid.queue", "Mismatch queue type")
	}

	channelByID, err := app.resolveCommunicationTypeChannels(ctx, domainId, member.Communications, true)
	if err != nil {
		return nil, err
	}

	if err = member.IsValid(app.MaxMemberCommunications()); err != nil {
		return nil, err
	}

	if err = model.ValidateMemberCommunicationDestinations(member.Communications, channelByID, member.Name); err != nil {
		return nil, err
	}

	member, err = app.Store.Member().Create(ctx, domainId, member)
	if err != nil {
		return nil, err
	}

	if member.HookCreated != nil {
		err = app.MessageQueue.SendStartFlow(ctx, domainId, *member.HookCreated, member)
		if err != nil {
			app.Log.Error("send hook start flow", wlog.Err(err))
		}

	}

	return member, nil
}

func (a *App) SearchMembers(ctx context.Context, domainId int64, search *model.SearchMemberRequest) ([]*model.Member, bool, model.AppError) {
	list, err := a.Store.Member().SearchMembers(ctx, domainId, search)
	if err != nil {
		return nil, false, err
	}
	search.RemoveLastElemIfNeed(&list)
	return list, search.EndOfList(), nil
}

func (a *App) GetMaxMemberCommunicationsCount(ctx context.Context, domainId int64, search *model.SearchMemberRequest) (int, model.AppError) {
	return a.Store.Member().GetMaxCommunicationsCount(ctx, domainId, search)
}

func (a *App) GetUserTimezone(ctx context.Context, userId int64) (string, model.AppError) {
	return a.Store.Member().GetUserTimezone(ctx, userId)
}

func (app *App) BulkCreateMember(ctx context.Context, domainId, queueId int64, fileName string, members []*model.Member) ([]int64, model.AppError) {
	if len(members) == 0 {
		return nil, nil
	}

	q, err := app.GetQueueById(ctx, domainId, queueId)
	if err != nil {
		return nil, err
	}

	if q.IsInbound() {
		return nil, model.NewBadRequestError("app.member.valid.queue", "Mismatch queue type")
	}

	if len(fileName) > 120 {
		return nil, model.NewBadRequestError("app.member.valid.file_name", "The filename can not be more than 120 symbols")
	}

	allCommunications := make([]*model.MemberCommunication, 0, len(members))
	for _, m := range members {
		allCommunications = append(allCommunications, m.Communications...)
	}

	channelByID, err := app.resolveCommunicationTypeChannels(ctx, domainId, allCommunications, true)
	if err != nil {
		return nil, err
	}

	maxComm := app.MaxMemberCommunications()
	for _, m := range members {
		if err = m.IsValid(maxComm); err != nil {
			return nil, err
		}
	}

	for _, m := range members {
		if err = model.ValidateMemberCommunicationDestinations(m.Communications, channelByID, m.Name); err != nil {
			return nil, err
		}
	}

	if len(members) == 1 {
		var m *model.Member
		m, err = app.Store.Member().Create(ctx, domainId, members[0])
		if err != nil {
			return nil, err
		}

		if m == nil {
			return nil, nil
		}

		return []int64{m.Id}, nil
	}

	return app.Store.Member().BulkCreate(ctx, domainId, queueId, fileName, members)
}

func (app *App) GetMember(ctx context.Context, domainId, queueId, id int64) (*model.Member, model.AppError) {
	return app.Store.Member().Get(ctx, domainId, queueId, id)
}

func (app *App) UpdateMember(ctx context.Context, domainId int64, member *model.Member) (*model.Member, model.AppError) {
	oldMember, err := app.GetMember(ctx, domainId, member.QueueId, member.Id)
	if err != nil {
		return nil, err
	}

	oldMember.Priority = member.Priority
	oldMember.ExpireAt = member.ExpireAt
	oldMember.Variables = member.Variables
	oldMember.Name = member.Name
	oldMember.Timezone = member.Timezone
	oldMember.Communications = member.Communications
	oldMember.Bucket = member.Bucket
	oldMember.MinOfferingAt = member.MinOfferingAt

	if oldMember.StopCause != nil && (member.StopCause == nil || *member.StopCause == "") {
		oldMember.ResetAttempts()
	}

	oldMember.StopCause = member.StopCause
	oldMember.Agent = member.Agent
	oldMember.Skill = member.Skill

	channelByID, err := app.resolveCommunicationTypeChannels(ctx, domainId, oldMember.Communications, false)
	if err != nil {
		return nil, err
	}

	if err = model.ValidateMemberCommunicationDestinations(oldMember.Communications, channelByID, oldMember.Name); err != nil {
		return nil, err
	}

	oldMember, err = app.Store.Member().Update(ctx, domainId, oldMember)
	if err != nil {
		return nil, err
	}

	return oldMember, nil
}

func (app *App) MaxMemberCommunications() int {
	return app.config.MaxMemberCommunications
}

func (app *App) PatchMember(ctx context.Context, domainId, queueId, id int64, patch *model.MemberPatch) (*model.Member, model.AppError) {
	oldMember, err := app.GetMember(ctx, domainId, queueId, id)
	if err != nil {
		return nil, err
	}

	oldMember.Patch(patch)

	if err = oldMember.IsValid(app.MaxMemberCommunications()); err != nil {
		return nil, err
	}

	if patch.Communications != nil {
		channelByID, err := app.resolveCommunicationTypeChannels(ctx, domainId, oldMember.Communications, false)
		if err != nil {
			return nil, err
		}

		if err = model.ValidateMemberCommunicationDestinations(oldMember.Communications, channelByID, oldMember.Name); err != nil {
			return nil, err
		}
	}

	oldMember, err = app.Store.Member().Update(ctx, domainId, oldMember)
	if err != nil {
		return nil, err
	}

	if oldMember.StopCause != nil && oldMember.ActiveAttemptId != nil && oldMember.ActiveAppId != nil && *oldMember.StopCause == "cancel" {
		app.cc.Member().CancelAttempt(ctx, *oldMember.ActiveAttemptId, *oldMember.StopCause, *oldMember.ActiveAppId)
	}

	return oldMember, nil
}

func (app *App) RemoveMember(ctx context.Context, domainId, queueId, id int64, force bool) (*model.Member, model.AppError) {
	member, err := app.GetMember(ctx, domainId, queueId, id)

	if err != nil {
		return nil, err
	}

	if !force && member.Reserved {
		return nil, model.NewBadRequestError("member.reserved", "Member is reserved")
	}

	err = app.Store.Member().Delete(ctx, queueId, id, force)
	if err != nil {
		return nil, err
	}
	return member, nil
}

func (app *App) RemoveMultiMembers(ctx context.Context, domainId int64, del *model.MultiDeleteMembers, withoutMembers bool) ([]*model.Member, model.AppError) {
	return app.Store.Member().MultiDelete(ctx, domainId, del, withoutMembers)
}

func (app *App) ResetMembers(ctx context.Context, domainId int64, req *model.ResetMembers) (int64, model.AppError) {
	return app.Store.Member().ResetMembers(ctx, domainId, req)
}

func (app *App) ResetMembersCount(ctx context.Context, domainID int64, query *model.ResetMembersCountQuery) (int64, model.AppError) {
	return app.Store.Member().ResetMembersCount(ctx, domainID, query)
}

func (app *App) SearchAttemptsHistory(ctx context.Context, domainId int64, search *model.SearchAttempts) ([]*model.AttemptHistory, bool, model.AppError) {
	list, err := app.Store.Member().SearchAttemptsHistory(ctx, domainId, search)
	if err != nil {
		return nil, false, err
	}
	search.RemoveLastElemIfNeed(&list)
	return list, search.EndOfList(), nil
}

func (app *App) SearchAttempts(ctx context.Context, domainId int64, search *model.SearchAttempts) ([]*model.Attempt, bool, model.AppError) {
	list, err := app.Store.Member().SearchAttempts(ctx, domainId, search)
	if err != nil {
		return nil, false, err
	}
	search.RemoveLastElemIfNeed(&list)
	return list, search.EndOfList(), nil
}

func (app *App) ResetActiveMemberAttempts(ctx context.Context, upd *model.ResetActiveMemberAttempts) model.AppError {
	list, err := app.Store.Member().ResetActiveMemberAttempts(ctx, upd)
	if err != nil {
		return err
	}
	for _, attempt := range list {
		if attempt.Node == nil {
			return model.NewInternalError("app.cc_member_attempt.reset_active.check_args.app_err", "attempt node id required")
		}

		defErr := app.cc.Member().CancelAttempt(ctx, attempt.Id, upd.Result, *attempt.Node)
		if defErr != nil {
			app.Log.Error(
				"reset active member attempts failed at call_center.CancelAttempt call",
				wlog.Int64("attempt_id", attempt.Id),
				wlog.String("call_center.CancelAttempt error", defErr.Error()),
				wlog.String("attempt.node_id", *attempt.Node),
			)
			break
		}
	}
	return nil
}

func (app *App) DirectAgentToMember(domainId, memberId int64, communicationId int, agentId int64) (int64, model.AppError) {
	attemptId, err := app.cc.Member().DirectAgentToMember(domainId, memberId, communicationId, agentId)
	if err != nil {
		return 0, model.NewBadRequestError("app.cc_member.direct_agent.app_err", err.Error())
	}

	return attemptId, nil
}

func (app *App) ListOfflineQueueForAgent(
	ctx context.Context,
	domainID int64,
	search *model.SearchOfflineQueueMembers,
) ([]*model.OfflineMember, bool, int64, model.AppError) {
	var (
		list  []*model.OfflineMember
		total int64
	)

	eg, egCtx := errgroup.WithContext(ctx)
	eg.Go(func() error {
		l, err := app.Store.Member().ListOfflineQueueForAgent(egCtx, domainID, search)
		if err != nil {
			return err
		}

		list = l

		return nil
	})

	if search.HasTotalRequest() {
		eg.Go(func() error {
			cnt, err := app.Store.Member().CountOfflineQueueForAgent(egCtx, domainID, search)
			if err != nil {
				return err
			}

			total = cnt

			return nil
		})
	}

	if err := eg.Wait(); err != nil {
		if appErr, ok := err.(model.AppError); ok {
			return nil, false, 0, appErr
		}

		return nil, false, 0, model.NewCustomCodeError("app.cc_member.list_offline_queue_for_agent.app_error", err.Error(), http.StatusInternalServerError)
	}

	search.RemoveLastElemIfNeed(&list)

	for _, m := range list {
		if m.ShouldMaskNumbers() {
			m.MaskNumbers()
		}
	}

	return list, search.EndOfList(), total, nil
}

func (app *App) ReportingAttempt(
	attemptId int64,
	status, description string,
	nextOffering *int64,
	expireAt *int64,
	vars map[string]string,
	stickyDisplay bool,
	agentId int32,
	excludeDes bool,
	waitBetweenRetries *int32,
	onlyComm bool,
	draft bool,
) model.AppError {
	res := &cc.AttemptResultRequest{
		AttemptId:                   attemptId,
		Status:                      status,
		NextDistributeAt:            0,
		ExpireAt:                    0,
		Variables:                   vars,
		Display:                     stickyDisplay,
		Description:                 description,
		TransferQueueId:             0,
		AgentId:                     agentId,
		ExcludeCurrentCommunication: excludeDes,
		OnlyCurrentCommunication:    onlyComm,
		Draft:                       draft,
	}

	if expireAt != nil {
		res.ExpireAt = *expireAt
	}

	if nextOffering != nil {
		res.NextDistributeAt = *nextOffering
	}

	if waitBetweenRetries != nil {
		res.WaitBetweenRetries = *waitBetweenRetries
	}

	if err := app.cc.Member().AttemptResult(res); err != nil {
		return model.NewBadRequestError("app.cc_member.reporting.app_err", err.Error())
	}

	return nil
}

func (app *App) RenewalAttempt(domainId, attemptId int64, renewal uint32) model.AppError {
	err := app.cc.Member().RenewalResult(domainId, attemptId, renewal)
	if err != nil {
		return model.NewBadRequestError("app.cc_member.renewal_attempt.app_err", err.Error())
	}

	return nil
}

func (app *App) ProcessingActionForm(domainId, attemptId int64, appId string, formId string, action string, fields map[string]string) model.AppError {
	_, err := app.cc.Member().ProcessingActionForm(context.Background(), &cc.ProcessingFormActionRequest{
		DomainId:  domainId,
		AttemptId: attemptId,
		AppId:     appId,
		FormId:    formId,
		Action:    action,
		Fields:    fields,
	})

	if err != nil {
		return model.NewBadRequestError("app.cc_member.form_action.app_err", err.Error())
	}

	return nil
}

func (app *App) ProcessingActionComponent(domainId, attemptId int64, appId string, formId, componentId string,
	action string, vars map[string]string, sync bool) model.AppError {
	_, err := app.cc.Member().ProcessingActionComponent(context.Background(), &cc.ProcessingComponentActionRequest{
		DomainId:    domainId,
		AttemptId:   attemptId,
		AppId:       appId,
		FormId:      formId,
		ComponentId: componentId,
		Action:      action,
		Variables:   vars,
		Sync:        sync,
	})

	if err != nil {
		return model.NewBadRequestError("app.cc_member.component_action.app_err", err.Error())
	}

	return nil
}

func (app *App) ProcessingSaveForm(domainId, attemptId int64, fields map[string]string, form []byte) model.AppError {
	err := app.cc.Member().SaveFormFields(domainId, attemptId, fields, form)

	if err != nil {
		return model.NewBadRequestError("app.cc_member.form_save.app_err", err.Error())
	}

	return nil
}

func (app *App) InterceptAttempt(domainId, attemptId int64, agentId int32) model.AppError {
	err := app.cc.Member().InterceptAttempt(context.Background(), domainId, attemptId, agentId)
	if err != nil {
		return model.NewBadRequestError("app.cc_member.intercept.app_err", err.Error())
	}

	return nil
}

func (app *App) TransferAttempt(ctx context.Context, domainId, attemptId int64, agentId, queueId int32) model.AppError {
	err := app.cc.Member().TransferAttempt(ctx, domainId, attemptId, agentId, queueId)
	if err != nil {
		return model.NewBadRequestError("app.cc_member.transfer.app_err", err.Error())
	}

	return nil
}

// GetOwnAgentId resolves the agent_id linked to the given user
func (app *App) GetOwnAgentId(ctx context.Context, domainId, userId int64) (int32, model.AppError) {
	info, err := app.Store.Agent().DistributeInfoByUserId(ctx, domainId, userId, "chat")
	if err != nil {
		return 0, err
	}

	return info.AgentId, nil
}

func (app *App) IsAgentChatChannelOnline(ctx context.Context, agentId int32) (bool, model.AppError) {
	return app.Store.Agent().IsAgentChannelOnline(ctx, int64(agentId), "chat")
}

func (app *App) AttemptAgentUserId(ctx context.Context, domainId, attemptId int64) (int64, model.AppError) {
	return app.Store.Member().AttemptAgentUserId(ctx, domainId, attemptId)
}

func (app *App) MemberQueueId(ctx context.Context, domainId int64, memberId int64) (int64, model.AppError) {
	return app.Store.Member().QueueId(ctx, domainId, memberId)
}
