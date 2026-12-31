package grpc_api

import (
	"context"
	"fmt"

	"google.golang.org/protobuf/encoding/protojson"

	"github.com/webitel/engine/gen/engine"
	"github.com/webitel/engine/model"
)

type userNotification struct {
	*API
	engine.UnsafeUserNotificationServiceServer
}

func NewUserNotificationApi(api *API) *userNotification {
	return &userNotification{API: api}
}

func (api *userNotification) SearchUserNotification(ctx context.Context, in *engine.SearchUserNotificationRequest) (*engine.ListUserNotification, error) {
	session, err := api.ctrl.GetSessionFromCtx(ctx)
	if err != nil {
		return nil, err
	}

	req := &model.SearchUserNotification{
		ListRequest: model.ListRequest{
			Q:       in.GetQ(),
			Page:    int(in.GetPage()),
			PerPage: int(in.GetSize()),
			Fields:  in.GetFields(),
			Sort:    in.GetSort(),
		},
		CreatedAt:  toModelFilterBetween(in.GetCreatedAt()),
		Read:       in.Read,
		WarningIDs: toModelWarningIDs(in.GetWarningId()),
	}

	list, endList, err := api.ctrl.SearchUserNotification(ctx, session, req)
	if err != nil {
		return nil, err
	}

	items := make([]*engine.UserNotification, 0, len(list))
	for _, v := range list {
		item, err := transformUserNotification(v)
		if err != nil {
			return nil, err
		}

		items = append(items, item)
	}

	return &engine.ListUserNotification{
		Next:  !endList,
		Items: items,
	}, nil
}

func (api *userNotification) CountUserNotification(ctx context.Context, in *engine.CountUserNotificationRequest) (*engine.CountUserNotificationResponse, error) {
	session, err := api.ctrl.GetSessionFromCtx(ctx)
	if err != nil {
		return nil, err
	}

	req := &model.SearchUserNotification{
		ListRequest: model.ListRequest{
			Q: in.GetQ(),
		},
		CreatedAt:  toModelFilterBetween(in.GetCreatedAt()),
		Read:       in.Read,
		WarningIDs: toModelWarningIDs(in.GetWarningId()),
	}

	count, err := api.ctrl.CountUserNotification(ctx, session, req)
	if err != nil {
		return nil, err
	}

	return &engine.CountUserNotificationResponse{
		Count: &count,
	}, nil
}

func (api *userNotification) MarkReadUserNotification(ctx context.Context, in *engine.MarkReadUserNotificationRequest) (*engine.MarkReadUserNotificationResponse, error) {
	session, err := api.ctrl.GetSessionFromCtx(ctx)
	if err != nil {
		return nil, err
	}

	count, err := api.ctrl.MarkReadUserNotification(ctx, session, in.GetId(), in.GetAll())
	if err != nil {
		return nil, err
	}

	return &engine.MarkReadUserNotificationResponse{
		Count: &count,
	}, nil
}

func toModelFilterBetween(src *engine.FilterBetween) *model.FilterBetween {
	if src == nil {
		return nil
	}

	return &model.FilterBetween{
		From: src.GetFrom(),
		To:   src.GetTo(),
	}
}

func toModelWarningIDs(src []engine.UserNotification_WarningId) []string {
	if len(src) == 0 {
		return nil
	}

	ids := make([]string, 0, len(src))
	for _, v := range src {
		ids = append(ids, v.String())
	}

	return ids
}

func transformUserNotification(src *model.UserNotification) (*engine.UserNotification, error) {
	res := &engine.UserNotification{
		Id:        src.Id,
		CreatedAt: model.TimeToInt64(src.CreatedAt),
		Type:      engine.UserNotification_Type(engine.UserNotification_Type_value[src.Type]),
		Message:   src.Message,
		ReadAt:    model.TimeToInt64(src.ReadAt),
	}

	if src.WarningID != nil {
		res.WarningId = engine.UserNotification_WarningId(engine.UserNotification_WarningId_value[*src.WarningID])
	}

	if src.WarningData != nil {
		data := &engine.UserNotification_WarningData{}

		err := protojson.UnmarshalOptions{DiscardUnknown: true}.Unmarshal(*src.WarningData, data)
		if err != nil {
			return nil, model.NewInternalError("grpc.user_notification.warning_data", fmt.Sprintf("decode warning data of notification %d: %s", src.Id, err))
		}

		res.WarningData = data
	}

	return res, nil
}
