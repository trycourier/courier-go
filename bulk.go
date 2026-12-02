// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package courier

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"slices"

	"github.com/trycourier/courier-go/v4/internal/apijson"
	"github.com/trycourier/courier-go/v4/internal/apiquery"
	"github.com/trycourier/courier-go/v4/internal/requestconfig"
	"github.com/trycourier/courier-go/v4/option"
	"github.com/trycourier/courier-go/v4/packages/param"
	"github.com/trycourier/courier-go/v4/packages/respjson"
	"github.com/trycourier/courier-go/v4/shared"
)

// BulkService contains methods and other services that help with interacting with
// the Courier API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewBulkService] method instead.
type BulkService struct {
	Options []option.RequestOption
}

// NewBulkService generates a new service that applies the given options to each
// request. These options are applied after the parent client's options (if there
// is one), and before any request-specific options.
func NewBulkService(opts ...option.RequestOption) (r BulkService) {
	r = BulkService{}
	r.Options = opts
	return
}

// Ingest user data into a Bulk Job.
//
// **Important**: For email-based bulk jobs, each user must include `profile.email`
// for provider routing to work correctly. The `to.email` field is not sufficient
// for email provider routing.
func (r *BulkService) AddUsers(ctx context.Context, jobID string, body BulkAddUsersParams, opts ...option.RequestOption) (err error) {
	opts = slices.Concat(r.Options, opts)
	opts = append([]option.RequestOption{option.WithHeader("Accept", "*/*")}, opts...)
	if jobID == "" {
		err = errors.New("missing required job_id parameter")
		return err
	}
	path := fmt.Sprintf("bulk/%s", jobID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, nil, opts...)
	return err
}

// Creates a bulk job that sends one message to many users.
// `{"message": {"event": "..."}}` sends the template an event maps to, to each
// user's `recipient`. To send a send-style message to each user's `to` instead,
// add `message.message` with a `template` or `content`: the job then ignores
// `message.event`, which is still required. Add users with `POST /bulk/{job_id}`,
// then start the job with `POST /bulk/{job_id}/run`.
func (r *BulkService) NewJob(ctx context.Context, body BulkNewJobParams, opts ...option.RequestOption) (res *BulkNewJobResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	path := "bulk"
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
	return res, err
}

// Returns the users ingested into a bulk job with paging, each carrying the status
// Courier recorded for it and the id of the message it produced.
func (r *BulkService) ListUsers(ctx context.Context, jobID string, query BulkListUsersParams, opts ...option.RequestOption) (res *BulkListUsersResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if jobID == "" {
		err = errors.New("missing required job_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("bulk/%s/users", jobID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, query, &res, opts...)
	return res, err
}

// Returns a bulk job's message definition, its status — CREATED, PROCESSING,
// COMPLETED, or ERROR — and running counts of users received, messages enqueued,
// and failures. Poll it to follow a job through to completion.
func (r *BulkService) GetJob(ctx context.Context, jobID string, opts ...option.RequestOption) (res *BulkGetJobResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if jobID == "" {
		err = errors.New("missing required job_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("bulk/%s", jobID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, nil, &res, opts...)
	return res, err
}

// Starts processing a bulk job, sending to every user ingested into it. Returns
// 202 Accepted at once. The job runs asynchronously, so poll the job to watch its
// status and counts.
func (r *BulkService) RunJob(ctx context.Context, jobID string, opts ...option.RequestOption) (err error) {
	opts = slices.Concat(r.Options, opts)
	opts = append([]option.RequestOption{option.WithHeader("Accept", "*/*")}, opts...)
	if jobID == "" {
		err = errors.New("missing required job_id parameter")
		return err
	}
	path := fmt.Sprintf("bulk/%s/run", jobID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, nil, nil, opts...)
	return err
}

// The message every user in the job gets. By default the job sends the template
// that `event` maps to, to each user's `recipient`. Set `message` instead to send
// a send-style message (a `template` or `content`) to each user's `to`. `event` is
// still required then, but ignored.
type InboundBulkMessage struct {
	// An event ID mapped to a template (for example `welcome-email`), or a template
	// ID. Ignored when `message` is set.
	Event string `json:"event" api:"required"`
	Brand string `json:"brand" api:"nullable"`
	// Ignored. To send Elemental content, put it in `message.content` instead of
	// setting `event`.
	//
	// Deprecated: deprecated
	Content InboundBulkMessageContentUnion `json:"content" api:"nullable"`
	Data    map[string]any                 `json:"data" api:"nullable"`
	Locale  map[string]map[string]any      `json:"locale" api:"nullable"`
	// A send-style message to send to each user's `to`. When set, the job sends this
	// and ignores `event`.
	Message  InboundBulkMessageMessage `json:"message"`
	Override map[string]any            `json:"override" api:"nullable"`
	// Ignored. To send a template, put it in `message.template` instead of setting
	// `event`.
	//
	// Deprecated: deprecated
	Template string `json:"template" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Event       respjson.Field
		Brand       respjson.Field
		Content     respjson.Field
		Data        respjson.Field
		Locale      respjson.Field
		Message     respjson.Field
		Override    respjson.Field
		Template    respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r InboundBulkMessage) RawJSON() string { return r.JSON.raw }
func (r *InboundBulkMessage) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this InboundBulkMessage to a InboundBulkMessageParam.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// InboundBulkMessageParam.Overrides()
func (r InboundBulkMessage) ToParam() InboundBulkMessageParam {
	return param.Override[InboundBulkMessageParam](json.RawMessage(r.RawJSON()))
}

// InboundBulkMessageContentUnion contains all possible properties and values from
// [shared.ElementalContentSugar], [shared.ElementalContent].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
type InboundBulkMessageContentUnion struct {
	// This field is from variant [shared.ElementalContentSugar].
	Body string `json:"body"`
	// This field is from variant [shared.ElementalContentSugar].
	Title string `json:"title"`
	// This field is from variant [shared.ElementalContent].
	Elements []shared.ElementalNodeUnion `json:"elements"`
	// This field is from variant [shared.ElementalContent].
	Version string `json:"version"`
	// This field is from variant [shared.ElementalContent].
	Scope shared.ElementalContentScope `json:"scope"`
	JSON  struct {
		Body     respjson.Field
		Title    respjson.Field
		Elements respjson.Field
		Version  respjson.Field
		Scope    respjson.Field
		raw      string
	} `json:"-"`
}

func (u InboundBulkMessageContentUnion) AsElementalContentSugar() (v shared.ElementalContentSugar) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u InboundBulkMessageContentUnion) AsElementalContent() (v shared.ElementalContent) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u InboundBulkMessageContentUnion) RawJSON() string { return u.JSON.raw }

func (r *InboundBulkMessageContentUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// A send-style message to send to each user's `to`. When set, the job sends this
// and ignores `event`.
type InboundBulkMessageMessage struct {
	BrandID  string                 `json:"brand_id"`
	Channels shared.MessageChannels `json:"channels"`
	// Elemental content to send instead of a template.
	Content InboundBulkMessageMessageContentUnion `json:"content"`
	// Data for every user, merged with each user's own `data`.
	Data      map[string]any                    `json:"data"`
	Metadata  InboundBulkMessageMessageMetadata `json:"metadata"`
	Providers shared.MessageProviders           `json:"providers"`
	Routing   shared.MessageRouting             `json:"routing"`
	// Template ID or alias to send.
	Template string `json:"template"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		BrandID     respjson.Field
		Channels    respjson.Field
		Content     respjson.Field
		Data        respjson.Field
		Metadata    respjson.Field
		Providers   respjson.Field
		Routing     respjson.Field
		Template    respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r InboundBulkMessageMessage) RawJSON() string { return r.JSON.raw }
func (r *InboundBulkMessageMessage) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// InboundBulkMessageMessageContentUnion contains all possible properties and
// values from [shared.ElementalContentSugar], [shared.ElementalContent].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
type InboundBulkMessageMessageContentUnion struct {
	// This field is from variant [shared.ElementalContentSugar].
	Body string `json:"body"`
	// This field is from variant [shared.ElementalContentSugar].
	Title string `json:"title"`
	// This field is from variant [shared.ElementalContent].
	Elements []shared.ElementalNodeUnion `json:"elements"`
	// This field is from variant [shared.ElementalContent].
	Version string `json:"version"`
	// This field is from variant [shared.ElementalContent].
	Scope shared.ElementalContentScope `json:"scope"`
	JSON  struct {
		Body     respjson.Field
		Title    respjson.Field
		Elements respjson.Field
		Version  respjson.Field
		Scope    respjson.Field
		raw      string
	} `json:"-"`
}

func (u InboundBulkMessageMessageContentUnion) AsElementalContentSugar() (v shared.ElementalContentSugar) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u InboundBulkMessageMessageContentUnion) AsElementalContent() (v shared.ElementalContent) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u InboundBulkMessageMessageContentUnion) RawJSON() string { return u.JSON.raw }

func (r *InboundBulkMessageMessageContentUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type InboundBulkMessageMessageMetadata struct {
	Event   string     `json:"event" api:"nullable"`
	Tags    []string   `json:"tags" api:"nullable"`
	TraceID string     `json:"trace_id" api:"nullable"`
	Utm     shared.Utm `json:"utm" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Event       respjson.Field
		Tags        respjson.Field
		TraceID     respjson.Field
		Utm         respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r InboundBulkMessageMessageMetadata) RawJSON() string { return r.JSON.raw }
func (r *InboundBulkMessageMessageMetadata) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The message every user in the job gets. By default the job sends the template
// that `event` maps to, to each user's `recipient`. Set `message` instead to send
// a send-style message (a `template` or `content`) to each user's `to`. `event` is
// still required then, but ignored.
//
// The property Event is required.
type InboundBulkMessageParam struct {
	// An event ID mapped to a template (for example `welcome-email`), or a template
	// ID. Ignored when `message` is set.
	Event string            `json:"event" api:"required"`
	Brand param.Opt[string] `json:"brand,omitzero"`
	// Ignored. To send a template, put it in `message.template` instead of setting
	// `event`.
	//
	// Deprecated: deprecated
	Template param.Opt[string] `json:"template,omitzero"`
	// Ignored. To send Elemental content, put it in `message.content` instead of
	// setting `event`.
	//
	// Deprecated: deprecated
	Content  InboundBulkMessageContentUnionParam `json:"content,omitzero"`
	Data     map[string]any                      `json:"data,omitzero"`
	Locale   map[string]map[string]any           `json:"locale,omitzero"`
	Override map[string]any                      `json:"override,omitzero"`
	// A send-style message to send to each user's `to`. When set, the job sends this
	// and ignores `event`.
	Message InboundBulkMessageMessageParam `json:"message,omitzero"`
	paramObj
}

func (r InboundBulkMessageParam) MarshalJSON() (data []byte, err error) {
	type shadow InboundBulkMessageParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *InboundBulkMessageParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Only one field can be non-zero.
//
// Use [param.IsOmitted] to confirm if a field is set.
type InboundBulkMessageContentUnionParam struct {
	OfElementalContentSugar *shared.ElementalContentSugarParam `json:",omitzero,inline"`
	OfElementalContent      *shared.ElementalContentParam      `json:",omitzero,inline"`
	paramUnion
}

func (u InboundBulkMessageContentUnionParam) MarshalJSON() ([]byte, error) {
	return param.MarshalUnion(u, u.OfElementalContentSugar, u.OfElementalContent)
}
func (u *InboundBulkMessageContentUnionParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, u)
}

func (u *InboundBulkMessageContentUnionParam) asAny() any {
	if !param.IsOmitted(u.OfElementalContentSugar) {
		return u.OfElementalContentSugar
	} else if !param.IsOmitted(u.OfElementalContent) {
		return u.OfElementalContent
	}
	return nil
}

// A send-style message to send to each user's `to`. When set, the job sends this
// and ignores `event`.
type InboundBulkMessageMessageParam struct {
	BrandID param.Opt[string] `json:"brand_id,omitzero"`
	// Template ID or alias to send.
	Template param.Opt[string]           `json:"template,omitzero"`
	Channels shared.MessageChannelsParam `json:"channels,omitzero"`
	// Elemental content to send instead of a template.
	Content InboundBulkMessageMessageContentUnionParam `json:"content,omitzero"`
	// Data for every user, merged with each user's own `data`.
	Data      map[string]any                         `json:"data,omitzero"`
	Metadata  InboundBulkMessageMessageMetadataParam `json:"metadata,omitzero"`
	Providers shared.MessageProvidersParam           `json:"providers,omitzero"`
	Routing   shared.MessageRoutingParam             `json:"routing,omitzero"`
	paramObj
}

func (r InboundBulkMessageMessageParam) MarshalJSON() (data []byte, err error) {
	type shadow InboundBulkMessageMessageParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *InboundBulkMessageMessageParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Only one field can be non-zero.
//
// Use [param.IsOmitted] to confirm if a field is set.
type InboundBulkMessageMessageContentUnionParam struct {
	OfElementalContentSugar *shared.ElementalContentSugarParam `json:",omitzero,inline"`
	OfElementalContent      *shared.ElementalContentParam      `json:",omitzero,inline"`
	paramUnion
}

func (u InboundBulkMessageMessageContentUnionParam) MarshalJSON() ([]byte, error) {
	return param.MarshalUnion(u, u.OfElementalContentSugar, u.OfElementalContent)
}
func (u *InboundBulkMessageMessageContentUnionParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, u)
}

func (u *InboundBulkMessageMessageContentUnionParam) asAny() any {
	if !param.IsOmitted(u.OfElementalContentSugar) {
		return u.OfElementalContentSugar
	} else if !param.IsOmitted(u.OfElementalContent) {
		return u.OfElementalContent
	}
	return nil
}

type InboundBulkMessageMessageMetadataParam struct {
	Event   param.Opt[string] `json:"event,omitzero"`
	TraceID param.Opt[string] `json:"trace_id,omitzero"`
	Tags    []string          `json:"tags,omitzero"`
	Utm     shared.UtmParam   `json:"utm,omitzero"`
	paramObj
}

func (r InboundBulkMessageMessageMetadataParam) MarshalJSON() (data []byte, err error) {
	type shadow InboundBulkMessageMessageMetadataParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *InboundBulkMessageMessageMetadataParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type InboundBulkMessageUser struct {
	// User-specific data that will be merged with message.data
	Data        any                         `json:"data"`
	Preferences shared.RecipientPreferences `json:"preferences" api:"nullable"`
	// User profile information. For email-based bulk jobs, `profile.email` is required
	// for provider routing to determine if the message can be delivered. The email
	// address should be provided here rather than in `to.email`.
	Profile map[string]any `json:"profile" api:"nullable"`
	// The user's ID. With `message.event`, this is who the message goes to. With
	// `message.message`, the message goes to `to`.
	Recipient string `json:"recipient" api:"nullable"`
	// Who the message goes to with `message.message`. For email routing, put the
	// address in `profile.email`, not `to.email`.
	To shared.UserRecipient `json:"to" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		Preferences respjson.Field
		Profile     respjson.Field
		Recipient   respjson.Field
		To          respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r InboundBulkMessageUser) RawJSON() string { return r.JSON.raw }
func (r *InboundBulkMessageUser) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this InboundBulkMessageUser to a InboundBulkMessageUserParam.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// InboundBulkMessageUserParam.Overrides()
func (r InboundBulkMessageUser) ToParam() InboundBulkMessageUserParam {
	return param.Override[InboundBulkMessageUserParam](json.RawMessage(r.RawJSON()))
}

type InboundBulkMessageUserParam struct {
	// The user's ID. With `message.event`, this is who the message goes to. With
	// `message.message`, the message goes to `to`.
	Recipient param.Opt[string] `json:"recipient,omitzero"`
	// User profile information. For email-based bulk jobs, `profile.email` is required
	// for provider routing to determine if the message can be delivered. The email
	// address should be provided here rather than in `to.email`.
	Profile map[string]any `json:"profile,omitzero"`
	// User-specific data that will be merged with message.data
	Data        any                              `json:"data,omitzero"`
	Preferences shared.RecipientPreferencesParam `json:"preferences,omitzero"`
	// Who the message goes to with `message.message`. For email routing, put the
	// address in `profile.email`, not `to.email`.
	To shared.UserRecipientParam `json:"to,omitzero"`
	paramObj
}

func (r InboundBulkMessageUserParam) MarshalJSON() (data []byte, err error) {
	type shadow InboundBulkMessageUserParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *InboundBulkMessageUserParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type BulkNewJobResponse struct {
	JobID string `json:"jobId" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		JobID       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r BulkNewJobResponse) RawJSON() string { return r.JSON.raw }
func (r *BulkNewJobResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type BulkListUsersResponse struct {
	Items  []BulkListUsersResponseItem `json:"items" api:"required"`
	Paging shared.Paging               `json:"paging" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Items       respjson.Field
		Paging      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r BulkListUsersResponse) RawJSON() string { return r.JSON.raw }
func (r *BulkListUsersResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type BulkListUsersResponseItem struct {
	// Whether this user's message was handed to the send pipeline, not whether it was
	// delivered. PENDING: not processed yet. ENQUEUED: the message was created, and
	// this is final for the bulk record, so read delivery status from
	// `GET /messages/{message_id}` with the user's `messageId`. ERROR: the message
	// couldn't be created.
	//
	// Any of "PENDING", "ENQUEUED", "ERROR".
	Status    string `json:"status" api:"required"`
	MessageID string `json:"messageId" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Status      respjson.Field
		MessageID   respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
	InboundBulkMessageUser
}

// Returns the unmodified JSON received from the API
func (r BulkListUsersResponseItem) RawJSON() string { return r.JSON.raw }
func (r *BulkListUsersResponseItem) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type BulkGetJobResponse struct {
	Job BulkGetJobResponseJob `json:"job" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Job         respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r BulkGetJobResponse) RawJSON() string { return r.JSON.raw }
func (r *BulkGetJobResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type BulkGetJobResponseJob struct {
	// The message every user in the job gets. By default the job sends the template
	// that `event` maps to, to each user's `recipient`. Set `message` instead to send
	// a send-style message (a `template` or `content`) to each user's `to`. `event` is
	// still required then, but ignored.
	Definition InboundBulkMessage `json:"definition" api:"required"`
	Enqueued   int64              `json:"enqueued" api:"required"`
	Failures   int64              `json:"failures" api:"required"`
	Received   int64              `json:"received" api:"required"`
	// Any of "CREATED", "PROCESSING", "COMPLETED", "ERROR".
	Status string `json:"status" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Definition  respjson.Field
		Enqueued    respjson.Field
		Failures    respjson.Field
		Received    respjson.Field
		Status      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r BulkGetJobResponseJob) RawJSON() string { return r.JSON.raw }
func (r *BulkGetJobResponseJob) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type BulkAddUsersParams struct {
	Users []InboundBulkMessageUserParam `json:"users,omitzero" api:"required"`
	paramObj
}

func (r BulkAddUsersParams) MarshalJSON() (data []byte, err error) {
	type shadow BulkAddUsersParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *BulkAddUsersParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type BulkNewJobParams struct {
	// The message every user in the job gets. By default the job sends the template
	// that `event` maps to, to each user's `recipient`. Set `message` instead to send
	// a send-style message (a `template` or `content`) to each user's `to`. `event` is
	// still required then, but ignored.
	Message InboundBulkMessageParam `json:"message,omitzero" api:"required"`
	paramObj
}

func (r BulkNewJobParams) MarshalJSON() (data []byte, err error) {
	type shadow BulkNewJobParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *BulkNewJobParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type BulkListUsersParams struct {
	// A unique identifier that allows for fetching the next set of users added to the
	// bulk job
	Cursor param.Opt[string] `query:"cursor,omitzero" json:"-"`
	paramObj
}

// URLQuery serializes [BulkListUsersParams]'s query parameters as `url.Values`.
func (r BulkListUsersParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatComma,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}
