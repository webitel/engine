package model

import (
	"bytes"
	"encoding/json"
	"fmt"
	"reflect"
	"strconv"
	"strings"
	"time"
)

const (
	SysNameOmnichannel                       = "enable_omnichannel"
	SysNameMemberInsertChunkSize             = "member_chunk_size"
	SysNameAmdCancelNotHuman                 = "amd_cancel_not_human"
	SysNameTwoFactorAuthorization            = "enable_2fa"
	SysNameExportSettings                    = "export_settings"
	SysNameSearchNumberLength                = "search_number_length"
	SysNameChatAiConnection                  = "chat_ai_connection"
	SysNamePasswordRegExp                    = "password_reg_exp"
	SysNamePasswordValidationText            = "password_validation_text"
	SysNameAutolinkCallToContact             = "autolink_call_to_contact"
	SysNamePeriodToPlaybackRecord            = "period_to_playback_records"
	SysNameIsFulltextSearchEnabled           = "is_fulltext_search_enabled"
	SysNameHideContact                       = "wbt_hide_contact"
	SysNameShowFullContact                   = "show_full_contact"
	SysNameCallEndSoundNotification          = "call_end_sound_notification"
	SysNameCallEndPushNotification           = "call_end_push_notification"
	SysNameChatEndSoundNotification          = "chat_end_sound_notification"
	SysNameChatEndPushNotification           = "chat_end_push_notification"
	SysNameTaskEndSoundNotification          = "task_end_sound_notification"
	SysNameTaskEndPushNotification           = "task_end_push_notification"
	SysNamePushNotificationTimeout           = "push_notification_timeout"
	SysNameLabelsToLimitContacts             = "labels_to_limit_contacts"
	SysNameAutolinkMailToContact             = "autolink_mail_to_contact"
	SysNameNewMessageSoundNotification       = "new_message_sound_notification"
	SysNameNewChatSoundNotification          = "new_chat_sound_notification"
	SysNameScreenshotInterval                = "screenshot_interval"
	SysNamePasswordExpiryDays                = "password_expiry_days"
	SysNamePasswordMinLength                 = "password_min_length"
	SysNamePasswordCategories                = "password_categories"
	SysNamePasswordContainsLogin             = "password_contains_login"
	SysNamePasswordWarningDays               = "password_warning_days"
	SysNameDefaultPassword                   = "default_password"
	SysNameExpandContactTabs                 = "expand_contact_tabs"
	SysNameDefaultWorkspaceTab               = "default_workspace_tab"
	SysNameBlockAllMemberNumbers             = "block_all_member_numbers_from_list"
	SysNameLoginOptions                      = "login_options"
	SysNameDefaultMembersFilter              = "default_members_filter"
	SysNameSelfAssignedCallSoundNotification = "self_assigned_call_sound_notification"
	SysNameRecordAllCalls                    = "record_all_calls"
	SysNameAutoDeactivationPeriod            = "auto_deactivation_period"
	SysNameAutoDeletionPeriod                = "auto_deletion_period"
	SysNameMaxLoginAttempts                  = "max_login_attempts"
	SysNameBlockLoginTime                    = "block_login_time"
	SysNameAutoGenerateExtensionNumber       = "auto_generate_extension_number"
	SysNameNotificationDisplayTimeout        = "notification_display_timeout"
	SysNameOpenNewInteractionCard            = "open_new_interaction_card"
)

const (
	DefaultMaxLoginAttempts = 5
	DefaultBlockLoginTime   = 60
)

type SysValue json.RawMessage

type SystemSetting struct {
	Id    int32           `json:"id" db:"id"`
	Name  string          `json:"name" db:"name"`
	Value json.RawMessage `json:"value" db:"value"`
}

var availableInteractionCardTypes = map[string]struct{}{
	"call":  {},
	"chat":  {},
	"task":  {},
	"email": {},
}

var availableDefaultMembersFilterOptions = map[string]struct{}{
	"this day":   {},
	"this week":  {},
	"this month": {},
}

type AvailableSystemSetting struct {
	Name string `json:"name" db:"name"`
}

type SystemSettingPath struct {
	Value json.RawMessage `json:"value" db:"value"`
}

type SearchSystemSetting struct {
	ListRequest
	Name []string
}

type AvailableSearchSystemSetting struct {
	ListRequest
}

func (SystemSetting) DefaultOrder() string {
	return "name"
}

func (SystemSetting) AllowFields() []string {
	return []string{"id", "name", "value"}
}

func (s SystemSetting) DefaultFields() []string {
	return s.AllowFields()
}

func (SystemSetting) EntityName() string {
	return "system_settings"
}

func validateDefaultMembersFilter(filter string) AppError {
	if _, exists := availableDefaultMembersFilterOptions[filter]; !exists {
		return NewBadRequestError(
			"model.system_settings.validate_default_members_filter",
			`default_members_filter can be only one of next values: "this day", "this week", "this month"`,
		)
	}

	return nil
}

func validateOpenNewInteractionCard(value json.RawMessage) AppError {
	var types []string
	if err := json.Unmarshal(value, &types); err != nil || len(types) == 0 {
		return NewBadRequestError(
			"model.SystemSetting.open_new_interaction_card.invalid.value",
			`value is not properly formed required: non-empty array of "call", "chat", "task", "email"`,
		)
	}

	for _, t := range types {
		if _, ok := availableInteractionCardTypes[t]; !ok {
			return NewBadRequestError(
				"model.SystemSetting.open_new_interaction_card.invalid.value",
				fmt.Sprintf(`%q is not allowed, use "call", "chat", "task" or "email"`, t),
			)
		}
	}

	return nil
}

func (s *SystemSetting) IsValid() AppError {
	switch s.Name {
	case SysNameOmnichannel, SysNameAmdCancelNotHuman:
		return nil
	case SysNameMemberInsertChunkSize, SysNameSearchNumberLength,
		SysNamePeriodToPlaybackRecord, SysNamePushNotificationTimeout, SysNameScreenshotInterval,
		SysNamePasswordExpiryDays, SysNamePasswordMinLength, SysNamePasswordWarningDays,
		SysNameMaxLoginAttempts, SysNameBlockLoginTime, SysNameNotificationDisplayTimeout,
		SysNameAutoGenerateExtensionNumber:
		value := SysValue(s.Value)
		i := value.Int()

		if i == nil || *i < 1 {
			return NewBadRequestError("model.SystemSetting.invalid.int.value", "The value should be more than 1")
		}
	case SysNameAutoDeactivationPeriod, SysNameAutoDeletionPeriod:
		value := SysValue(s.Value)
		i := value.Int()

		if i == nil || *i < 0 {
			return NewBadRequestError("model.SystemSetting.invalid.int.value", "The value should be a non-negative integer")
		}
	case SysNameChatAiConnection,
		SysNamePasswordRegExp,
		SysNamePasswordValidationText,
		SysNameDefaultPassword,
		SysNameDefaultWorkspaceTab,
		SysNameLoginOptions,
		SysNameDefaultMembersFilter:
		value := SysValue(s.Value)
		str := value.Str()

		if str == nil || strings.TrimSpace(*str) == "" {
			return NewBadRequestError("model.SystemSetting.invalid.str.value", "The value invalid string value")
		}

		if s.Name == SysNameDefaultMembersFilter {
			if werr := validateDefaultMembersFilter(*str); werr != nil {
				return werr
			}
		}
	case SysNameTwoFactorAuthorization,
		SysNameAutolinkCallToContact,
		SysNameAutolinkMailToContact,
		SysNameIsFulltextSearchEnabled,
		SysNameHideContact,
		SysNameShowFullContact,
		SysNameCallEndSoundNotification,
		SysNameCallEndPushNotification,
		SysNameChatEndSoundNotification,
		SysNameChatEndPushNotification,
		SysNameTaskEndSoundNotification,
		SysNameTaskEndPushNotification,
		SysNameNewMessageSoundNotification,
		SysNameNewChatSoundNotification,
		SysNamePasswordContainsLogin,
		SysNameExpandContactTabs,
		SysNameBlockAllMemberNumbers,
		SysNameSelfAssignedCallSoundNotification,
		SysNameRecordAllCalls:
		value := SysValue(s.Value)
		i := value.Bool()

		if i == nil {
			return NewBadRequestError("model.SystemSetting.invalid.bool.value", "invalid bool value")
		}
	case SysNameExportSettings:
		export := struct {
			Format    string `json:"format,omitempty"`
			Separator string `json:"separator,omitempty"`
		}{}
		err := json.Unmarshal(s.Value, &export)
		if err != nil {
			return NewBadRequestError("model.SystemSetting.export_settings.invalid.value", "value is not properly formed")
		}
	case SysNameLabelsToLimitContacts:
		var labels []struct {
			Label string `json:"label"`
		}
		err := json.Unmarshal(s.Value, &labels)
		if err != nil {
			return NewBadRequestError("model.SystemSetting.labels_to_limit_contacts.invalid.value", `value is not properly formed required: [{"label":"string"}]`)
		}
	case SysNamePasswordCategories:
		var categories []struct {
			Category string `json:"category"`
		}
		err := json.Unmarshal(s.Value, &categories)
		if err != nil {
			return NewBadRequestError("model.SystemSetting.password_categories.invalid.value", `value is not properly formed required: [{"category":"string"}]`)
		}
	case SysNameOpenNewInteractionCard:
		return validateOpenNewInteractionCard(s.Value)
	default:
		return NewBadRequestError("model.SystemSetting.invalid_value", fmt.Sprintf("%s is not allowed", s.Name))
	}
	return nil
}

var sensitiveSystemSettings = map[string]struct{}{
	SysNameDefaultPassword:  {},
	SysNameChatAiConnection: {},
}

var liveSystemSettings = map[string]struct{}{
	SysNameCallEndSoundNotification:          {},
	SysNameCallEndPushNotification:           {},
	SysNameChatEndSoundNotification:          {},
	SysNameChatEndPushNotification:           {},
	SysNameTaskEndSoundNotification:          {},
	SysNameTaskEndPushNotification:           {},
	SysNamePushNotificationTimeout:           {},
	SysNameNewMessageSoundNotification:       {},
	SysNameNewChatSoundNotification:          {},
	SysNameSelfAssignedCallSoundNotification: {},
	SysNameHideContact:                       {},
	SysNameShowFullContact:                   {},
	SysNameExpandContactTabs:                 {},
	SysNameDefaultWorkspaceTab:               {},
	SysNameScreenshotInterval:                {},
	SysNameOpenNewInteractionCard:            {},
}

func IsSensitiveSystemSetting(name string) bool {
	_, ok := sensitiveSystemSettings[name]

	return ok
}

func IsLiveSystemSetting(name string) bool {
	_, ok := liveSystemSettings[name]

	return ok
}

func (s *SystemSetting) Sanitized() *SystemSetting {
	c := *s
	if IsSensitiveSystemSetting(s.Name) {
		c.Value = nil
	}

	return &c
}

func NewSystemSettingsNotification(domainID int64, s *SystemSetting) *Notification {
	if s == nil || !IsLiveSystemSetting(s.Name) {
		return nil
	}

	body := map[string]any{"name": s.Name}
	if !IsSensitiveSystemSetting(s.Name) && len(s.Value) != 0 {
		body["value"] = s.Value
	}

	return &Notification{
		DomainId:  domainID,
		Action:    NotificationSystemSettings,
		CreatedAt: GetMillis(),
		Body:      body,
		Broadcast: true,
	}
}

func (s *SystemSetting) ValueEquals(other *SystemSetting) bool {
	if s == nil || other == nil {
		return s == other
	}

	var a, b any
	if json.Unmarshal(s.Value, &a) != nil || json.Unmarshal(other.Value, &b) != nil {
		return bytes.Equal(s.Value, other.Value)
	}

	return reflect.DeepEqual(a, b)
}

type SystemSettingEvent struct {
	Name     string
	DomainID int64
}

func NewSystemSettingEventFromRoutingKey(rk string) (*SystemSettingEvent, AppError) {
	parts := strings.Split(rk, ".")
	if len(parts) < 4 {
		return nil, NewBadRequestError(
			"model.system_settings.new_system_setting_event.invalid_rk_len",
			fmt.Sprintf("received routing key %q with len less than 4", rk),
		)
	}

	if parts[0] != (SystemSetting{}).EntityName() || parts[1] == "" {
		return nil, NewBadRequestError(
			"model.system_settings.new_system_setting_event.invalid_rk",
			fmt.Sprintf("received unexpected routing key %q", rk),
		)
	}

	domainID, err := strconv.ParseInt(parts[3], 10, 64)
	if err != nil || domainID <= 0 {
		return nil, NewBadRequestError(
			"model.system_settings.new_system_setting_event.invalid_domain_id",
			fmt.Sprintf("received invalid domain id in routing key %q", rk),
		)
	}

	return &SystemSettingEvent{Name: parts[1], DomainID: domainID}, nil
}

func SystemSettingCacheKey(domainID int64, name string) string {
	return fmt.Sprintf("%d-%s", domainID, name)
}

func (s *SystemSetting) Patch(p *SystemSettingPath) {
	if p.Value != nil {
		s.Value = p.Value
	}
}

func (v *SysValue) Int() *int {
	if v == nil {
		return nil
	}

	i, err := strconv.Atoi(string(*v))
	if err != nil {
		return nil
	}

	return &i
}

func (v *SysValue) Str() *string {
	if v == nil {
		return nil
	}

	var val string
	err := json.Unmarshal(*v, &val)
	if err != nil {
		return nil
	}

	return &val
}

func (v *SysValue) Bool() *bool {
	if v == nil {
		return nil
	}

	i, err := strconv.ParseBool(string(*v))
	if err != nil {
		return nil
	}

	return &i
}

func PrepareDefaultMembersFilter(filterValue SysValue) *FilterBetween {
	str := filterValue.Str()
	now := time.Now().UTC()
	from := time.Date(now.Year(), now.Month()-1, 1, 0, 0, 0, 0, time.UTC)

	if str != nil {
		switch strings.ToLower(*str) {
		case "this day":
			from = time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)
		case "this week":
			weekday := int(now.Weekday())
			if weekday == 0 {
				weekday = 7
			}

			monday := now.AddDate(0, 0, -(weekday - 1))
			from = time.Date(monday.Year(), monday.Month(), monday.Day(), 0, 0, 0, 0, time.UTC)
		case "this month":
			from = time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, time.UTC)
		}
	}

	return &FilterBetween{
		From: from.UnixMilli(),
		To:   now.UnixMilli(),
	}
}
