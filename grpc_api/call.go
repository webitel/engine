package grpc_api

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/webitel/engine/gen/engine"
	"github.com/webitel/engine/model"
	"github.com/webitel/engine/pkg/wbt/auth_manager"
)

type call struct {
	*API
	engine.UnsafeCallServiceServer

	minimumNumberMaskLen int
	prefixNumberMaskLen  int
	suffixNumberMaskLen  int
}

func NewCallApi(api *API, minimumNumberMaskLen, prefixNumberMaskLen, suffixNumberMaskLen int) *call {
	return &call{
		API:                  api,
		minimumNumberMaskLen: minimumNumberMaskLen,
		prefixNumberMaskLen:  prefixNumberMaskLen,
		suffixNumberMaskLen:  suffixNumberMaskLen,
	}
}

func (api *call) timeLimitedFromDate(ctx context.Context, session *auth_manager.Session, accessFiles bool) *time.Time {
	var showFromDate *time.Time
	if !accessFiles && session.HasAction(auth_manager.PermissionTimeLimitedRecordFile) {
		if showFilePeriodDay, _ := api.app.GetCachedSystemSetting(ctx, session.Domain(0), model.SysNamePeriodToPlaybackRecord); showFilePeriodDay.Int() != nil {
			t := time.Now().Add(-(time.Hour * 24 * time.Duration(*showFilePeriodDay.Int())))
			showFromDate = &t
		}
	}

	return showFromDate
}

func (api *call) listHistory(ctx context.Context, session *auth_manager.Session, hideNumbers bool, list []*model.HistoryCall) []*engine.HistoryCall {
	items := make([]*engine.HistoryCall, 0, len(list))

	permissionRecord := session.GetPermission(model.PermissionRecordFile)
	accessFiles := session.HasAction(auth_manager.PermissionRecordFile) || session.UseRBAC(auth_manager.PERMISSION_ACCESS_READ, permissionRecord)

	showFileFromDate := api.timeLimitedFromDate(ctx, session, accessFiles)

	for _, v := range list {
		items = append(items, toEngineHistoryCall(
			v,
			api.minimumNumberMaskLen,
			api.prefixNumberMaskLen,
			api.suffixNumberMaskLen,
			hideNumbers,
			accessFiles || (showFileFromDate != nil && v.CreatedAt != nil && v.CreatedAt.After(*showFileFromDate)),
		))
	}
	return items
}

func (api *call) searchHistoryCall(ctx context.Context, in *engine.SearchHistoryCallRequest) (*engine.ListHistoryCall, error) {
	session, err := api.app.GetSessionFromCtx(ctx)
	if err != nil {
		return nil, err
	}

	if in.GetCreatedAt() == nil && in.GetStoredAt() == nil && in.GetNumber() == "" && in.GetQ() == "" && in.GetDependencyId() == "" && in.GetId() == nil {
		return nil, model.NewBadRequestError("grpc.call.search_history", "filter created_at or stored_at or q is required")
	}

	var list []*model.HistoryCall
	var endList bool
	req := &model.SearchHistoryCall{
		ListRequest: model.ListRequest{
			DomainId: in.GetDomainId(),
			Page:     int(in.GetPage()),
			PerPage:  int(in.GetSize()),
			Q:        in.GetQ(),
			Sort:     in.Sort,
			Fields:   in.Fields,
		},
		SkipParent:       in.GetSkipParent(),
		UserIds:          in.GetUserId(),
		QueueIds:         in.GetQueueId(),
		TeamIds:          in.GetTeamId(),
		AgentIds:         in.GetAgentId(),
		MemberIds:        in.GetMemberId(),
		GatewayIds:       in.GetGatewayId(),
		Ids:              in.GetId(),
		TransferFromIds:  in.GetTransferFrom(),
		TransferToIds:    in.GetTransferTo(),
		Tags:             in.GetTags(),
		CauseArr:         in.GetCause(),
		Variables:        in.GetVariables(),
		Number:           in.GetNumber(),
		AmdResult:        in.GetAmdResult(),
		AgentDescription: in.GetAgentDescription(),
		OwnerIds:         in.GetOwnerId(),
		GranteeIds:       in.GetGranteeId(),
		AmdAiResult:      in.GetAmdAiResult(),
		RatedByIds:       in.GetRatedBy(),
		RatedUserIds:     in.GetRatedUser(),
		ContactIds:       in.GetContactId(),
		SchemaIds:        in.GetSchemaId(),
	}

	if excludedQueueTypes := toQueueTypes(in.GetExcludedQueueTypes()); len(excludedQueueTypes) > 0 {
		req.ExcludedQueueTypes = excludedQueueTypes
	}

	if in.HasFile != nil {
		req.HasFile = model.NewBool(in.GetHasFile().GetValue())
	}

	if in.HasTranscript != nil {
		req.HasTranscript = model.NewBool(in.GetHasTranscript().GetValue())
	}

	if in.Rated != nil {
		req.Rated = model.NewBool(in.GetRated().GetValue())
	}

	if in.HasTransfer != nil {
		req.HasTransfer = model.NewBool(in.GetHasTransfer().GetValue())
	}

	if in.Timeline != nil {
		req.Timeline = model.NewBool(in.GetTimeline().GetValue())
	}

	if in.GetDependencyId() != "" {
		req.DependencyIds = []string{in.GetDependencyId()}
	}

	if in.GetDuration() != nil {
		req.Duration = &model.FilterBetween{
			From: in.GetDuration().GetFrom(),
			To:   in.GetDuration().GetTo(),
		}
	}

	if in.GetAnsweredAt() != nil {
		req.AnsweredAt = &model.FilterBetween{
			From: in.GetAnsweredAt().GetFrom(),
			To:   in.GetAnsweredAt().GetTo(),
		}
	}

	if in.GetCreatedAt() != nil {
		req.CreatedAt = &model.FilterBetween{
			From: in.GetCreatedAt().GetFrom(),
			To:   in.GetCreatedAt().GetTo(),
		}
	}

	if in.GetStoredAt() != nil {
		req.StoredAt = &model.FilterBetween{
			From: in.GetStoredAt().GetFrom(),
			To:   in.GetStoredAt().GetTo(),
		}
	}

	if in.GetDirection() != "" {
		req.Direction = &in.Direction
	}

	if in.GetParentId() != "" {
		req.ParentId = &in.ParentId
	}

	if in.GetMissed() {
		req.Missed = model.NewBool(true)
	}

	if in.Fts != "" {
		req.Fts = &in.Fts
	}

	if in.Talk != nil {
		req.Talk = &model.FilterBetween{
			From: in.GetTalk().GetFrom(),
			To:   in.GetTalk().GetTo(),
		}
	}

	if in.ScoreOptional != nil {
		req.ScoreOptional = &model.FilterBetween{
			From: in.GetScoreOptional().GetFrom(),
			To:   in.GetScoreOptional().GetTo(),
		}
	}

	if in.ScoreRequired != nil {
		req.ScoreRequired = &model.FilterBetween{
			From: in.GetScoreRequired().GetFrom(),
			To:   in.GetScoreRequired().GetTo(),
		}
	}

	permissionRecord := session.GetPermission(model.PermissionRecordFile)
	accessFiles := session.HasAction(auth_manager.PermissionRecordFile) || session.UseRBAC(auth_manager.PERMISSION_ACCESS_READ, permissionRecord)

	showFileFromDate := api.timeLimitedFromDate(ctx, session, accessFiles)

	// TODO
	if showFileFromDate != nil {
		if req.CreatedAt == nil {
			req.CreatedAt = &model.FilterBetween{}
		}
		if req.CreatedAt.From < model.TimeToInt64(showFileFromDate) {
			req.CreatedAt.From = model.TimeToInt64(showFileFromDate)
		}
	}

	if in.GetHideNumber() {
		req.Fields = append(req.Fields, "hide_number")
	}

	if list, endList, err = api.ctrl.SearchHistoryCall(ctx, session, req); err != nil {
		return nil, err
	}

	hideNumbers := !session.HasAction(auth_manager.PermissionViewNumbers) &&
		!((len(in.UserId) == 1 && in.UserId[0] == session.UserId) && in.Missed && (len(in.Cause) == 2 && in.Cause[0] == "NO_ANSWER" && in.Cause[1] == "ORIGINATOR_CANCEL"))

	items := make([]*engine.HistoryCall, 0, len(list))

	for _, v := range list {
		items = append(items, toEngineHistoryCall(
			v,
			api.minimumNumberMaskLen,
			api.prefixNumberMaskLen,
			api.suffixNumberMaskLen,
			hideNumbers,
			accessFiles || (showFileFromDate != nil && v.CreatedAt != nil && v.CreatedAt.After(*showFileFromDate)),
		))
	}

	return &engine.ListHistoryCall{
		Next:  !endList,
		Items: items,
	}, nil
}

func (api *call) SearchHistoryCall(ctx context.Context, in *engine.SearchHistoryCallRequest) (*engine.ListHistoryCall, error) {
	return api.searchHistoryCall(ctx, in)
}

func (api *call) SearchHistoryCallPost(ctx context.Context, in *engine.SearchHistoryCallRequest) (*engine.ListHistoryCall, error) {
	return api.searchHistoryCall(ctx, in)
}

func (api *call) AggregateHistoryCall(ctx context.Context, in *engine.AggregateHistoryCallRequest) (*engine.ListAggregate, error) {
	session, err := api.app.GetSessionFromCtx(ctx)
	if err != nil {
		return nil, err
	}

	if in.GetCreatedAt() == nil && in.GetStoredAt() == nil {
		return nil, model.NewBadRequestError("grpc.call.search_history", "filter created_at or stored_at is required")
	}

	// var list []*model.HistoryCall
	// var endList bool
	req := &model.CallAggregate{
		SearchHistoryCall: model.SearchHistoryCall{
			ListRequest: model.ListRequest{
				DomainId: in.GetDomainId(),
				Page:     int(in.GetPage()),
				PerPage:  int(in.GetSize()),
				Q:        in.GetQ(),
			},
			SkipParent:       in.GetSkipParent(),
			UserIds:          in.GetUserId(),
			QueueIds:         in.GetQueueId(),
			TeamIds:          in.GetTeamId(),
			AgentIds:         in.GetAgentId(),
			MemberIds:        in.GetMemberId(),
			GatewayIds:       in.GetGatewayId(),
			Ids:              in.GetId(),
			TransferFromIds:  in.GetTransferFrom(),
			TransferToIds:    in.GetTransferTo(),
			Tags:             in.GetTags(),
			CauseArr:         in.GetCause(),
			Variables:        in.GetVariables(),
			Number:           in.GetNumber(),
			AmdResult:        in.GetAmdResult(),
			AgentDescription: in.GetAgentDescription(),
			ContactIds:       in.GetContactId(),
		},
	}

	if in.HasFile != nil {
		req.HasFile = model.NewBool(in.GetHasFile().GetValue())
	}

	if in.HasTranscript != nil {
		req.HasTranscript = model.NewBool(in.GetHasTranscript().GetValue())
	}

	if in.GetDependencyId() != "" {
		req.DependencyIds = []string{in.GetDependencyId()}
	}

	if in.GetDuration() != nil {
		req.Duration = &model.FilterBetween{
			From: in.GetDuration().GetFrom(),
			To:   in.GetDuration().GetTo(),
		}
	}

	if in.GetAnsweredAt() != nil {
		req.AnsweredAt = &model.FilterBetween{
			From: in.GetAnsweredAt().GetFrom(),
			To:   in.GetAnsweredAt().GetTo(),
		}
	}

	if in.GetCreatedAt() != nil {
		req.CreatedAt = &model.FilterBetween{
			From: in.GetCreatedAt().GetFrom(),
			To:   in.GetCreatedAt().GetTo(),
		}
	}

	if in.GetStoredAt() != nil {
		req.StoredAt = &model.FilterBetween{
			From: in.GetStoredAt().GetFrom(),
			To:   in.GetStoredAt().GetTo(),
		}
	}

	if in.GetDirection() != "" {
		req.Direction = &in.Direction
	}

	if in.GetParentId() != "" {
		req.ParentId = &in.ParentId
	}

	if in.GetMissed() {
		req.Missed = model.NewBool(true)
	}

	if in.Fts != "" {
		req.Fts = &in.Fts
	}

	for _, v := range in.Aggs {
		a := model.Aggregate{
			Name: v.Name,
			AggregateMetrics: model.AggregateMetrics{
				Min:   v.Min,
				Max:   v.Max,
				Avg:   v.Avg,
				Sum:   v.Sum,
				Count: v.Count,
			},
			Sort:  v.Sort,
			Limit: v.Limit,
		}

		if v.Group != nil {
			a.Group = make([]model.AggregateGroup, 0, len(v.Group))
			for _, j := range v.Group {
				a.Group = append(a.Group, model.AggregateGroup{
					Id:       j.Id,
					Interval: getInterval(j.Interval), // TODO

					Aggregate: j.Aggregate,
					Field:     j.Field,
					Top:       j.Top,
					Desc:      j.Desc,
				})
			}
		}
		req.Aggs = append(req.Aggs, a)
	}

	list, err := api.ctrl.AggregateHistoryCall(ctx, session, req)
	if err != nil {
		return nil, err
	}

	items := make([]*engine.AggregateResult, 0, len(list))

	for _, v := range list {
		i := &engine.AggregateResult{
			Name: v.Name,
			Data: UnmarshalJsonpb(v.Data),
		}
		items = append(items, i)
	}

	return &engine.ListAggregate{
		Items: items,
	}, nil
}

func (api *call) PatchHistoryCall(ctx context.Context, in *engine.PatchHistoryCallRequest) (*engine.HistoryCall, error) {
	session, err := api.app.GetSessionFromCtx(ctx)
	if err != nil {
		return nil, err
	}
	var c *model.HistoryCall
	req := &model.HistoryCallPatch{
		Variables: &model.Variables{},
	}

	for k, v := range in.GetVariables() {
		(*req.Variables)[k] = v
	}

	if in.HideMissed != nil {
		req.HideMissed = &in.HideMissed.Value
	}

	c, err = api.ctrl.UpdateCallHistory(ctx, session, in.Id, req)
	if err != nil {
		return nil, err
	}

	hideNumbers := !session.HasAction(auth_manager.PermissionViewNumbers)
	permissionRecord := session.GetPermission(model.PermissionRecordFile)
	accessFiles := session.HasAction(auth_manager.PermissionRecordFile) || session.UseRBAC(auth_manager.PERMISSION_ACCESS_READ, permissionRecord)

	showFileFromDate := api.timeLimitedFromDate(ctx, session, accessFiles)

	return toEngineHistoryCall(
		c,
		api.minimumNumberMaskLen,
		api.prefixNumberMaskLen,
		api.suffixNumberMaskLen,
		hideNumbers,
		accessFiles || (showFileFromDate != nil && c.CreatedAt != nil && c.CreatedAt.After(*showFileFromDate)),
	), nil
}

// TODO delete me
func getInterval(in string) string {
	if in == "auto" {
		return "1 hour"
	}

	return in
}

func (api *call) ReadCall(ctx context.Context, in *engine.ReadCallRequest) (*engine.ActiveCall, error) {
	session, err := api.app.GetSessionFromCtx(ctx)
	if err != nil {
		return nil, err
	}
	var call *model.Call
	call, err = api.ctrl.GetCall(ctx, session, in.DomainId, in.Id)
	if err != nil {
		return nil, err
	}

	return toEngineCall(call), nil
}

func (api *call) SearchActiveCall(ctx context.Context, in *engine.SearchCallRequest) (*engine.ListCall, error) {
	session, err := api.app.GetSessionFromCtx(ctx)
	if err != nil {
		return nil, err
	}

	var list []*model.Call
	var endList bool
	req := &model.SearchCall{
		ListRequest: model.ListRequest{
			DomainId: in.GetDomainId(),
			Q:        in.GetQ(),
			Page:     int(in.GetPage()),
			PerPage:  int(in.GetSize()),
			Sort:     in.GetSort(),
		},
		Direction:     in.Direction,
		SkipParent:    in.GetSkipParent(),
		UserIds:       in.GetUserId(),
		QueueIds:      in.GetQueueId(),
		TeamIds:       in.GetTeamId(),
		AgentIds:      in.GetAgentId(),
		MemberIds:     in.GetMemberId(),
		GatewayIds:    in.GetGatewayId(),
		SupervisorIds: in.GetSupervisorId(),
		State:         in.GetState(),
	}

	if in.GetDuration() != nil {
		req.Duration = &model.FilterBetween{
			From: in.GetDuration().GetFrom(),
			To:   in.GetDuration().GetTo(),
		}
	}

	if in.GetAnsweredAt() != nil {
		req.AnsweredAt = &model.FilterBetween{
			From: in.GetAnsweredAt().GetFrom(),
			To:   in.GetAnsweredAt().GetTo(),
		}
	}

	if in.GetCreatedAt() != nil {
		req.CreatedAt = &model.FilterBetween{
			From: in.GetCreatedAt().GetFrom(),
			To:   in.GetCreatedAt().GetTo(),
		}
	}

	if in.GetParentId() != "" {
		req.ParentId = &in.ParentId
	}

	if in.GetNumber() != "" {
		req.Number = model.NewString(in.Number)
	}

	if in.GetMissed() {
		req.Missed = model.NewBool(true)
	}

	list, endList, err = api.ctrl.SearchCall(ctx, session, req)
	if err != nil {
		return nil, err
	}

	items := make([]*engine.ActiveCall, 0, len(list))
	for _, v := range list {
		items = append(items, toEngineCall(v))
	}
	return &engine.ListCall{
		Next:  !endList,
		Items: items,
	}, nil
}

func (api *call) CreateCall(ctx context.Context, in *engine.CreateCallRequest) (*engine.CreateCallResponse, error) {
	session, err := api.ctrl.GetSessionFromCtx(ctx)
	if err != nil {
		return nil, err
	}

	req := callRequestFromProto(in)

	var id string
	id, err = api.ctrl.CreateCall(ctx, session, req, in.GetParams().GetVariables())
	if err != nil {
		return nil, err
	}

	return &engine.CreateCallResponse{
		Id: id,
	}, nil
}

func (api *call) CreateCallNA(ctx context.Context, in *engine.CreateCallRequest) (*engine.CreateCallResponse, error) {
	if in.From == nil || (in.From.Id == 0 && in.From.Extension == "") {
		return nil, model.NewBadRequestError("grpc_api.call.create_call_na.check_params.from.required", "from required")
	}

	req := callRequestFromProto(in)

	id, err := api.app.CreateOutboundCall(ctx, in.GetDomainId(), req, in.GetParams().GetVariables())
	if err != nil {
		return nil, err
	}

	return &engine.CreateCallResponse{
		Id: id,
	}, nil
}

func (api *call) HangupCall(ctx context.Context, in *engine.HangupCallRequest) (*engine.HangupCallResponse, error) {
	session, err := api.ctrl.GetSessionFromCtx(ctx)
	if err != nil {
		return nil, err
	}

	req := model.HangupCall{
		UserCallRequest: model.UserCallRequest{
			Id: in.GetId(),
		},
	}
	if in.GetAppId() != "" {
		req.AppId = model.NewString(in.GetAppId())
	}
	if in.GetCause() != "" {
		req.Cause = model.NewString(in.GetCause())
	}

	err = api.ctrl.HangupCall(ctx, session, session.Domain(in.DomainId), &req)
	if err != nil {
		return nil, err
	}
	return &engine.HangupCallResponse{}, nil
}

func (api *call) HoldCall(ctx context.Context, in *engine.UserCallRequest) (*engine.HoldCallResponse, error) {
	session, err := api.ctrl.GetSessionFromCtx(ctx)
	if err != nil {
		return nil, err
	}

	req := model.UserCallRequest{
		Id: in.GetId(),
	}
	if in.GetAppId() != "" {
		req.AppId = model.NewString(in.GetAppId())
	}

	err = api.ctrl.HoldCall(ctx, session, session.Domain(in.DomainId), &req)
	if err != nil {
		return nil, err
	}
	return &engine.HoldCallResponse{
		State: "hold",
	}, nil
}

func (api *call) UnHoldCall(ctx context.Context, in *engine.UserCallRequest) (*engine.HoldCallResponse, error) {
	session, err := api.ctrl.GetSessionFromCtx(ctx)
	if err != nil {
		return nil, err
	}

	req := model.UserCallRequest{
		Id: in.GetId(),
	}
	if in.GetAppId() != "" {
		req.AppId = model.NewString(in.GetAppId())
	}

	err = api.ctrl.UnHoldCall(ctx, session, session.Domain(in.DomainId), &req)
	if err != nil {
		return nil, err
	}
	return &engine.HoldCallResponse{
		State: "active",
	}, nil
}

func (api *call) DtmfCall(ctx context.Context, in *engine.DtmfCallRequest) (*engine.DtmfCallResponse, error) {
	session, err := api.ctrl.GetSessionFromCtx(ctx)
	if err != nil {
		return nil, err
	}

	req := model.DtmfCall{
		UserCallRequest: model.UserCallRequest{
			Id: in.GetId(),
		},
	}
	if in.GetAppId() != "" {
		req.AppId = model.NewString(in.GetAppId())
	}

	if len(in.Digit) > 1 {
		req.Digit = rune(in.Digit[0])
	}

	err = api.ctrl.DtmfCall(ctx, session, session.Domain(in.DomainId), &req)
	if err != nil {
		return nil, err
	}
	return &engine.DtmfCallResponse{}, nil
}

func (api *call) BlindTransferCall(ctx context.Context, in *engine.BlindTransferCallRequest) (*engine.BlindTransferCallResponse, error) {
	session, err := api.ctrl.GetSessionFromCtx(ctx)
	if err != nil {
		return nil, err
	}

	req := model.BlindTransferCall{
		UserCallRequest: model.UserCallRequest{
			Id: in.GetId(),
		},
		Destination: in.GetDestination(),
	}
	if in.GetAppId() != "" {
		req.AppId = model.NewString(in.GetAppId())
	}

	err = api.ctrl.BlindTransferCall(ctx, session, session.Domain(in.DomainId), &req)
	if err != nil {
		return nil, err
	}
	return &engine.BlindTransferCallResponse{}, nil
}

func (api *call) EavesdropCall(ctx context.Context, in *engine.EavesdropCallRequest) (*engine.CreateCallResponse, error) {
	session, err := api.ctrl.GetSessionFromCtx(ctx)
	if err != nil {
		return nil, err
	}

	req := model.EavesdropCall{
		UserCallRequest: model.UserCallRequest{
			Id: in.GetId(),
		},
		Dtmf:        in.Control,
		ALeg:        in.ListenA,
		BLeg:        in.ListenB,
		WhisperALeg: in.WhisperA,
		WhisperBLeg: in.WhisperB,
	}
	if in.GetAppId() != "" {
		req.AppId = model.NewString(in.GetAppId())
	}

	if in.From != nil {
		req.From = &model.EndpointRequest{}

		if in.From.Id != 0 {
			req.From.UserId = model.NewInt64(in.From.Id)
		}

		if in.From.Extension != "" {
			req.From.Extension = model.NewString(in.From.Extension)
		}
	}

	_, err = api.ctrl.EavesdropCall(ctx, session, session.Domain(0), &req, nil)
	if err != nil {
		return nil, err
	}
	return &engine.CreateCallResponse{}, nil
}

func (api *call) CreateCallAnnotation(ctx context.Context, in *engine.CreateCallAnnotationRequest) (*engine.CallAnnotation, error) {
	session, err := api.ctrl.GetSessionFromCtx(ctx)
	if err != nil {
		return nil, err
	}

	annotation := &model.CallAnnotation{
		CallId:   in.GetCallId(),
		Note:     in.GetNote(),
		StartSec: in.GetStartSec(),
		EndSec:   in.GetEndSec(),
	}

	if in.GetFileId() > 0 {
		annotation.FileId = model.NewInt64(in.GetFileId())
	}

	annotation, err = api.ctrl.CreateCallAnnotation(ctx, session, annotation)
	if err != nil {
		return nil, err
	}

	return toEngineAnnotation(annotation), nil
}

func (api *call) UpdateCallAnnotation(ctx context.Context, in *engine.UpdateCallAnnotationRequest) (*engine.CallAnnotation, error) {
	session, err := api.ctrl.GetSessionFromCtx(ctx)
	if err != nil {
		return nil, err
	}

	annotation := &model.CallAnnotation{
		Id:       in.GetId(),
		CallId:   in.GetCallId(),
		Note:     in.GetNote(),
		StartSec: in.GetStartSec(),
		EndSec:   in.GetEndSec(),
	}

	annotation, err = api.ctrl.UpdateCallAnnotation(ctx, session, annotation)
	if err != nil {
		return nil, err
	}

	return toEngineAnnotation(annotation), nil
}

func (api *call) DeleteCallAnnotation(ctx context.Context, in *engine.DeleteCallAnnotationRequest) (*engine.CallAnnotation, error) {
	session, err := api.ctrl.GetSessionFromCtx(ctx)
	if err != nil {
		return nil, err
	}

	var annotation *model.CallAnnotation
	annotation, err = api.ctrl.DeleteCallAnnotation(ctx, session, in.GetId(), in.GetCallId())
	if err != nil {
		return nil, err
	}

	return toEngineAnnotation(annotation), nil
}

func (api *call) ConfirmPush(ctx context.Context, in *engine.ConfirmPushRequest) (*engine.ConfirmPushResponse, error) {
	session, err := api.ctrl.GetSessionFromCtx(ctx)
	if err != nil {
		return nil, err
	}

	err = api.ctrl.ConfirmPushCall(session, in.Id)
	if err != nil {
		return nil, err
	}

	return &engine.ConfirmPushResponse{}, nil
}

func (api *call) SetVariablesCall(ctx context.Context, in *engine.SetVariablesCallRequest) (*engine.SetVariablesCallResponse, error) {
	session, err := api.ctrl.GetSessionFromCtx(ctx)
	if err != nil {
		return nil, err
	}

	err = api.ctrl.SetCallVariables(ctx, session, in.Id, in.Variables)
	if err != nil {
		return nil, err
	}

	return &engine.SetVariablesCallResponse{}, nil
}

func (api *call) SetVariablesCallNA(ctx context.Context, in *engine.SetVariablesCallRequestNA) (*engine.SetVariablesCallResponse, error) {
	err := api.app.SetCallVariables(ctx, in.DomainId, in.Id, in.Variables)
	if err != nil {
		return nil, err
	}

	return &engine.SetVariablesCallResponse{}, nil
}

func (api *call) RedialCall(ctx context.Context, in *engine.RedialCallRequest) (*engine.CreateCallResponse, error) {
	session, err := api.ctrl.GetSessionFromCtx(ctx)
	if err != nil {
		return nil, err
	}

	var id string
	id, err = api.ctrl.RedialCall(ctx, session, in.GetCallId())
	if err != nil {
		return nil, err
	}

	return &engine.CreateCallResponse{
		Id: id,
	}, nil
}

func (api *call) CountMissedCall(ctx context.Context, _ *engine.CountMissedCallRequest) (*engine.CountMissedCallResponse, error) {
	session, err := api.ctrl.GetSessionFromCtx(ctx)
	if err != nil {
		return nil, err
	}

	count, err := api.ctrl.CountMissedCall(ctx, session)
	if err != nil {
		return nil, err
	}

	return &engine.CountMissedCallResponse{
		Count: &count,
	}, nil
}

func (api *call) MarkSeenMissedCall(ctx context.Context, _ *engine.MarkSeenMissedCallRequest) (*engine.MarkSeenMissedCallResponse, error) {
	session, err := api.ctrl.GetSessionFromCtx(ctx)
	if err != nil {
		return nil, err
	}

	count, err := api.ctrl.MarkSeenMissedCall(ctx, session)
	if err != nil {
		return nil, err
	}

	return &engine.MarkSeenMissedCallResponse{
		Count: &count,
	}, nil
}

func (api *call) PatchHistoryCallAttempt(ctx context.Context, in *engine.PatchHistoryCallAttemptRequest) (*engine.PatchHistoryCallAttemptResponse, error) {
	patch := model.NewPatchHistoryCallAttempt(in.GetId(), in.GetDescription(), in.GetVariables(), in.GetFields()...)

	a, err := api.ctrl.PatchHistoryCallAttempt(ctx, patch)
	if err != nil {
		return nil, err
	}

	return toEnginePatchHistoryCallAttemptResponse(a), nil
}

func toEnginePatchHistoryCallAttemptResponse(in *model.PatchHistoryAttemptResult) *engine.PatchHistoryCallAttemptResponse {
	if in == nil {
		return nil
	}

	return &engine.PatchHistoryCallAttemptResponse{
		Id:          in.ID,
		Description: in.Description,
		Variables:   in.Variables,
	}
}

func toEngineCall(src *model.Call) *engine.ActiveCall {
	item := &engine.ActiveCall{
		Id:               src.Id,
		AppId:            src.AppId,
		Type:             src.Type,
		State:            src.State,
		Timestamp:        model.TimeToInt64(src.Timestamp),
		User:             GetProtoLookup(src.User),
		Extension:        "",
		Gateway:          GetProtoLookup(src.Gateway),
		Direction:        src.Direction,
		Destination:      src.Destination,
		Variables:        src.Variables,
		CreatedAt:        model.TimeToInt64(&src.CreatedAt),
		AnsweredAt:       model.TimeToInt64(src.AnsweredAt),
		BridgedAt:        model.TimeToInt64(src.BridgedAt),
		Duration:         int32(src.Duration),
		HoldSec:          int32(src.HoldSec),
		WaitSec:          int32(src.WaitSec),
		BillSec:          int32(src.BillSec),
		Queue:            GetProtoLookup(src.Queue),
		Member:           GetProtoLookup(src.Member),
		Team:             GetProtoLookup(src.Team),
		Agent:            GetProtoLookup(src.Agent),
		JoinedAt:         model.TimeToInt64(src.JoinedAt),
		LeavingAt:        model.TimeToInt64(src.LeavingAt),
		ReportingAt:      model.TimeToInt64(src.ReportingAt),
		QueueBridgedAt:   model.TimeToInt64(src.QueueBridgedAt),
		QueueWaitSec:     defaultInt(src.QueueWaitSec),
		QueueDurationSec: defaultInt(src.QueueDurationSec),
		ReportingSec:     defaultInt(src.ReportingSec),
		Display:          defaultString(src.Display),
		Supervisor:       GetProtoLookups(src.Supervisor),
	}

	if src.ParentId != nil {
		item.ParentId = *src.ParentId
	}

	if src.From != nil {
		item.From = &engine.Endpoint{
			Type:   src.From.Type,
			Number: src.From.Number,
			Id:     src.From.Id,
			Name:   src.From.Name,
		}
	}

	if src.To != nil {
		item.To = &engine.Endpoint{
			Type:   src.To.Type,
			Number: src.To.Number,
			Id:     src.To.Id,
			Name:   src.To.Name,
		}
	}

	if src.Extension != nil {
		item.Extension = *src.Extension
	}

	if src.BlindTransfer != nil {
		item.BlindTransfer = *src.BlindTransfer
	}

	if src.BridgedId != nil {
		item.BridgedId = *src.BridgedId
	}

	return item
}

func toEngineAnnotation(src *model.CallAnnotation) *engine.CallAnnotation {
	a := &engine.CallAnnotation{
		Id:        src.Id,
		CallId:    src.CallId,
		CreatedBy: GetProtoLookup(src.CreatedBy),
		CreatedAt: model.TimeToInt64(&src.CreatedAt),
		UpdatedBy: GetProtoLookup(src.UpdatedBy),
		UpdatedAt: model.TimeToInt64(&src.UpdatedAt),
		Note:      src.Note,
		StartSec:  src.StartSec,
		EndSec:    src.EndSec,
	}

	if src.FileId != nil {
		a.FileId = *src.FileId
	}

	return a
}

func toEngineHistoryCall(src *model.HistoryCall, minHideString, pref, suff int, hideNumbers, accessFile bool) *engine.HistoryCall {
	item := &engine.HistoryCall{
		Id:               src.Id,
		AppId:            src.AppId,
		Type:             src.Type,
		User:             GetProtoLookup(src.User),
		Extension:        "",
		Gateway:          GetProtoLookup(src.Gateway),
		Direction:        src.Direction,
		Destination:      setAccessString(src.Destination, minHideString, pref, suff, hideNumbers),
		Variables:        prettyVariables(src.Variables),
		CreatedAt:        model.TimeToInt64(src.CreatedAt),
		AnsweredAt:       model.TimeToInt64(src.AnsweredAt),
		BridgedAt:        model.TimeToInt64(src.BridgedAt),
		HangupAt:         model.TimeToInt64(src.HangupAt),
		StoredAt:         model.TimeToInt64(src.StoredAt),
		HangupBy:         src.HangupBy,
		Cause:            src.Cause,
		Duration:         int32(src.Duration),
		HoldSec:          int32(src.HoldSec),
		WaitSec:          int32(src.WaitSec),
		BillSec:          int32(src.BillSec),
		SipCode:          defaultInt(src.SipCode),
		Annotations:      toCallAnnotation(src.Annotations),
		Queue:            GetProtoLookup(src.Queue),
		Member:           GetProtoLookup(src.Member),
		Team:             GetProtoLookup(src.Team),
		Agent:            GetProtoLookup(src.Agent),
		JoinedAt:         model.TimeToInt64(src.JoinedAt),
		LeavingAt:        model.TimeToInt64(src.LeavingAt),
		ReportingAt:      model.TimeToInt64(src.ReportingAt),
		QueueBridgedAt:   model.TimeToInt64(src.QueueBridgedAt),
		QueueWaitSec:     defaultInt(src.QueueWaitSec),
		QueueDurationSec: defaultInt(src.QueueDurationSec),
		ReportingSec:     defaultInt(src.ReportingSec),
		Result:           src.GetResult(),
		Tags:             src.Tags, // TODO
		Display:          defaultString(src.Display),
		HasChildren:      src.HasChildren,
		Hold:             toCallHold(src.Hold),
		AmdResult:        defaultString(src.AmdResult),
		Transcripts:      toCallFileTranscriptLookups(src.Transcripts),
		TalkSec:          src.TalkSec,
		Grantee:          GetProtoLookup(src.Grantee),
		AmdAiLogs:        src.AmdAiLogs,
		RatedBy:          GetProtoLookup(src.RatedBy),
		RatedUser:        GetProtoLookup(src.RatedUser),
		AllowEvaluation:  src.AllowEvaluation != nil && *src.AllowEvaluation,
		Contact:          GetProtoLookup(src.Contact),
		Schemas:          GetProtoLookups(src.Schemas),
		QualityMetrics:   marshaProtoCallQualityMetrics(src.QualityMetrics),
		UserAgent:        src.UserAgent,
		HideNumber:       src.HideNumber,
		UserTeam:         GetProtoLookup(src.UserTeam),
	}

	if src.HideNumber {
		item.Destination = model.HideString(item.Destination, 5, 0, 2)
	}

	if src.ParentId != nil {
		item.ParentId = *src.ParentId
	}

	if src.HangupPhrase != nil {
		item.HangupPhrase = *src.HangupPhrase
	}

	for _, v := range src.BlindTransfers {
		item.BlindTransfers = append(item.BlindTransfers, &engine.HistoryCall_BlindTransfer{
			Number: v.Number,
			Time:   v.Time,
		})
	}

	if src.TransferFrom != nil {
		item.TransferFrom = *src.TransferFrom
	}

	if src.TransferTo != nil {
		item.TransferTo = *src.TransferTo
	}

	if src.Result != nil {
		item.Result = *src.Result
	}

	if src.From != nil {
		item.From = &engine.Endpoint{
			Type:   src.From.Type,
			Number: setAccessString(src.From.Number, minHideString, pref, suff, hideNumbers),
			Id:     src.From.Id,
			Name:   src.From.Name,
		}

		if src.HideNumber {
			if src.From.Name == src.From.Number {
				item.From.Name = model.HideString(item.From.Name, 5, 0, 2)
			}

			item.From.Number = model.HideString(item.From.Number, 5, 0, 2)
		}
	}

	if src.To != nil {
		item.To = &engine.Endpoint{
			Type:   src.To.Type,
			Number: setAccessString(src.To.Number, minHideString, pref, suff, hideNumbers),
			Id:     src.To.Id,
			Name:   src.To.Name,
		}

		if src.HideNumber {
			if src.To.Name == src.To.Number {
				item.To.Name = model.HideString(item.To.Name, 5, 0, 2)
			}

			item.To.Number = model.HideString(item.To.Number, 5, 0, 2)
		}
	}

	if src.FromNumber != nil {
		item.FromNumber = *src.FromNumber
	}

	if src.ToNumber != nil {
		item.ToNumber = *src.ToNumber
	}

	if src.DestinationName != nil {
		item.DestinationName = *src.DestinationName
	}

	if src.SipCode != nil {
		item.SipCode = int32(*src.SipCode)
	}

	if src.Extension != nil {
		item.Extension = *src.Extension
	}

	if src.AgentDescription != nil {
		item.AgentDescription = *src.AgentDescription
	}

	if src.HangupDisposition != nil {
		item.HangupDisposition = *src.HangupDisposition
	}

	if src.BlindTransfer != nil {
		item.BlindTransfer = *src.BlindTransfer
	}

	if src.AmdAiResult != nil {
		item.AmdAiResult = *src.AmdAiResult
	}

	if accessFile {
		for _, v := range src.Files {
			item.Files = append(item.Files, toCallFileItem(v))
		}
		item.FilesJob = toCallFilesJob(src.FilesJob)
	}

	if src.RateId != nil {
		item.RateId = *src.RateId
	}
	if src.ScoreOptional != nil {
		item.ScoreOptional = *src.ScoreOptional
	}
	if src.ScoreRequired != nil {
		item.ScoreRequired = *src.ScoreRequired
	}
	item.Rates = toCallRates(src.Rates)
	item.EvaluationAgents = toEvaluationAgents(src.EvaluationAgents)

	if src.AttemptId != nil {
		item.AttemptId = *src.AttemptId
	}

	if src.ConversationId != nil {
		item.ConversationId = *src.ConversationId
	}

	item.FormFields = UnmarshalJsonpb(prettyStringMap(src.FormFields))

	if src.BridgedId != nil {
		item.BridgedId = *src.BridgedId
	}

	for _, v := range src.Forms {
		item.Forms = append(item.Forms, &engine.HistoryCall_CallForm{
			Agent:       GetProtoLookup(v.Agent),
			FormFields:  UnmarshalJsonpb(prettyStringMap(v.FormFields)),
			ReportingAt: v.ReportingAt,
		})
	}

	if src.MeetingId != nil {
		item.MeetingId = *src.MeetingId
	}

	return item
}

func marshaProtoCallQualityMetrics(m *model.QualityMetrics) *engine.HistoryCall_QualityMetrics {
	if m == nil {
		return nil
	}

	v := &engine.HistoryCall_QualityMetrics{
		SipId: m.SipID,

		// MOS метрики
		MosAvg:   float32(m.MosAvg),
		MosMin:   float32(m.MosMin),
		MosMax:   float32(m.MosMax),
		MosMinAt: int32(m.MosMinAt),
		MosMaxAt: int32(m.MosMaxAt),

		// Jitter метрики
		JitterAvg:   float32(m.JitterAvg),
		JitterMin:   float32(m.JitterMin),
		JitterMax:   float32(m.JitterMax),
		JitterMinAt: int32(m.JitterMinAt),
		JitterMaxAt: int32(m.JitterMaxAt),

		// RTT метрики
		RoundtripAvg:   float32(m.RoundtripAvg),
		RoundtripMin:   float32(m.RoundtripMin),
		RoundtripMax:   float32(m.RoundtripMax),
		RoundtripMinAt: int32(m.RoundtripMinAt),
		RoundtripMaxAt: int32(m.RoundtripMaxAt),
	}

	// WTEL-9835
	// Packet loss metrics.
	// Since 0 <= PacketlossMin <= PacketlossAvg <= PacketlossMax, checking
	// only PacketlossMax is enough to detect whether any loss occurred at all.
	// If PacketlossMax == 0, avg/min are guaranteed to be 0 too, so we skip
	// setting everything, including PacketlossMinAt/PacketlossMaxAt — there's
	// no real loss event to timestamp, so we leave them at zero-value defaults
	// instead of writing a timestamp next to a zero loss value.
	if m.PacketlossMax > 0 {
		v.PacketlossAvg = float32(m.PacketlossAvg)
		v.PacketlossMin = float32(m.PacketlossMin)
		v.PacketlossMax = float32(m.PacketlossMax)
		v.PacketlossMinAt = int32(m.PacketlossMinAt)
		v.PacketlossMaxAt = int32(m.PacketlossMaxAt)
	}

	return v
}

func prettyStringMap(ff *model.StringMap) []byte {
	if ff == nil {
		return nil
	}
	for k, v := range *ff {
		if v == "" {
			delete(*ff, k)
		} else if strings.HasPrefix(v, "[") && strings.HasSuffix(v, "]") {
			var s []string
			if e := json.Unmarshal([]byte(v), &s); e == nil {
				if len(s) == 0 {
					delete(*ff, k)
				} else {
					(*ff)[k] = strings.Join(s, ", ")
				}
			}
		}
	}

	return ff.ToSafeBytes()
}

// todo, change proto response
func prettyVariables(src *model.Variables) map[string]string {
	if src == nil {
		return nil
	}
	if len(*src) > 0 {
		res := make(map[string]string)
		for k, v := range *src {
			switch r := v.(type) {
			case string:
				res[k] = r
			case []any:
				t := make([]string, 0, len(r))
				for _, l := range r {
					t = append(t, fmt.Sprintf("%v", l))
				}
				res[k] = strings.Join(t, ", ")
			case []string:
				res[k] = strings.Join(r, ", ")
			default:
				res[k] = fmt.Sprintf("%v", v)

			}
		}
		return res
	}

	return nil
}

func toCallFileTranscriptLookups(src []*model.CallFileTranscriptLookup) []*engine.TranscriptLookup {
	if src == nil {
		return nil
	}

	res := make([]*engine.TranscriptLookup, 0, len(src))

	for _, v := range src {
		res = append(res, &engine.TranscriptLookup{
			Id:     v.Id,
			Locale: v.Locale,
			FileId: v.FileId,
			File:   GetProtoLookup(v.File),
		})
	}

	return res
}

func toCallRates(src []*model.CallRate) []*engine.HistoryCallRate {
	if src == nil {
		return nil
	}

	res := make([]*engine.HistoryCallRate, 0, len(src))
	for _, v := range src {
		r := &engine.HistoryCallRate{
			Id:        v.Id,
			CallId:    v.CallId,
			RatedUser: GetProtoLookup(v.RatedUser),
			RatedBy:   GetProtoLookup(v.RatedBy),
			CreatedAt: v.CreatedAt,
		}
		if v.ScoreRequired != nil {
			r.ScoreRequired = *v.ScoreRequired
		}
		if v.ScoreOptional != nil {
			r.ScoreOptional = *v.ScoreOptional
		}
		res = append(res, r)
	}

	return res
}

func toEvaluationAgents(src []*model.EvaluationAgent) []*engine.HistoryCallEvaluationAgent {
	if src == nil {
		return nil
	}

	res := make([]*engine.HistoryCallEvaluationAgent, 0, len(src))
	for _, v := range src {
		r := &engine.HistoryCallEvaluationAgent{
			CallId: v.CallId,
			User:   GetProtoLookup(v.User),
		}
		if v.BridgedAt != nil {
			r.BridgedAt = *v.BridgedAt
		}
		if v.RateId != nil {
			r.RateId = *v.RateId
		}
		res = append(res, r)
	}

	return res
}

func toCallFilesJob(src []*model.HistoryFileJob) []*engine.HistoryFileJob {
	if src == nil {
		return nil
	}

	res := make([]*engine.HistoryFileJob, 0, len(src))
	for _, v := range src {
		r := &engine.HistoryFileJob{
			Id:        v.Id,
			FileId:    v.FileId,
			CreatedAt: v.CreatedAt,
			Action:    toFileJobAction(v.Action),
			State:     (engine.HistoryFileJob_HistoryFileJobState)(v.State),
		}
		if v.Error != nil {
			r.ErrorDetail = *v.Error
		}
		res = append(res, r)
	}

	return res
}

func toFileJobAction(n string) engine.HistoryFileJob_HistoryFileJobAction {
	switch n {
	case "STT":
		return engine.HistoryFileJob_STT
	case "remove":
		return engine.HistoryFileJob_delete
	default:
		return engine.HistoryFileJob_undefined
	}
}

func toCallFileItem(v *model.CallFile) *engine.CallFile {
	mime := v.MimeType
	if mime == "audio/mpeg" {
		mime = "audio/mp3" // todo https://webitel.atlassian.net/browse/WTEL-8384
	}
	return &engine.CallFile{
		Id:          v.Id,
		Name:        v.Name,
		Size:        v.Size,
		MimeType:    mime,
		StartAt:     v.StartAt,
		StopAt:      v.StopAt,
		StartRecord: v.StartRecord,
		Channel:     v.Channel,
		Type:        mimeToProto(v.Channel, v.MimeType),
	}
}

func callRequestFromProto(in *engine.CreateCallRequest) *model.OutboundCallRequest {
	req := &model.OutboundCallRequest{
		Destination: in.GetDestination(),
		Params: model.CallParameters{
			Timeout:           int(in.GetParams().GetTimeout()),
			Variables:         in.GetParams().GetVariables(),
			DisableAutoAnswer: in.GetParams().GetDisableAutoAnswer(),
			Display:           in.GetParams().GetDisplay(),
			DisableStun:       in.GetParams().GetDisableStun(),
			CancelDistribute:  in.GetParams().GetCancelDistribute(),
			IsOnline:          in.GetParams().GetIsOnline(),
			HideNumber:        in.GetParams().GetHideNumber(),
			ContactId:         int(in.GetParams().GetContactId()),
		},
	}

	if in.To != nil {
		req.To = &model.EndpointRequest{}
		if in.To.AppId != "" {
			req.To.AppId = model.NewString(in.To.AppId)
		}

		if in.To.Id != 0 {
			req.To.UserId = model.NewInt64(in.To.Id)
		}

	}

	if in.From != nil {
		req.From = &model.EndpointRequest{}
		if in.From.AppId != "" {
			req.From.AppId = model.NewString(in.From.AppId)
		}

		if in.From.Id != 0 {
			req.From.UserId = model.NewInt64(in.From.Id)
		}

		if in.From.Extension != "" {
			req.From.Extension = model.NewString(in.From.Extension)
		}
	}
	return req
}

func mimeToProto(channel, mime string) engine.CallFileType {
	if channel == model.FileChannelScreenRecordings {
		return engine.CallFileType_file_type_screensharing
	} else if strings.HasPrefix(mime, "audio/") {
		return engine.CallFileType_file_type_audio
	} else if strings.HasPrefix(mime, "video/") {
		return engine.CallFileType_file_type_video
	} else if strings.HasPrefix(mime, "image/") {
		return engine.CallFileType_file_type_screenshot
	} else if strings.HasPrefix(mime, "application/pdf") {
		return engine.CallFileType_file_type_pdf
	} else {
		return engine.CallFileType_file_type_empty
	}
}

func toCallAnnotation(src []*model.CallAnnotation) []*engine.CallAnnotation {
	if src == nil {
		return nil
	}

	res := make([]*engine.CallAnnotation, 0, len(src))
	for _, v := range src {
		res = append(res, toEngineAnnotation(v))
	}

	return res
}

func toCallHold(src []*model.CallHold) []*engine.CallHold {
	if src == nil {
		return nil
	}

	res := make([]*engine.CallHold, 0, len(src))
	for _, v := range src {
		res = append(res, &engine.CallHold{
			Start: v.Start,
			Stop:  v.Finish,
			Sec:   v.Sec,
		})
	}

	return res
}

func defaultInt(i *int) int32 {
	if i != nil {
		return int32(*i)
	}
	return 0
}

func defaultBigInt(i *int64) int64 {
	if i != nil {
		return *i
	}
	return 0
}

func defaultString(s *string) string {
	if s != nil {
		return *s
	}

	return ""
}

func setAccessString(str string, min, p, s int, h bool) string {
	if !h {
		return str
	}

	return model.HideString(str, min, p, s)
}

func toQueueTypes(types []engine.QueueType) []int8 {
	l := len(types)
	if l == 0 {
		return nil
	}

	qt := make([]int8, 0, l)

	for _, t := range types {
		if parsed := toQueueType(t); t >= 0 {
			qt = append(qt, parsed)
		}
	}

	return qt
}

func toQueueType(t engine.QueueType) int8 {
	switch t {
	case engine.QueueType_QUEUE_TYPE_AGENT_TASK:
		return model.QueueTypeAgentTask
	case engine.QueueType_QUEUE_TYPE_INBOUND_CALL:
		return model.QueueTypeInboundCall
	case engine.QueueType_QUEUE_TYPE_INBOUND_CHAT:
		return model.QueueTypeInboundChat
	case engine.QueueType_QUEUE_TYPE_INBOUND_IM:
		return model.QueueTypeInboundIM
	case engine.QueueType_QUEUE_TYPE_IVR_CALL:
		return model.QueueTypeIVRCall
	case engine.QueueType_QUEUE_TYPE_OFFLINE:
		return model.QueueTypeOfflineCall
	case engine.QueueType_QUEUE_TYPE_OUTBOUND_CALL:
		return model.QueueTypeOutboundCall
	case engine.QueueType_QUEUE_TYPE_OUTBOUND_TASK:
		return model.QueueTypeOutboundTask
	case engine.QueueType_QUEUE_TYPE_PREDICTIVE_CALL:
		return model.QueueTypePredictCall
	case engine.QueueType_QUEUE_TYPE_PREVIEW_CALL:
		return model.QueueTypePreviewCall
	case engine.QueueType_QUEUE_TYPE_PROGRESSIVE_CALL:
		return model.QueueTypeProgressiveCall
	default:
		return -1
	}
}
