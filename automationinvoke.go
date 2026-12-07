// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package courier

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"slices"

	"github.com/trycourier/courier-go/v4/internal/apijson"
	"github.com/trycourier/courier-go/v4/internal/requestconfig"
	"github.com/trycourier/courier-go/v4/option"
	"github.com/trycourier/courier-go/v4/packages/param"
)

// Invoke a stored automation template or an ad hoc automation defined in the
// request.
//
// AutomationInvokeService contains methods and other services that help with
// interacting with the Courier API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewAutomationInvokeService] method instead.
type AutomationInvokeService struct {
	Options []option.RequestOption
}

// NewAutomationInvokeService generates a new service that applies the given
// options to each request. These options are applied after the parent client's
// options (if there is one), and before any request-specific options.
func NewAutomationInvokeService(opts ...option.RequestOption) (r AutomationInvokeService) {
	r = AutomationInvokeService{}
	r.Options = opts
	return
}

// Runs a series of automation steps supplied inline, without a saved template, and
// returns a runId.
func (r *AutomationInvokeService) InvokeAdHoc(ctx context.Context, params AutomationInvokeInvokeAdHocParams, opts ...option.RequestOption) (res *AutomationInvokeResponse, err error) {
	if !param.IsOmitted(params.IdempotencyKey) {
		opts = append(opts, option.WithHeader("Idempotency-Key", fmt.Sprintf("%v", params.IdempotencyKey.Value)))
	}
	if !param.IsOmitted(params.XIdempotencyExpiration) {
		opts = append(opts, option.WithHeader("x-idempotency-expiration", fmt.Sprintf("%v", params.XIdempotencyExpiration.Value)))
	}
	opts = slices.Concat(r.Options, opts)
	path := "automations/invoke"
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, params, &res, opts...)
	return res, err
}

// Starts an automation run from a saved template for one recipient, with optional
// data and profile, and returns a runId.
func (r *AutomationInvokeService) InvokeByTemplate(ctx context.Context, templateID string, params AutomationInvokeInvokeByTemplateParams, opts ...option.RequestOption) (res *AutomationInvokeResponse, err error) {
	if !param.IsOmitted(params.IdempotencyKey) {
		opts = append(opts, option.WithHeader("Idempotency-Key", fmt.Sprintf("%v", params.IdempotencyKey.Value)))
	}
	if !param.IsOmitted(params.XIdempotencyExpiration) {
		opts = append(opts, option.WithHeader("x-idempotency-expiration", fmt.Sprintf("%v", params.XIdempotencyExpiration.Value)))
	}
	opts = slices.Concat(r.Options, opts)
	if templateID == "" {
		err = errors.New("missing required templateId parameter")
		return nil, err
	}
	path := fmt.Sprintf("automations/%s/invoke", templateID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, params, &res, opts...)
	return res, err
}

type AutomationInvokeInvokeAdHocParams struct {
	Automation             AutomationInvokeInvokeAdHocParamsAutomation `json:"automation,omitzero" api:"required"`
	Brand                  param.Opt[string]                           `json:"brand,omitzero"`
	Recipient              param.Opt[string]                           `json:"recipient,omitzero"`
	Template               param.Opt[string]                           `json:"template,omitzero"`
	IdempotencyKey         param.Opt[string]                           `header:"Idempotency-Key,omitzero" json:"-"`
	XIdempotencyExpiration param.Opt[string]                           `header:"x-idempotency-expiration,omitzero" json:"-"`
	Data                   map[string]any                              `json:"data,omitzero"`
	Profile                map[string]any                              `json:"profile,omitzero"`
	paramObj
}

func (r AutomationInvokeInvokeAdHocParams) MarshalJSON() (data []byte, err error) {
	type shadow AutomationInvokeInvokeAdHocParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *AutomationInvokeInvokeAdHocParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The property Steps is required.
type AutomationInvokeInvokeAdHocParamsAutomation struct {
	Steps            []AutomationInvokeInvokeAdHocParamsAutomationStepUnion `json:"steps,omitzero" api:"required"`
	CancelationToken param.Opt[string]                                      `json:"cancelation_token,omitzero"`
	paramObj
}

func (r AutomationInvokeInvokeAdHocParamsAutomation) MarshalJSON() (data []byte, err error) {
	type shadow AutomationInvokeInvokeAdHocParamsAutomation
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *AutomationInvokeInvokeAdHocParamsAutomation) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Only one field can be non-zero.
//
// Use [param.IsOmitted] to confirm if a field is set.
type AutomationInvokeInvokeAdHocParamsAutomationStepUnion struct {
	OfAutomationDelayStep         *AutomationInvokeInvokeAdHocParamsAutomationStepAutomationDelayStep         `json:",omitzero,inline"`
	OfAutomationSendStep          *AutomationInvokeInvokeAdHocParamsAutomationStepAutomationSendStep          `json:",omitzero,inline"`
	OfAutomationSendListStep      *AutomationInvokeInvokeAdHocParamsAutomationStepAutomationSendListStep      `json:",omitzero,inline"`
	OfAutomationUpdateProfileStep *AutomationInvokeInvokeAdHocParamsAutomationStepAutomationUpdateProfileStep `json:",omitzero,inline"`
	OfAutomationCancelStep        *AutomationInvokeInvokeAdHocParamsAutomationStepAutomationCancelStep        `json:",omitzero,inline"`
	OfAutomationFetchDataStep     *AutomationInvokeInvokeAdHocParamsAutomationStepAutomationFetchDataStep     `json:",omitzero,inline"`
	OfAutomationInvokeStep        *AutomationInvokeInvokeAdHocParamsAutomationStepAutomationInvokeStep        `json:",omitzero,inline"`
	paramUnion
}

func (u AutomationInvokeInvokeAdHocParamsAutomationStepUnion) MarshalJSON() ([]byte, error) {
	return param.MarshalUnion(u, u.OfAutomationDelayStep,
		u.OfAutomationSendStep,
		u.OfAutomationSendListStep,
		u.OfAutomationUpdateProfileStep,
		u.OfAutomationCancelStep,
		u.OfAutomationFetchDataStep,
		u.OfAutomationInvokeStep)
}
func (u *AutomationInvokeInvokeAdHocParamsAutomationStepUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, u)
}

func (u *AutomationInvokeInvokeAdHocParamsAutomationStepUnion) asAny() any {
	if !param.IsOmitted(u.OfAutomationDelayStep) {
		return u.OfAutomationDelayStep
	} else if !param.IsOmitted(u.OfAutomationSendStep) {
		return u.OfAutomationSendStep
	} else if !param.IsOmitted(u.OfAutomationSendListStep) {
		return u.OfAutomationSendListStep
	} else if !param.IsOmitted(u.OfAutomationUpdateProfileStep) {
		return u.OfAutomationUpdateProfileStep
	} else if !param.IsOmitted(u.OfAutomationCancelStep) {
		return u.OfAutomationCancelStep
	} else if !param.IsOmitted(u.OfAutomationFetchDataStep) {
		return u.OfAutomationFetchDataStep
	} else if !param.IsOmitted(u.OfAutomationInvokeStep) {
		return u.OfAutomationInvokeStep
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u AutomationInvokeInvokeAdHocParamsAutomationStepUnion) GetDuration() *string {
	if vt := u.OfAutomationDelayStep; vt != nil && vt.Duration.Valid() {
		return &vt.Duration.Value
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u AutomationInvokeInvokeAdHocParamsAutomationStepUnion) GetUntil() *string {
	if vt := u.OfAutomationDelayStep; vt != nil && vt.Until.Valid() {
		return &vt.Until.Value
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u AutomationInvokeInvokeAdHocParamsAutomationStepUnion) GetRecipient() *string {
	if vt := u.OfAutomationSendStep; vt != nil && vt.Recipient.Valid() {
		return &vt.Recipient.Value
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u AutomationInvokeInvokeAdHocParamsAutomationStepUnion) GetList() *string {
	if vt := u.OfAutomationSendListStep; vt != nil {
		return &vt.List
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u AutomationInvokeInvokeAdHocParamsAutomationStepUnion) GetDataSource() *AutomationInvokeInvokeAdHocParamsAutomationStepAutomationSendListStepDataSource {
	if vt := u.OfAutomationSendListStep; vt != nil {
		return &vt.DataSource
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u AutomationInvokeInvokeAdHocParamsAutomationStepUnion) GetSkipCondition() *string {
	if vt := u.OfAutomationSendListStep; vt != nil && vt.SkipCondition.Valid() {
		return &vt.SkipCondition.Value
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u AutomationInvokeInvokeAdHocParamsAutomationStepUnion) GetMerge() *string {
	if vt := u.OfAutomationUpdateProfileStep; vt != nil {
		return &vt.Merge
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u AutomationInvokeInvokeAdHocParamsAutomationStepUnion) GetRecipientID() *string {
	if vt := u.OfAutomationUpdateProfileStep; vt != nil && vt.RecipientID.Valid() {
		return &vt.RecipientID.Value
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u AutomationInvokeInvokeAdHocParamsAutomationStepUnion) GetCancelationToken() *string {
	if vt := u.OfAutomationCancelStep; vt != nil {
		return &vt.CancelationToken
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u AutomationInvokeInvokeAdHocParamsAutomationStepUnion) GetWebhook() *AutomationInvokeInvokeAdHocParamsAutomationStepAutomationFetchDataStepWebhook {
	if vt := u.OfAutomationFetchDataStep; vt != nil {
		return &vt.Webhook
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u AutomationInvokeInvokeAdHocParamsAutomationStepUnion) GetMergeStrategy() *string {
	if vt := u.OfAutomationFetchDataStep; vt != nil {
		return &vt.MergeStrategy
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u AutomationInvokeInvokeAdHocParamsAutomationStepUnion) GetAction() *string {
	if vt := u.OfAutomationDelayStep; vt != nil {
		return (*string)(&vt.Action)
	} else if vt := u.OfAutomationSendStep; vt != nil {
		return (*string)(&vt.Action)
	} else if vt := u.OfAutomationSendListStep; vt != nil {
		return (*string)(&vt.Action)
	} else if vt := u.OfAutomationUpdateProfileStep; vt != nil {
		return (*string)(&vt.Action)
	} else if vt := u.OfAutomationCancelStep; vt != nil {
		return (*string)(&vt.Action)
	} else if vt := u.OfAutomationFetchDataStep; vt != nil {
		return (*string)(&vt.Action)
	} else if vt := u.OfAutomationInvokeStep; vt != nil {
		return (*string)(&vt.Action)
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u AutomationInvokeInvokeAdHocParamsAutomationStepUnion) GetIf() *string {
	if vt := u.OfAutomationDelayStep; vt != nil && vt.If.Valid() {
		return &vt.If.Value
	} else if vt := u.OfAutomationSendStep; vt != nil && vt.If.Valid() {
		return &vt.If.Value
	} else if vt := u.OfAutomationSendListStep; vt != nil && vt.If.Valid() {
		return &vt.If.Value
	} else if vt := u.OfAutomationUpdateProfileStep; vt != nil && vt.If.Valid() {
		return &vt.If.Value
	} else if vt := u.OfAutomationCancelStep; vt != nil && vt.If.Valid() {
		return &vt.If.Value
	} else if vt := u.OfAutomationFetchDataStep; vt != nil && vt.If.Valid() {
		return &vt.If.Value
	} else if vt := u.OfAutomationInvokeStep; vt != nil && vt.If.Valid() {
		return &vt.If.Value
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u AutomationInvokeInvokeAdHocParamsAutomationStepUnion) GetRef() *string {
	if vt := u.OfAutomationDelayStep; vt != nil && vt.Ref.Valid() {
		return &vt.Ref.Value
	} else if vt := u.OfAutomationSendStep; vt != nil && vt.Ref.Valid() {
		return &vt.Ref.Value
	} else if vt := u.OfAutomationSendListStep; vt != nil && vt.Ref.Valid() {
		return &vt.Ref.Value
	} else if vt := u.OfAutomationUpdateProfileStep; vt != nil && vt.Ref.Valid() {
		return &vt.Ref.Value
	} else if vt := u.OfAutomationCancelStep; vt != nil && vt.Ref.Valid() {
		return &vt.Ref.Value
	} else if vt := u.OfAutomationFetchDataStep; vt != nil && vt.Ref.Valid() {
		return &vt.Ref.Value
	} else if vt := u.OfAutomationInvokeStep; vt != nil && vt.Ref.Valid() {
		return &vt.Ref.Value
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u AutomationInvokeInvokeAdHocParamsAutomationStepUnion) GetBrand() *string {
	if vt := u.OfAutomationSendStep; vt != nil && vt.Brand.Valid() {
		return &vt.Brand.Value
	} else if vt := u.OfAutomationSendListStep; vt != nil && vt.Brand.Valid() {
		return &vt.Brand.Value
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u AutomationInvokeInvokeAdHocParamsAutomationStepUnion) GetIdempotencyExpiry() *string {
	if vt := u.OfAutomationSendStep; vt != nil && vt.IdempotencyExpiry.Valid() {
		return &vt.IdempotencyExpiry.Value
	} else if vt := u.OfAutomationSendListStep; vt != nil && vt.IdempotencyExpiry.Valid() {
		return &vt.IdempotencyExpiry.Value
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u AutomationInvokeInvokeAdHocParamsAutomationStepUnion) GetIdempotencyKey() *string {
	if vt := u.OfAutomationSendStep; vt != nil && vt.IdempotencyKey.Valid() {
		return &vt.IdempotencyKey.Value
	} else if vt := u.OfAutomationSendListStep; vt != nil && vt.IdempotencyKey.Valid() {
		return &vt.IdempotencyKey.Value
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u AutomationInvokeInvokeAdHocParamsAutomationStepUnion) GetTemplate() *string {
	if vt := u.OfAutomationSendStep; vt != nil && vt.Template.Valid() {
		return &vt.Template.Value
	} else if vt := u.OfAutomationSendListStep; vt != nil && vt.Template.Valid() {
		return &vt.Template.Value
	} else if vt := u.OfAutomationInvokeStep; vt != nil {
		return (*string)(&vt.Template)
	}
	return nil
}

// Returns a pointer to the underlying variant's Data property, if present.
func (u AutomationInvokeInvokeAdHocParamsAutomationStepUnion) GetData() map[string]any {
	if vt := u.OfAutomationSendStep; vt != nil {
		return vt.Data
	} else if vt := u.OfAutomationSendListStep; vt != nil {
		return vt.Data
	}
	return nil
}

// Returns a pointer to the underlying variant's Override property, if present.
func (u AutomationInvokeInvokeAdHocParamsAutomationStepUnion) GetOverride() map[string]any {
	if vt := u.OfAutomationSendStep; vt != nil {
		return vt.Override
	} else if vt := u.OfAutomationSendListStep; vt != nil {
		return vt.Override
	}
	return nil
}

// Returns a pointer to the underlying variant's Profile property, if present.
func (u AutomationInvokeInvokeAdHocParamsAutomationStepUnion) GetProfile() map[string]any {
	if vt := u.OfAutomationSendStep; vt != nil {
		return vt.Profile
	} else if vt := u.OfAutomationUpdateProfileStep; vt != nil {
		return vt.Profile
	}
	return nil
}

// The property Action is required.
type AutomationInvokeInvokeAdHocParamsAutomationStepAutomationDelayStep struct {
	// Any of "delay".
	Action   string            `json:"action,omitzero" api:"required"`
	Duration param.Opt[string] `json:"duration,omitzero"`
	// A boolean expression that decides whether the step runs. It can read the data of
	// earlier steps through their `ref`. Leave it out to always run the step.
	If param.Opt[string] `json:"if,omitzero"`
	// A name for this step, so later steps can read its data.
	Ref   param.Opt[string] `json:"ref,omitzero"`
	Until param.Opt[string] `json:"until,omitzero"`
	paramObj
}

func (r AutomationInvokeInvokeAdHocParamsAutomationStepAutomationDelayStep) MarshalJSON() (data []byte, err error) {
	type shadow AutomationInvokeInvokeAdHocParamsAutomationStepAutomationDelayStep
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *AutomationInvokeInvokeAdHocParamsAutomationStepAutomationDelayStep) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[AutomationInvokeInvokeAdHocParamsAutomationStepAutomationDelayStep](
		"action", "delay",
	)
}

// The property Action is required.
type AutomationInvokeInvokeAdHocParamsAutomationStepAutomationSendStep struct {
	// Any of "send".
	Action string            `json:"action,omitzero" api:"required"`
	Brand  param.Opt[string] `json:"brand,omitzero"`
	// When the step's idempotency key expires, as a Unix epoch timestamp in seconds or
	// an ISO 8601 date string.
	IdempotencyExpiry param.Opt[string] `json:"idempotency_expiry,omitzero"`
	// An idempotency key for the send this step makes, so the step sends at most once
	// for the key.
	IdempotencyKey param.Opt[string] `json:"idempotency_key,omitzero"`
	// A boolean expression that decides whether the step runs. It can read the data of
	// earlier steps through their `ref`. Leave it out to always run the step.
	If        param.Opt[string] `json:"if,omitzero"`
	Recipient param.Opt[string] `json:"recipient,omitzero"`
	// A name for this step, so later steps can read its data.
	Ref      param.Opt[string] `json:"ref,omitzero"`
	Template param.Opt[string] `json:"template,omitzero"`
	Data     map[string]any    `json:"data,omitzero"`
	// An object merged into the request Courier sends to the provider, to override
	// properties or to use provider features Courier doesn't support natively.
	Override map[string]any `json:"override,omitzero"`
	Profile  map[string]any `json:"profile,omitzero"`
	paramObj
}

func (r AutomationInvokeInvokeAdHocParamsAutomationStepAutomationSendStep) MarshalJSON() (data []byte, err error) {
	type shadow AutomationInvokeInvokeAdHocParamsAutomationStepAutomationSendStep
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *AutomationInvokeInvokeAdHocParamsAutomationStepAutomationSendStep) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[AutomationInvokeInvokeAdHocParamsAutomationStepAutomationSendStep](
		"action", "send",
	)
}

// The properties Action, List are required.
type AutomationInvokeInvokeAdHocParamsAutomationStepAutomationSendListStep struct {
	// Any of "send-list".
	Action string            `json:"action,omitzero" api:"required"`
	List   string            `json:"list" api:"required"`
	Brand  param.Opt[string] `json:"brand,omitzero"`
	// When the step's idempotency key expires, as a Unix epoch timestamp in seconds or
	// an ISO 8601 date string.
	IdempotencyExpiry param.Opt[string] `json:"idempotency_expiry,omitzero"`
	// An idempotency key for the send this step makes, so the step sends at most once
	// for the key.
	IdempotencyKey param.Opt[string] `json:"idempotency_key,omitzero"`
	// A boolean expression that decides whether the step runs. It can read the data of
	// earlier steps through their `ref`. Leave it out to always run the step.
	If param.Opt[string] `json:"if,omitzero"`
	// A name for this step, so later steps can read its data.
	Ref param.Opt[string] `json:"ref,omitzero"`
	// A boolean expression that skips the send when it is true.
	SkipCondition param.Opt[string] `json:"skip_condition,omitzero"`
	// The notification template to send to each subscriber. Leave it out to use the
	// `template` set on the automation invoke request.
	Template param.Opt[string] `json:"template,omitzero"`
	Data     map[string]any    `json:"data,omitzero"`
	// Fetches data from a webhook for each subscriber before the send.
	DataSource AutomationInvokeInvokeAdHocParamsAutomationStepAutomationSendListStepDataSource `json:"data_source,omitzero"`
	// An object merged into the request Courier sends to the provider, to override
	// properties or to use provider features Courier doesn't support natively.
	Override map[string]any `json:"override,omitzero"`
	paramObj
}

func (r AutomationInvokeInvokeAdHocParamsAutomationStepAutomationSendListStep) MarshalJSON() (data []byte, err error) {
	type shadow AutomationInvokeInvokeAdHocParamsAutomationStepAutomationSendListStep
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *AutomationInvokeInvokeAdHocParamsAutomationStepAutomationSendListStep) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[AutomationInvokeInvokeAdHocParamsAutomationStepAutomationSendListStep](
		"action", "send-list",
	)
}

// Fetches data from a webhook for each subscriber before the send.
//
// The properties MergeStrategy, Webhook are required.
type AutomationInvokeInvokeAdHocParamsAutomationStepAutomationSendListStepDataSource struct {
	// Any of "replace", "overwrite", "soft-merge", "none".
	MergeStrategy string                                                                                 `json:"merge_strategy,omitzero" api:"required"`
	Webhook       AutomationInvokeInvokeAdHocParamsAutomationStepAutomationSendListStepDataSourceWebhook `json:"webhook,omitzero" api:"required"`
	paramObj
}

func (r AutomationInvokeInvokeAdHocParamsAutomationStepAutomationSendListStepDataSource) MarshalJSON() (data []byte, err error) {
	type shadow AutomationInvokeInvokeAdHocParamsAutomationStepAutomationSendListStepDataSource
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *AutomationInvokeInvokeAdHocParamsAutomationStepAutomationSendListStepDataSource) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[AutomationInvokeInvokeAdHocParamsAutomationStepAutomationSendListStepDataSource](
		"merge_strategy", "replace", "overwrite", "soft-merge", "none",
	)
}

// The properties Method, URL are required.
type AutomationInvokeInvokeAdHocParamsAutomationStepAutomationSendListStepDataSourceWebhook struct {
	// Any of "GET", "POST", "PUT", "PATCH", "DELETE".
	Method  string            `json:"method,omitzero" api:"required"`
	URL     string            `json:"url" api:"required"`
	Body    param.Opt[string] `json:"body,omitzero"`
	Headers map[string]string `json:"headers,omitzero"`
	paramObj
}

func (r AutomationInvokeInvokeAdHocParamsAutomationStepAutomationSendListStepDataSourceWebhook) MarshalJSON() (data []byte, err error) {
	type shadow AutomationInvokeInvokeAdHocParamsAutomationStepAutomationSendListStepDataSourceWebhook
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *AutomationInvokeInvokeAdHocParamsAutomationStepAutomationSendListStepDataSourceWebhook) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[AutomationInvokeInvokeAdHocParamsAutomationStepAutomationSendListStepDataSourceWebhook](
		"method", "GET", "POST", "PUT", "PATCH", "DELETE",
	)
}

// The properties Action, Profile are required.
type AutomationInvokeInvokeAdHocParamsAutomationStepAutomationUpdateProfileStep struct {
	// Any of "update-profile".
	Action  string         `json:"action,omitzero" api:"required"`
	Profile map[string]any `json:"profile,omitzero" api:"required"`
	// A boolean expression that decides whether the step runs. It can read the data of
	// earlier steps through their `ref`. Leave it out to always run the step.
	If          param.Opt[string] `json:"if,omitzero"`
	RecipientID param.Opt[string] `json:"recipient_id,omitzero"`
	// A name for this step, so later steps can read its data.
	Ref param.Opt[string] `json:"ref,omitzero"`
	// Any of "none", "overwrite", "soft-merge", "replace".
	Merge string `json:"merge,omitzero"`
	paramObj
}

func (r AutomationInvokeInvokeAdHocParamsAutomationStepAutomationUpdateProfileStep) MarshalJSON() (data []byte, err error) {
	type shadow AutomationInvokeInvokeAdHocParamsAutomationStepAutomationUpdateProfileStep
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *AutomationInvokeInvokeAdHocParamsAutomationStepAutomationUpdateProfileStep) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[AutomationInvokeInvokeAdHocParamsAutomationStepAutomationUpdateProfileStep](
		"action", "update-profile",
	)
	apijson.RegisterFieldValidator[AutomationInvokeInvokeAdHocParamsAutomationStepAutomationUpdateProfileStep](
		"merge", "none", "overwrite", "soft-merge", "replace",
	)
}

// The properties Action, CancelationToken are required.
type AutomationInvokeInvokeAdHocParamsAutomationStepAutomationCancelStep struct {
	// Any of "cancel".
	Action           string `json:"action,omitzero" api:"required"`
	CancelationToken string `json:"cancelation_token" api:"required"`
	// A boolean expression that decides whether the step runs. It can read the data of
	// earlier steps through their `ref`. Leave it out to always run the step.
	If param.Opt[string] `json:"if,omitzero"`
	// A name for this step, so later steps can read its data.
	Ref param.Opt[string] `json:"ref,omitzero"`
	paramObj
}

func (r AutomationInvokeInvokeAdHocParamsAutomationStepAutomationCancelStep) MarshalJSON() (data []byte, err error) {
	type shadow AutomationInvokeInvokeAdHocParamsAutomationStepAutomationCancelStep
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *AutomationInvokeInvokeAdHocParamsAutomationStepAutomationCancelStep) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[AutomationInvokeInvokeAdHocParamsAutomationStepAutomationCancelStep](
		"action", "cancel",
	)
}

// The properties Action, Webhook are required.
type AutomationInvokeInvokeAdHocParamsAutomationStepAutomationFetchDataStep struct {
	// Any of "fetch-data".
	Action  string                                                                        `json:"action,omitzero" api:"required"`
	Webhook AutomationInvokeInvokeAdHocParamsAutomationStepAutomationFetchDataStepWebhook `json:"webhook,omitzero" api:"required"`
	// A boolean expression that decides whether the step runs. It can read the data of
	// earlier steps through their `ref`. Leave it out to always run the step.
	If param.Opt[string] `json:"if,omitzero"`
	// A name for this step, so later steps can read its data.
	Ref param.Opt[string] `json:"ref,omitzero"`
	// Any of "replace", "overwrite", "soft-merge".
	MergeStrategy string `json:"merge_strategy,omitzero"`
	paramObj
}

func (r AutomationInvokeInvokeAdHocParamsAutomationStepAutomationFetchDataStep) MarshalJSON() (data []byte, err error) {
	type shadow AutomationInvokeInvokeAdHocParamsAutomationStepAutomationFetchDataStep
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *AutomationInvokeInvokeAdHocParamsAutomationStepAutomationFetchDataStep) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[AutomationInvokeInvokeAdHocParamsAutomationStepAutomationFetchDataStep](
		"action", "fetch-data",
	)
	apijson.RegisterFieldValidator[AutomationInvokeInvokeAdHocParamsAutomationStepAutomationFetchDataStep](
		"merge_strategy", "replace", "overwrite", "soft-merge",
	)
}

// The properties Method, URL are required.
type AutomationInvokeInvokeAdHocParamsAutomationStepAutomationFetchDataStepWebhook struct {
	// Any of "GET", "POST", "PUT", "PATCH", "DELETE".
	Method  string            `json:"method,omitzero" api:"required"`
	URL     string            `json:"url" api:"required"`
	Body    param.Opt[string] `json:"body,omitzero"`
	Headers map[string]string `json:"headers,omitzero"`
	paramObj
}

func (r AutomationInvokeInvokeAdHocParamsAutomationStepAutomationFetchDataStepWebhook) MarshalJSON() (data []byte, err error) {
	type shadow AutomationInvokeInvokeAdHocParamsAutomationStepAutomationFetchDataStepWebhook
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *AutomationInvokeInvokeAdHocParamsAutomationStepAutomationFetchDataStepWebhook) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[AutomationInvokeInvokeAdHocParamsAutomationStepAutomationFetchDataStepWebhook](
		"method", "GET", "POST", "PUT", "PATCH", "DELETE",
	)
}

// The properties Action, Template are required.
type AutomationInvokeInvokeAdHocParamsAutomationStepAutomationInvokeStep struct {
	// Any of "invoke".
	Action   string `json:"action,omitzero" api:"required"`
	Template string `json:"template" api:"required"`
	// A boolean expression that decides whether the step runs. It can read the data of
	// earlier steps through their `ref`. Leave it out to always run the step.
	If param.Opt[string] `json:"if,omitzero"`
	// A name for this step, so later steps can read its data.
	Ref param.Opt[string] `json:"ref,omitzero"`
	paramObj
}

func (r AutomationInvokeInvokeAdHocParamsAutomationStepAutomationInvokeStep) MarshalJSON() (data []byte, err error) {
	type shadow AutomationInvokeInvokeAdHocParamsAutomationStepAutomationInvokeStep
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *AutomationInvokeInvokeAdHocParamsAutomationStepAutomationInvokeStep) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[AutomationInvokeInvokeAdHocParamsAutomationStepAutomationInvokeStep](
		"action", "invoke",
	)
}

type AutomationInvokeInvokeByTemplateParams struct {
	Recipient              param.Opt[string] `json:"recipient,omitzero" api:"required"`
	Brand                  param.Opt[string] `json:"brand,omitzero"`
	Template               param.Opt[string] `json:"template,omitzero"`
	IdempotencyKey         param.Opt[string] `header:"Idempotency-Key,omitzero" json:"-"`
	XIdempotencyExpiration param.Opt[string] `header:"x-idempotency-expiration,omitzero" json:"-"`
	Data                   map[string]any    `json:"data,omitzero"`
	Profile                map[string]any    `json:"profile,omitzero"`
	paramObj
}

func (r AutomationInvokeInvokeByTemplateParams) MarshalJSON() (data []byte, err error) {
	type shadow AutomationInvokeInvokeByTemplateParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *AutomationInvokeInvokeByTemplateParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}
