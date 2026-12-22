package model

import (
	"fmt"
	"maps"
	"math"
	"regexp"
	"strconv"
)

const (
	QueueTypeOfflineCall int8 = iota
	QueueTypeInboundCall
	QueueTypeIVRCall
	QueueTypePreviewCall
	QueueTypeProgressiveCall
	QueueTypePredictCall
	QueueTypeInboundChat
	QueueTypeAgentTask
	QueueTypeOutboundTask
	QueueTypeInboundIM
	QueueTypeOutboundCall
	QueueTypeInboundEmail int8 = 11
)

const (
	QueuePayloadProgressiveCountKey string = "progressive_count"
	QueuePayloadMaxAgentLineKey     string = "max_agent_line"
	QueuePayloadAgentRingtoneKey    string = "agent_ringtone"
	// QueuePayloadCommunicationTimeoutsKey holds the dial timeout of a predictive queue per communication type:
	// [{"type_id": 1, "timeout": 30}]. A type without an entry uses the queue's originate_timeout.
	QueuePayloadCommunicationTimeoutsKey string = "communication_timeouts"
	// QueuePayloadSequentialCommunicationsKey makes a predictive queue dial every communication of the member
	// within one attempt.
	QueuePayloadSequentialCommunicationsKey string = "sequential_communications"
	// QueuePayloadWaitAgentSchemaIdKey is the routing schema a predictive queue starts for an answered member
	// when no agent became free within max_wait_time. Not set: the call is hung up.
	QueuePayloadWaitAgentSchemaIdKey string = "wait_agent_schema_id"
)

// agentRingtonePattern accepts a plain ringtone file name, without a path.
var agentRingtonePattern = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]*$`)

const (
	QueueDefaultProgressiveCountValue int = 1
	QueueDefaultMaxAgentLine          int = 5
	QueueAgentRingtoneMaxLength       int = 255
	QueueCommunicationTimeoutMaxSec   int = 3600
)

// QueuePayloadEmailAutoReleaseSecKey is the offer deadline of an Inbound Email Queue; 0 or unset turns it off.
const QueuePayloadEmailAutoReleaseSecKey string = "email_auto_release_sec"

type Queue struct {
	DomainRecord

	Strategy             string          `json:"strategy" db:"strategy"`
	Enabled              bool            `json:"enabled" db:"enabled"`
	Payload              StringInterface `json:"payload" db:"payload"`
	Calendar             *Lookup         `json:"calendar" db:"calendar"`
	Priority             int             `json:"priority" db:"priority"`
	Name                 string          `json:"name" db:"name"`
	Variables            StringMap       `json:"variables" db:"variables"`
	Timeout              int             `json:"timeout" db:"-"`          //todo del me
	SecLocateAgent       int             `json:"sec_locate_agent" db:"-"` //todo del me
	DncList              *Lookup         `json:"dnc_list" db:"dnc_list"`
	Type                 int8            `json:"type" db:"type"`
	Team                 *Lookup         `json:"team" db:"team"`
	Schema               *Lookup         `json:"schema" db:"schema"`
	Description          string          `json:"description" db:"description"`
	Count                int             `json:"count" db:"count"`
	Waiting              int             `json:"waiting" db:"waiting"`
	Active               int             `json:"active" db:"active"`
	Ringtone             *Lookup         `json:"ringtone" db:"ringtone"`
	DoSchema             *Lookup         `json:"do_schema" db:"do_schema"`
	AfterSchema          *Lookup         `json:"after_schema" db:"after_schema"`
	StickyAgent          bool            `json:"sticky_agent" db:"sticky_agent"`
	Processing           bool            `json:"processing" db:"processing"`
	ProcessingSec        uint32          `json:"processing_sec" db:"processing_sec"`
	ProcessingAutosave   bool            `json:"processing_autosave" db:"processing_autosave"`
	ProcessingRenewalSec uint32          `json:"processing_renewal_sec" db:"processing_renewal_sec"`
	FormSchema           *Lookup         `json:"form_schema" db:"form_schema"`

	ProlongationEnabled bool   `json:"prolongation_enabled" db:"prolongation_enabled"`
	RepeatsNumber       uint32 `json:"prolongation_repeats_number" db:"prolongation_repeats_number"`
	ProlongationTimeSec uint32 `json:"prolongation_time_sec" db:"prolongation_time_sec"`
	IsTimeoutRetry      bool   `json:"prolongation_is_timeout_retry" db:"prolongation_is_timeout_retry"`

	TaskProcessing *QueueTaskProcessing `json:"task_processing" db:"task_processing"`
	Grantee        *Lookup              `json:"grantee" db:"grantee"`
	Tags           StringArray          `json:"tags" db:"tags"`

	ResourceGroups []*Lookup `json:"resource_groups" db:"resource_groups"`
	Resources      []*Lookup `json:"resources" db:"resources"`
}

type QueueTaskProcessing struct {
	Enabled            bool    `json:"enabled"`
	Sec                uint32  `json:"sec"`
	RenewalSec         uint32  `json:"renewal_sec"`
	FormSchema         *Lookup `json:"form_schema"`
	ProcessingAutosave bool    `json:"processing_autosave"`

	ProlongationOptions *QueueTaskProcessingProlongationOptions `json:"prolongation_options" db:"prolongation_options"`
}

type QueueTaskProcessingProlongationOptions struct {
	ProlongationEnabled bool   `json:"prolongation_enabled"`
	RepeatsNumber       uint32 `json:"prolongation_repeats_number"`
	ProlongationTimeSec uint32 `json:"prolongation_time_sec"`
	IsTimeoutRetry      bool   `json:"prolongation_is_timeout_retry"`
}

func (q *QueueTaskProcessingProlongationOptions) IsValid() AppError {
	if q.ProlongationEnabled && (q.ProlongationTimeSec == 0 || q.RepeatsNumber == 0) {
		return NewBadRequestError("controller.queue.valid.prolongation_fields", "prolongation number fields must be greater than 0")
	}

	return nil
}

func (q Queue) AllowFields() []string {
	return []string{"id", "strategy", "enabled", "payload", "priority", "updated_at", "name", "variables",
		"domain_id", "type", "created_at", "created_by", "updated_by", "calendar", "dnc_list", "team", "description",
		"schema", "count", "waiting", "active", "ringtone", "do_schema", "after_schema", "sticky_agent",
		"processing", "processing_sec", "processing_renewal_sec", "form_schema", "task_processing", "grantee", "tags",
		"prolongation_enabled", "prolongation_repeats_number", "prolongation_time_sec",
		"prolongation_is_timeout_retry", "resource_groups", "resources",
	}
}

func (q Queue) DefaultOrder() string {
	return "-priority"
}

func (q Queue) DefaultFields() []string {
	return []string{"id", "enabled", "priority", "updated_at", "name", "type", "created_at", "created_by", "updated_by",
		"team", "count", "waiting", "active", "tags", "resource_groups", "resources"}
}

func (q Queue) EntityName() string {
	return "cc_queue_list"
}

type SearchQueue struct {
	ListRequest
	Ids     []string
	Types   []uint32
	TeamIds []int32
	Tags    []string
	Enabled *bool
}

type SearchQueueReportGeneral struct {
	ListRequest
	JoinedAt FilterBetween
	QueueIds []int32
	TeamIds  []int32
	Types    []int32
}

type QueueAgentAgg struct {
	Online     uint32 `json:"online" db:"online"`
	Pause      uint32 `json:"pause" db:"pause"`
	Offline    uint32 `json:"offline" db:"offline"`
	Free       uint32 `json:"free" db:"free"`
	Total      uint32 `json:"total" db:"total"`
	Busy       uint32 `json:"busy" db:"busy"`
	AllowPause *int32 `json:"allow_pause" db:"allow_pause"`
}

type QueueReportGeneral struct {
	Queue       Lookup         `json:"queue" db:"queue"`
	Team        *Lookup        `json:"team" db:"team"`
	AgentStatus *QueueAgentAgg `json:"agent_status" db:"agent_status"`

	Missed    uint32 `json:"missed" db:"missed"`
	Processed uint32 `json:"processed" db:"processed"`
	Waiting   uint32 `json:"waiting" db:"waiting"`

	Count       uint64  `json:"count" db:"count"`
	Transferred uint32  `json:"transferred" db:"transferred"`
	Abandoned   uint32  `json:"abandoned" db:"abandoned"`
	Attempts    uint32  `json:"attempts" db:"attempts"`
	Bridged     float32 `json:"bridged" db:"bridged"`

	SumBillSec float32 `json:"sum_bill_sec" db:"sum_bill_sec"`
	AvgWrapSec float32 `json:"avg_wrap_sec" db:"avg_wrap_sec"`
	AvgAwtSec  float32 `json:"avg_awt_sec" db:"avg_awt_sec"`
	AvgAsaSec  float32 `json:"avg_asa_sec" db:"avg_asa_sec"`
	AvgAhtSec  float32 `json:"avg_aht_sec" db:"avg_aht_sec"`
	Sl20       float32 `json:"sl20" db:"sl20"`
	Sl30       float32 `json:"sl30" db:"sl30"`
}

type QueueReportGeneralAgg struct {
	Next  bool                  `json:"next"`
	Items []*QueueReportGeneral `json:"items" db:"items"`
	Aggs  QueueAgentAgg         `json:"aggs"`
}

type QueuePatch struct {
	UpdatedBy            Lookup
	Strategy             *string         `json:"strategy" db:"strategy"`
	Enabled              *bool           `json:"enabled" db:"enabled"`
	Payload              StringInterface `json:"payload" db:"payload"`
	Calendar             *Lookup         `json:"calendar" db:"calendar"`
	Priority             *int            `json:"priority" db:"priority"`
	Name                 *string         `json:"name" db:"name"`
	Variables            StringMap       `json:"variables" db:"variables"`
	DncList              *Lookup         `json:"dnc_list" db:"dnc_list"`
	Team                 *Lookup         `json:"team" db:"team"`
	Schema               *Lookup         `json:"schema" db:"schema"`
	Ringtone             *Lookup         `json:"ringtone" db:"ringtone"`
	DoSchema             *Lookup         `json:"do_schema" db:"do_schema"`
	AfterSchema          *Lookup         `json:"after_schema" db:"after_schema"`
	Description          *string         `json:"description" db:"description"`
	StickyAgent          *bool           `json:"sticky_agent" db:"sticky_agent"`
	Processing           *bool           `json:"processing" db:"processing"`
	ProcessingSec        *uint32         `json:"processing_sec" db:"processing_sec"`
	ProcessingRenewalSec *uint32         `json:"processing_renewal_sec" db:"processing_renewal_sec"`
	ProcessingAutosave   *bool           `json:"processing_autosave" db:"processing_autosave"`
	FormSchema           *Lookup         `json:"form_schema" db:"form_schema"`
	Grantee              *Lookup         `json:"grantee" db:"grantee"`
	Tags                 StringArray     `json:"tags" db:"tags"`

	ProlongationEnabled *bool   `json:"prolongation_enabled" db:"prolongation_enabled"`
	RepeatsNumber       *uint32 `json:"prolongation_repeats_number" db:"prolongation_repeats_number"`
	ProlongationTimeSec *uint32 `json:"prolongation_time_sec" db:"prolongation_time_sec"`
	IsTimeoutRetry      *bool   `json:"prolongation_is_timeout_retry" db:"prolongation_is_timeout_retry"`
}

type QueueGlobalStateResponse struct {
	IsAllEnabled  *bool   `json:"is_all_enabled" db:"is_all_enabled"`
	PotentialRows *uint32 `json:"potential_rows" db:"potential_rows"`
}

func (q *Queue) Patch(p *QueuePatch) {
	// TODO
	q.UpdatedAt = GetMillis()
	q.UpdatedBy = &p.UpdatedBy

	if p.Strategy != nil {
		q.Strategy = *p.Strategy
	}

	if p.Enabled != nil {
		q.Enabled = *p.Enabled
	}

	if p.Payload != nil {
		if q.Payload == nil {
			q.Payload = StringInterface{}
		}

		maps.Copy(q.Payload, p.Payload)
	}

	if p.Calendar != nil {
		q.Calendar = p.Calendar
	}

	if p.Priority != nil {
		q.Priority = *p.Priority
	}

	if p.Name != nil {
		q.Name = *p.Name
	}

	if p.Variables != nil {
		q.Variables = p.Variables
	}

	if p.DncList != nil {
		q.DncList = p.DncList
	}

	if p.Schema != nil {
		q.Schema = p.Schema
	}

	if p.Team != nil {
		q.Team = p.Team
	}

	if p.Description != nil {
		q.Description = *p.Description
	}

	if p.Ringtone != nil {
		q.Ringtone = p.Ringtone
	}

	if p.DoSchema != nil {
		q.DoSchema = p.DoSchema
	}

	if p.AfterSchema != nil {
		q.AfterSchema = p.AfterSchema
	}

	if p.StickyAgent != nil {
		q.StickyAgent = *p.StickyAgent
	}

	if p.Processing != nil {
		q.Processing = *p.Processing
	}

	if p.ProcessingSec != nil {
		q.ProcessingSec = *p.ProcessingSec
	}

	if p.ProcessingRenewalSec != nil {
		q.ProcessingRenewalSec = *p.ProcessingRenewalSec
	}

	if p.ProcessingAutosave != nil {
		q.ProcessingAutosave = *p.ProcessingAutosave
	}

	if p.FormSchema != nil {
		q.FormSchema = p.FormSchema
	}

	if p.Grantee != nil {
		q.Grantee = p.Grantee
	}

	if p.Tags != nil {
		q.Tags = p.Tags
	}

	if p.ProlongationEnabled != nil && q.TaskProcessing.ProlongationOptions != nil {
		q.TaskProcessing.ProlongationOptions.ProlongationEnabled = *p.ProlongationEnabled
	}

	if p.RepeatsNumber != nil && q.TaskProcessing.ProlongationOptions != nil {
		q.TaskProcessing.ProlongationOptions.RepeatsNumber = *p.RepeatsNumber
	}

	if p.ProlongationTimeSec != nil && q.TaskProcessing.ProlongationOptions != nil {
		q.TaskProcessing.ProlongationOptions.ProlongationTimeSec = *p.ProlongationTimeSec
	}

	if p.IsTimeoutRetry != nil && q.TaskProcessing.ProlongationOptions != nil {
		q.TaskProcessing.ProlongationOptions.IsTimeoutRetry = *p.IsTimeoutRetry
	}
}

func (q *Queue) IsValid() AppError {
	if q == nil {
		return NewBadRequestError("model.cc_queue.validate.empty", "Queue configuration cannot be empty")
	}

	if q.Payload == nil {
		return NewBadRequestError("model.cc_queue.validate.payload.empty", "Queue payload is required and cannot be empty")
	}

	if err := q.prepareProgressiveCount(); err != nil {
		return err
	}

	if err := q.validateMaxAgentLines(); err != nil {
		return err
	}

	if err := q.validateCalendar(); err != nil {
		return err
	}

	if err := q.validateEmailAutoRelease(); err != nil {
		return err
	}

	if err := q.validateAgentRingtone(); err != nil {
		return err
	}

	if err := q.validateCommunicationTimeouts(); err != nil {
		return err
	}

	if err := q.validateSequentialCommunications(); err != nil {
		return err
	}

	if err := q.validateWaitAgentSchemaId(); err != nil {
		return err
	}

	return nil
}

func (q *Queue) prepareProgressiveCount() AppError {
	if !q.IsProgressiveOrPredictive() {
		return nil
	}

	progressiveCountValue, exists := q.Payload[QueuePayloadProgressiveCountKey]
	if !exists {
		progressiveCountValue = QueueDefaultProgressiveCountValue
	}

	progessiveCount, err := q.tryRetrieveNumberConfigurationParameter(QueuePayloadProgressiveCountKey, progressiveCountValue)
	if err != nil {
		progessiveCount = QueueDefaultProgressiveCountValue
	}

	q.Payload[QueuePayloadProgressiveCountKey] = max(progessiveCount, QueueDefaultProgressiveCountValue)

	return nil
}

func (q *Queue) tryRetrieveNumberConfigurationParameter(paramName string, value any) (int, AppError) {
	var result int

	switch r := value.(type) {
	case int:
		result = r
	case float64:
		if r != float64(int(r)) {
			return 0, NewBadRequestError(
				"model.cc_queue.validate.config.decimal_not_allowed",
				fmt.Sprintf("Parameter '%s' must be a whole integer number, got float '%v'", paramName, r),
			)
		}
		result = int(r)
	case float32:
		if r != float32(int(r)) {
			return 0, NewBadRequestError(
				"model.cc_queue.validate.config.decimal_not_allowed",
				fmt.Sprintf("Parameter '%s' must be a whole integer number, got float '%v'", paramName, r),
			)
		}
		result = int(r)
	case string:
		parsed, err := strconv.Atoi(r)
		if err != nil {
			return 0, NewBadRequestError(
				"model.cc_queue.validate.config.invalid_string_number",
				fmt.Sprintf("Parameter '%s' value '%s' cannot be parsed as an integer", paramName, r),
			)
		}
		result = parsed
	default:
		return 0, NewBadRequestError(
			"model.cc_queue.validate.config.unsupported_type",
			fmt.Sprintf("Parameter '%s' received unsupported data type '%T'. Expected number or numeric string", paramName, r),
		)
	}

	return result, nil
}

func (q *Queue) validateMaxAgentLines() AppError {
	if !q.IsProgressiveOrPredictive() {
		return nil
	}

	maxAgentLinesValue, exists := q.Payload[QueuePayloadMaxAgentLineKey]
	if !exists {
		q.Payload[QueuePayloadMaxAgentLineKey] = QueueDefaultMaxAgentLine
		return nil
	}

	maxAgentLines, err := q.tryRetrieveNumberConfigurationParameter(QueuePayloadMaxAgentLineKey, maxAgentLinesValue)
	if err != nil {
		q.Payload[QueuePayloadMaxAgentLineKey] = QueueDefaultMaxAgentLine
		return nil
	}

	q.Payload[QueuePayloadMaxAgentLineKey] = max(maxAgentLines, QueueDefaultMaxAgentLine)

	return nil
}

func (q *Queue) validateCalendar() AppError {
	if !q.RequireCalendar() {
		return nil
	}

	if q.Calendar.IsEmpty() {
		return NewBadRequestError(
			"model.cc_queue.validate.calendar.required",
			"A calendar is required for outbound or non-inbound queue types",
		)
	}

	return nil
}

// validateEmailAutoRelease checks the offer deadline of an Inbound Email Queue.
func (q *Queue) validateEmailAutoRelease() AppError {
	if q.Type != QueueTypeInboundEmail {
		return nil
	}

	if v, ok := q.Payload[QueuePayloadEmailAutoReleaseSecKey]; ok && v != nil && !isPayloadSeconds(v) {
		return NewBadRequestError("model.queue.valid.email_auto_release_sec",
			"email_auto_release_sec must be an integer from 0 to 2147483647")
	}

	return nil
}

// isPayloadSeconds accepts a JSON number that is a whole value within the SQL integer range.
func isPayloadSeconds(v any) bool {
	var f float64
	switch n := v.(type) {
	case float64:
		f = n
	case float32:
		f = float64(n)
	case int:
		f = float64(n)
	case int32:
		f = float64(n)
	case int64:
		f = float64(n)
	default:
		return false
	}

	return f >= 0 && f <= math.MaxInt32 && f == math.Trunc(f)
}

func (q *Queue) validateAgentRingtone() AppError {
	value, exists := q.Payload[QueuePayloadAgentRingtoneKey]
	if !exists || value == nil {
		return nil
	}

	ringtone, ok := value.(string)
	if ok && ringtone == "" {
		return nil
	}

	if !ok || len(ringtone) > QueueAgentRingtoneMaxLength || !agentRingtonePattern.MatchString(ringtone) {
		return NewBadRequestError(
			"model.cc_queue.validate.payload.agent_ringtone.invalid",
			fmt.Sprintf("Parameter '%s' must be a file name of letters, digits, dots, dashes or underscores, up to %d characters",
				QueuePayloadAgentRingtoneKey, QueueAgentRingtoneMaxLength),
		)
	}

	return nil
}

// validateCommunicationTimeouts checks communication_timeouts and stores it
// normalized: whole numbers, one entry per communication type.
func (q *Queue) validateCommunicationTimeouts() AppError {
	value, exists := q.Payload[QueuePayloadCommunicationTimeoutsKey]
	if !exists || value == nil {
		return nil
	}

	invalid := func(details string) AppError {
		return NewBadRequestError(
			"model.cc_queue.validate.payload.communication_timeouts.invalid",
			fmt.Sprintf("Parameter '%s' must be a list of {\"type_id\": int, \"timeout\": int}: %s",
				QueuePayloadCommunicationTimeoutsKey, details),
		)
	}

	items, ok := value.([]any)
	if !ok {
		return invalid("not a list")
	}

	res := make([]map[string]any, 0, len(items))
	seen := make(map[int]struct{}, len(items))
	for i, item := range items {
		entry, ok := item.(map[string]any)
		if !ok {
			return invalid(fmt.Sprintf("item %d is not an object", i))
		}

		typeId, err := q.tryRetrieveNumberConfigurationParameter(QueuePayloadCommunicationTimeoutsKey+".type_id", entry["type_id"])
		if err != nil || typeId <= 0 {
			return invalid(fmt.Sprintf("item %d: type_id must be a positive integer", i))
		}

		timeout, err := q.tryRetrieveNumberConfigurationParameter(QueuePayloadCommunicationTimeoutsKey+".timeout", entry["timeout"])
		if err != nil || timeout <= 0 || timeout > QueueCommunicationTimeoutMaxSec {
			return invalid(fmt.Sprintf("item %d: timeout must be from 1 to %d seconds", i, QueueCommunicationTimeoutMaxSec))
		}

		if _, dup := seen[typeId]; dup {
			return invalid(fmt.Sprintf("type_id %d is set more than once", typeId))
		}
		seen[typeId] = struct{}{}

		res = append(res, map[string]any{"type_id": typeId, "timeout": timeout})
	}

	q.Payload[QueuePayloadCommunicationTimeoutsKey] = res

	return nil
}

// validateWaitAgentSchemaId checks wait_agent_schema_id and stores it as a whole number.
func (q *Queue) validateWaitAgentSchemaId() AppError {
	value, exists := q.Payload[QueuePayloadWaitAgentSchemaIdKey]
	if !exists || value == nil {
		return nil
	}

	schemaId, err := q.tryRetrieveNumberConfigurationParameter(QueuePayloadWaitAgentSchemaIdKey, value)
	if err != nil || schemaId <= 0 {
		return NewBadRequestError(
			"model.cc_queue.validate.payload.wait_agent_schema_id.invalid",
			fmt.Sprintf("Parameter '%s' must be a positive integer schema id", QueuePayloadWaitAgentSchemaIdKey),
		)
	}

	q.Payload[QueuePayloadWaitAgentSchemaIdKey] = schemaId

	return nil
}

func (q *Queue) validateSequentialCommunications() AppError {
	value, exists := q.Payload[QueuePayloadSequentialCommunicationsKey]
	if !exists || value == nil {
		return nil
	}

	if _, ok := value.(bool); !ok {
		return NewBadRequestError(
			"model.cc_queue.validate.payload.sequential_communications.invalid",
			fmt.Sprintf("Parameter '%s' must be a boolean", QueuePayloadSequentialCommunicationsKey),
		)
	}

	return nil
}

func (q *Queue) DncListId() *int64 {
	if q.DncList != nil {
		return NewInt64(int64(q.DncList.Id))
	}
	return nil
}

func (q *Queue) RingtoneId() *int {
	if q.Ringtone != nil {
		return &q.Ringtone.Id
	}

	return nil
}

func (q *Queue) TeamId() *int64 {
	if q.Team != nil {
		return NewInt64(int64(q.Team.Id))
	}
	return nil
}

func (q *Queue) SchemaId() *int64 {
	if q.Schema != nil {
		return NewInt64(int64(q.Schema.Id))
	}
	return nil
}

func (q *Queue) DoSchemaId() *int64 {
	if q.DoSchema != nil {
		return NewInt64(int64(q.DoSchema.Id))
	}
	return nil
}

func (q *Queue) AfterSchemaId() *int64 {
	if q.AfterSchema != nil {
		return NewInt64(int64(q.AfterSchema.Id))
	}
	return nil
}

func (q *Queue) IsProgressiveOrPredictive() bool {
	return q.Type == QueueTypePredictCall || q.Type == QueueTypeProgressiveCall
}

func (q *Queue) IsInbound() bool {
	switch q.Type {
	case QueueTypeInboundCall, QueueTypeInboundChat, QueueTypeInboundIM:
		return true
	default:
		return false
	}
}

func (q *Queue) RequireCalendar() bool {
	return !q.IsInbound()
}
