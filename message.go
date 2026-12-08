// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package courier

import (
	"context"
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

// Look up the messages Courier has accepted, inspect their delivery history and
// rendered output, and cancel, resend, or archive them.
//
// MessageService contains methods and other services that help with interacting
// with the Courier API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewMessageService] method instead.
type MessageService struct {
	Options []option.RequestOption
}

// NewMessageService generates a new service that applies the given options to each
// request. These options are applied after the parent client's options (if there
// is one), and before any request-specific options.
func NewMessageService(opts ...option.RequestOption) (r MessageService) {
	r = MessageService{}
	r.Options = opts
	return
}

// Returns a sent message's status, recipient, event, and per-provider delivery
// detail, with timestamps for enqueued, sent, delivered, opened, and clicked. A
// message held by `delay` returns 404 until it is sent. To stop one, pass the
// `requestId` the send returned to the cancel endpoint.
func (r *MessageService) Get(ctx context.Context, messageID string, opts ...option.RequestOption) (res *MessageGetResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if messageID == "" {
		err = errors.New("missing required message_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("messages/%s", messageID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, nil, &res, opts...)
	return res, err
}

// Returns previously sent messages, most recent first, each carrying its status,
// recipient, channel, and provider. Paged by cursor.
func (r *MessageService) List(ctx context.Context, query MessageListParams, opts ...option.RequestOption) (res *MessageListResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	path := "messages"
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, query, &res, opts...)
	return res, err
}

// Cancels a message that is still in the delivery pipeline and returns the message
// record with its resulting canceled or failed status.
func (r *MessageService) Cancel(ctx context.Context, messageID string, opts ...option.RequestOption) (res *MessageDetails, err error) {
	opts = slices.Concat(r.Options, opts)
	if messageID == "" {
		err = errors.New("missing required message_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("messages/%s/cancel", messageID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, nil, &res, opts...)
	return res, err
}

// Returns the rendered content Courier delivered for a message, broken out per
// channel, to confirm what the recipient received.
func (r *MessageService) Content(ctx context.Context, messageID string, opts ...option.RequestOption) (res *MessageContentResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if messageID == "" {
		err = errors.New("missing required message_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("messages/%s/output", messageID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, nil, &res, opts...)
	return res, err
}

// Returns the ordered event history for a sent message, one entry per status
// transition with its timestamp.
func (r *MessageService) History(ctx context.Context, messageID string, query MessageHistoryParams, opts ...option.RequestOption) (res *MessageHistoryResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if messageID == "" {
		err = errors.New("missing required message_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("messages/%s/history", messageID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, query, &res, opts...)
	return res, err
}

// Resends a previously sent message to the same recipient and content, returning a
// new messageId. The original send request is not modified.
func (r *MessageService) Resend(ctx context.Context, messageID string, opts ...option.RequestOption) (res *MessageResendResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if messageID == "" {
		err = errors.New("missing required message_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("messages/%s/resend", messageID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, nil, &res, opts...)
	return res, err
}

type MessageDetails struct {
	// A unique identifier associated with the message you wish to retrieve (results
	// from a send).
	ID string `json:"id" api:"required"`
	// A UTC timestamp at which Courier received the message request. Stored as a
	// millisecond representation of the Unix epoch.
	Enqueued int64 `json:"enqueued" api:"required"`
	// A unique identifier associated with the event of the delivered message.
	Event string `json:"event" api:"required"`
	// A unique identifier associated with the notification of the delivered message.
	Notification string `json:"notification" api:"required"`
	// A unique identifier associated with the recipient of the delivered message.
	Recipient string `json:"recipient" api:"required"`
	// The current status of the message.
	//
	// Any of "CANCELED", "CLICKED", "DELAYED", "DELIVERED", "DIGESTED", "ENQUEUED",
	// "FILTERED", "OPENED", "ROUTED", "SENT", "SIMULATED", "THROTTLED",
	// "UNDELIVERABLE", "UNMAPPED", "UNROUTABLE".
	Status MessageDetailsStatus `json:"status" api:"required"`
	// A UTC timestamp at which the recipient clicked on a tracked link for the first
	// time. Stored as a millisecond representation of the Unix epoch.
	Clicked int64 `json:"clicked"`
	// A UTC timestamp at which the Integration provider delivered the message. Stored
	// as a millisecond representation of the Unix epoch.
	Delivered int64 `json:"delivered"`
	// A message describing the error that occurred.
	Error string `json:"error" api:"nullable"`
	// A UTC timestamp at which the recipient opened a message for the first time.
	// Stored as a millisecond representation of the Unix epoch.
	Opened int64 `json:"opened"`
	// The reason for the current status of the message.
	//
	// Any of "BOUNCED", "FAILED", "FILTERED", "NO_CHANNELS", "NO_PROVIDERS",
	// "OPT_IN_REQUIRED", "PROVIDER_ERROR", "UNPUBLISHED", "UNSUBSCRIBED".
	Reason MessageDetailsReason `json:"reason" api:"nullable"`
	// A UTC timestamp at which Courier passed the message to the Integration provider.
	// Stored as a millisecond representation of the Unix epoch.
	Sent int64 `json:"sent"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID           respjson.Field
		Enqueued     respjson.Field
		Event        respjson.Field
		Notification respjson.Field
		Recipient    respjson.Field
		Status       respjson.Field
		Clicked      respjson.Field
		Delivered    respjson.Field
		Error        respjson.Field
		Opened       respjson.Field
		Reason       respjson.Field
		Sent         respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r MessageDetails) RawJSON() string { return r.JSON.raw }
func (r *MessageDetails) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The current status of the message.
type MessageDetailsStatus string

const (
	MessageDetailsStatusCanceled      MessageDetailsStatus = "CANCELED"
	MessageDetailsStatusClicked       MessageDetailsStatus = "CLICKED"
	MessageDetailsStatusDelayed       MessageDetailsStatus = "DELAYED"
	MessageDetailsStatusDelivered     MessageDetailsStatus = "DELIVERED"
	MessageDetailsStatusDigested      MessageDetailsStatus = "DIGESTED"
	MessageDetailsStatusEnqueued      MessageDetailsStatus = "ENQUEUED"
	MessageDetailsStatusFiltered      MessageDetailsStatus = "FILTERED"
	MessageDetailsStatusOpened        MessageDetailsStatus = "OPENED"
	MessageDetailsStatusRouted        MessageDetailsStatus = "ROUTED"
	MessageDetailsStatusSent          MessageDetailsStatus = "SENT"
	MessageDetailsStatusSimulated     MessageDetailsStatus = "SIMULATED"
	MessageDetailsStatusThrottled     MessageDetailsStatus = "THROTTLED"
	MessageDetailsStatusUndeliverable MessageDetailsStatus = "UNDELIVERABLE"
	MessageDetailsStatusUnmapped      MessageDetailsStatus = "UNMAPPED"
	MessageDetailsStatusUnroutable    MessageDetailsStatus = "UNROUTABLE"
)

// The reason for the current status of the message.
type MessageDetailsReason string

const (
	MessageDetailsReasonBounced       MessageDetailsReason = "BOUNCED"
	MessageDetailsReasonFailed        MessageDetailsReason = "FAILED"
	MessageDetailsReasonFiltered      MessageDetailsReason = "FILTERED"
	MessageDetailsReasonNoChannels    MessageDetailsReason = "NO_CHANNELS"
	MessageDetailsReasonNoProviders   MessageDetailsReason = "NO_PROVIDERS"
	MessageDetailsReasonOptInRequired MessageDetailsReason = "OPT_IN_REQUIRED"
	MessageDetailsReasonProviderError MessageDetailsReason = "PROVIDER_ERROR"
	MessageDetailsReasonUnpublished   MessageDetailsReason = "UNPUBLISHED"
	MessageDetailsReasonUnsubscribed  MessageDetailsReason = "UNSUBSCRIBED"
)

type MessageGetResponse struct {
	Providers []map[string]any `json:"providers" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Providers   respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
	MessageDetails
}

// Returns the unmodified JSON received from the API
func (r MessageGetResponse) RawJSON() string { return r.JSON.raw }
func (r *MessageGetResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type MessageListResponse struct {
	// Paging information for the result set.
	Paging shared.Paging `json:"paging" api:"required"`
	// An array of messages with their details.
	Results []MessageDetails `json:"results" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Paging      respjson.Field
		Results     respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r MessageListResponse) RawJSON() string { return r.JSON.raw }
func (r *MessageListResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type MessageContentResponse struct {
	// An array of render output of a previously sent message.
	Results []MessageContentResponseResult `json:"results" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Results     respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r MessageContentResponse) RawJSON() string { return r.JSON.raw }
func (r *MessageContentResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type MessageContentResponseResult struct {
	// The channel used for rendering the message.
	Channel string `json:"channel" api:"required"`
	// The ID of channel used for rendering the message.
	ChannelID string `json:"channel_id" api:"required"`
	// Content details of the rendered message.
	Content MessageContentResponseResultContent `json:"content" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Channel     respjson.Field
		ChannelID   respjson.Field
		Content     respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r MessageContentResponseResult) RawJSON() string { return r.JSON.raw }
func (r *MessageContentResponseResult) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Content details of the rendered message.
type MessageContentResponseResultContent struct {
	// The blocks of the rendered message.
	Blocks []MessageContentResponseResultContentBlock `json:"blocks" api:"required"`
	// The body of the rendered message.
	Body string `json:"body" api:"required"`
	// The html content of the rendered message.
	HTML string `json:"html" api:"required"`
	// The subject of the rendered message.
	Subject string `json:"subject" api:"required"`
	// The text of the rendered message.
	Text string `json:"text" api:"required"`
	// The title of the rendered message.
	Title string `json:"title" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Blocks      respjson.Field
		Body        respjson.Field
		HTML        respjson.Field
		Subject     respjson.Field
		Text        respjson.Field
		Title       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r MessageContentResponseResultContent) RawJSON() string { return r.JSON.raw }
func (r *MessageContentResponseResultContent) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type MessageContentResponseResultContentBlock struct {
	// The block text of the rendered message block.
	Text string `json:"text" api:"required"`
	// The block type of the rendered message block.
	Type string `json:"type" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Text        respjson.Field
		Type        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r MessageContentResponseResultContentBlock) RawJSON() string { return r.JSON.raw }
func (r *MessageContentResponseResultContentBlock) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type MessageHistoryResponse struct {
	Results []map[string]any `json:"results" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Results     respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r MessageHistoryResponse) RawJSON() string { return r.JSON.raw }
func (r *MessageHistoryResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type MessageResendResponse struct {
	// The new message id for the resent message. It is distinct from the id of the
	// original message that was resent.
	MessageID string `json:"messageId" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		MessageID   respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r MessageResendResponse) RawJSON() string { return r.JSON.raw }
func (r *MessageResendResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type MessageListParams struct {
	// Filters on archive state. `true` returns only archived messages, and `false`
	// returns only messages that are not archived. Leave it out to return both.
	Archived param.Opt[bool] `query:"archived,omitzero" json:"-"`
	// A unique identifier that allows for fetching the next set of messages.
	Cursor param.Opt[string] `query:"cursor,omitzero" json:"-"`
	// The enqueued datetime of a message to filter out messages received before.
	EnqueuedAfter param.Opt[string] `query:"enqueued_after,omitzero" json:"-"`
	// A unique identifier representing the event that was used to send the event.
	Event param.Opt[string] `query:"event,omitzero" json:"-"`
	// A unique identifier representing the list the message was sent to.
	List param.Opt[string] `query:"list,omitzero" json:"-"`
	// A unique identifier representing the message_id returned from either /send or
	// /send/list.
	MessageID param.Opt[string] `query:"messageId,omitzero" json:"-"`
	// A unique identifier representing the notification that was used to send the
	// event.
	Notification param.Opt[string] `query:"notification,omitzero" json:"-"`
	// The recipient's user id or email address. Matches either.
	Recipient param.Opt[string] `query:"recipient,omitzero" json:"-"`
	// A comma delimited list of 'tags'. Messages will be returned if they match any of
	// the tags passed in.
	Tags param.Opt[string] `query:"tags,omitzero" json:"-"`
	// Messages sent with the context of a Tenant
	TenantID param.Opt[string] `query:"tenant_id,omitzero" json:"-"`
	// The unique identifier used to trace the requests
	TraceID param.Opt[string] `query:"traceId,omitzero" json:"-"`
	// The key assocated to the provider you want to filter on. E.g., sendgrid, inbox,
	// twilio, slack, msteams, etc. Allows multiple values to be set in query
	// parameters.
	Provider []string `query:"provider,omitzero" json:"-"`
	// An indicator of the current status of the message. Allows multiple values to be
	// set in query parameters.
	Status []string `query:"status,omitzero" json:"-"`
	// A tag placed in the metadata.tags during a notification send. Allows multiple
	// values to be set in query parameters.
	Tag []string `query:"tag,omitzero" json:"-"`
	paramObj
}

// URLQuery serializes [MessageListParams]'s query parameters as `url.Values`.
func (r MessageListParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatComma,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

type MessageHistoryParams struct {
	// A supported Message History type that will filter the events returned.
	Type param.Opt[string] `query:"type,omitzero" json:"-"`
	paramObj
}

// URLQuery serializes [MessageHistoryParams]'s query parameters as `url.Values`.
func (r MessageHistoryParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatComma,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}
