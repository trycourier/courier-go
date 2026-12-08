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
	"time"

	"github.com/trycourier/courier-go/v4/internal/apijson"
	"github.com/trycourier/courier-go/v4/internal/apiquery"
	shimjson "github.com/trycourier/courier-go/v4/internal/encoding/json"
	"github.com/trycourier/courier-go/v4/internal/requestconfig"
	"github.com/trycourier/courier-go/v4/option"
	"github.com/trycourier/courier-go/v4/packages/param"
	"github.com/trycourier/courier-go/v4/packages/respjson"
	"github.com/trycourier/courier-go/v4/shared"
)

// Create, update, version, publish, and localize notification templates and their
// content.
//
// NotificationService contains methods and other services that help with
// interacting with the Courier API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewNotificationService] method instead.
type NotificationService struct {
	Options []option.RequestOption
	// Create, update, version, publish, and localize notification templates and their
	// content.
	Checks   NotificationCheckService
	Previews NotificationPreviewService
}

// NewNotificationService generates a new service that applies the given options to
// each request. These options are applied after the parent client's options (if
// there is one), and before any request-specific options.
func NewNotificationService(opts ...option.RequestOption) (r NotificationService) {
	r = NotificationService{}
	r.Options = opts
	r.Checks = NewNotificationCheckService(opts...)
	r.Previews = NewNotificationPreviewService(opts...)
	return
}

// Create a notification template. Requires all fields in the notification object.
// Templates are created in draft state by default.
//
// Content must place its elements inside a channel block —
// `{ "type": "channel", "channel": "email", "elements": [...] }` — or the request
// returns `400`. The template designer renders only the channel block matching the
// tab it draws, so content stored without one cannot be opened. An empty
// `elements` array is accepted, and the requirement applies to creation only:
// `PUT /notifications/{id}` still accepts unwrapped content. Note this endpoint
// takes versioned content only — the `{ title, body }` shorthand accepted by
// `/send` is rejected here with an `invalid_request_error` on
// `notification.content.version`.
func (r *NotificationService) New(ctx context.Context, params NotificationNewParams, opts ...option.RequestOption) (res *NotificationTemplateResponse, err error) {
	if !param.IsOmitted(params.IdempotencyKey) {
		opts = append(opts, option.WithHeader("Idempotency-Key", fmt.Sprintf("%v", params.IdempotencyKey.Value)))
	}
	if !param.IsOmitted(params.XIdempotencyExpiration) {
		opts = append(opts, option.WithHeader("x-idempotency-expiration", fmt.Sprintf("%v", params.XIdempotencyExpiration.Value)))
	}
	opts = slices.Concat(r.Options, opts)
	path := "notifications"
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, params, &res, opts...)
	return res, err
}

// Retrieve a notification template by ID. Returns the published version by
// default. Pass version=draft to retrieve an unpublished template.
func (r *NotificationService) Get(ctx context.Context, id string, query NotificationGetParams, opts ...option.RequestOption) (res *NotificationTemplateResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if id == "" {
		err = errors.New("missing required id parameter")
		return nil, err
	}
	path := fmt.Sprintf("notifications/%s", id)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, query, &res, opts...)
	return res, err
}

// Lists the workspace's notification templates. Each carries a name, tags, brand,
// routing, and its draft or published state.
func (r *NotificationService) List(ctx context.Context, query NotificationListParams, opts ...option.RequestOption) (res *NotificationListResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	path := "notifications"
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, query, &res, opts...)
	return res, err
}

// Archives a notification template, preventing new sends from referencing it. An
// archived template can't be retrieved afterwards: `GET /notifications/{id}`
// returns 404.
func (r *NotificationService) Archive(ctx context.Context, id string, opts ...option.RequestOption) (err error) {
	opts = slices.Concat(r.Options, opts)
	opts = append([]option.RequestOption{option.WithHeader("Accept", "*/*")}, opts...)
	if id == "" {
		err = errors.New("missing required id parameter")
		return err
	}
	path := fmt.Sprintf("notifications/%s", id)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodDelete, path, nil, nil, opts...)
	return err
}

// Fetch the delivery funnel for one Notification Template as a time series — sent,
// delivered, opened, clicked, errors, and undeliverable — broken out per provider
// and channel inside each bucket. Sum the entries in a bucket for its totals;
// there is no bucket-level total.
//
// Choose the window absolutely with `start` and `end`, or relatively with
// `lookback` (an ISO 8601 duration), not both: a request carrying a `lookback` and
// a `start`/`end` pair returns `400`. A request carrying neither uses the last 30
// days (`lookback=P30D`). The window is snapped outwards onto the `granularity`
// grid so every bucket it overlaps is returned whole, and the snapped boundaries
// come back as `start` and `end` — align a chart on those rather than on what was
// requested. Every boundary is UTC; there is no timezone support.
//
// Every bucket in the window is returned, including the quiet ones, whose `data`
// array is empty, so a series is directly plottable with no gap filling
// client-side. An unknown template id returns `200` with an all-empty series
// rather than `404`, and messages sent without a Notification Template never
// appear here.
//
// Available in the US region only.
func (r *NotificationService) GetMetrics(ctx context.Context, id string, query NotificationGetMetricsParams, opts ...option.RequestOption) (res *NotificationMetricsResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if id == "" {
		err = errors.New("missing required id parameter")
		return nil, err
	}
	path := fmt.Sprintf("notifications/%s/metrics", id)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, query, &res, opts...)
	return res, err
}

// Returns a notification template's published versions, most recent first, for
// comparison or rollback. Paged.
func (r *NotificationService) ListVersions(ctx context.Context, id string, query NotificationListVersionsParams, opts ...option.RequestOption) (res *NotificationTemplateVersionListResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if id == "" {
		err = errors.New("missing required id parameter")
		return nil, err
	}
	path := fmt.Sprintf("notifications/%s/versions", id)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, query, &res, opts...)
	return res, err
}

// Publish a notification template. Publishes the current draft by default. Pass a
// version in the request body to publish a specific historical version. Publishing
// a historical version restores that version's content to the draft and publishes
// it as a new version, so unpublished content changes are lost. The template's
// name and tags aren't versioned and stay as they are.
func (r *NotificationService) Publish(ctx context.Context, id string, params NotificationPublishParams, opts ...option.RequestOption) (err error) {
	if !param.IsOmitted(params.IdempotencyKey) {
		opts = append(opts, option.WithHeader("Idempotency-Key", fmt.Sprintf("%v", params.IdempotencyKey.Value)))
	}
	if !param.IsOmitted(params.XIdempotencyExpiration) {
		opts = append(opts, option.WithHeader("x-idempotency-expiration", fmt.Sprintf("%v", params.XIdempotencyExpiration.Value)))
	}
	opts = slices.Concat(r.Options, opts)
	opts = append([]option.RequestOption{option.WithHeader("Accept", "*/*")}, opts...)
	if id == "" {
		err = errors.New("missing required id parameter")
		return err
	}
	path := fmt.Sprintf("notifications/%s/publish", id)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, params, nil, opts...)
	return err
}

// Replaces all Elemental content in a template, overwriting every existing
// element. Supported for V2 templates only, not V1 blocks and channels. To edit,
// start from the draft's content
// (`GET /notifications/{id}/content?version=draft`), or unpublished changes are
// lost.
func (r *NotificationService) PutContent(ctx context.Context, id string, body NotificationPutContentParams, opts ...option.RequestOption) (res *NotificationContentMutationResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if id == "" {
		err = errors.New("missing required id parameter")
		return nil, err
	}
	path := fmt.Sprintf("notifications/%s/content", id)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPut, path, body, &res, opts...)
	return res, err
}

// Replaces one Elemental element in a template, addressed by its element id.
// Supported for V2 templates only, not V1 blocks and channels.
func (r *NotificationService) PutElement(ctx context.Context, elementID string, params NotificationPutElementParams, opts ...option.RequestOption) (res *NotificationContentMutationResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if params.ID == "" {
		err = errors.New("missing required id parameter")
		return nil, err
	}
	if elementID == "" {
		err = errors.New("missing required elementId parameter")
		return nil, err
	}
	path := fmt.Sprintf("notifications/%s/elements/%s", params.ID, elementID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPut, path, params, &res, opts...)
	return res, err
}

// Sets locale-specific content overrides for a template. Each override must
// reference an element that already exists in the default content.
func (r *NotificationService) PutLocale(ctx context.Context, localeID string, params NotificationPutLocaleParams, opts ...option.RequestOption) (res *NotificationContentMutationResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if params.ID == "" {
		err = errors.New("missing required id parameter")
		return nil, err
	}
	if localeID == "" {
		err = errors.New("missing required localeId parameter")
		return nil, err
	}
	path := fmt.Sprintf("notifications/%s/locales/%s", params.ID, localeID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPut, path, params, &res, opts...)
	return res, err
}

// Replaces a notification template in full, so send every field rather than only
// the ones you want changed. The name and tags take effect right away, on the
// published template too. Content changes stay on the draft until you publish. To
// edit content, start from the draft (`GET /notifications/{id}?version=draft`),
// not the published version, or unpublished content changes are lost.
func (r *NotificationService) Replace(ctx context.Context, id string, body NotificationReplaceParams, opts ...option.RequestOption) (res *NotificationTemplateResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if id == "" {
		err = errors.New("missing required id parameter")
		return nil, err
	}
	path := fmt.Sprintf("notifications/%s", id)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPut, path, body, &res, opts...)
	return res, err
}

// Returns a template's content and checksum. V2 templates return Elemental
// elements, while V1 templates return blocks and channels instead.
func (r *NotificationService) GetContent(ctx context.Context, id string, query NotificationGetContentParams, opts ...option.RequestOption) (res *NotificationGetContentResponseUnion, err error) {
	opts = slices.Concat(r.Options, opts)
	if id == "" {
		err = errors.New("missing required id parameter")
		return nil, err
	}
	path := fmt.Sprintf("notifications/%s/content", id)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, query, &res, opts...)
	return res, err
}

type BaseCheck struct {
	ID string `json:"id" api:"required"`
	// Any of "RESOLVED", "FAILED", "PENDING".
	Status BaseCheckStatus `json:"status" api:"required"`
	// Any of "custom".
	Type BaseCheckType `json:"type" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		Status      respjson.Field
		Type        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r BaseCheck) RawJSON() string { return r.JSON.raw }
func (r *BaseCheck) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this BaseCheck to a BaseCheckParam.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// BaseCheckParam.Overrides()
func (r BaseCheck) ToParam() BaseCheckParam {
	return param.Override[BaseCheckParam](json.RawMessage(r.RawJSON()))
}

type BaseCheckStatus string

const (
	BaseCheckStatusResolved BaseCheckStatus = "RESOLVED"
	BaseCheckStatusFailed   BaseCheckStatus = "FAILED"
	BaseCheckStatusPending  BaseCheckStatus = "PENDING"
)

type BaseCheckType string

const (
	BaseCheckTypeCustom BaseCheckType = "custom"
)

// The properties ID, Status, Type are required.
type BaseCheckParam struct {
	ID string `json:"id" api:"required"`
	// Any of "RESOLVED", "FAILED", "PENDING".
	Status BaseCheckStatus `json:"status,omitzero" api:"required"`
	// Any of "custom".
	Type BaseCheckType `json:"type,omitzero" api:"required"`
	paramObj
}

func (r BaseCheckParam) MarshalJSON() (data []byte, err error) {
	type shadow BaseCheckParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *BaseCheckParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type Check struct {
	Updated int64 `json:"updated" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Updated     respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
	BaseCheck
}

// Returns the unmodified JSON received from the API
func (r Check) RawJSON() string { return r.JSON.raw }
func (r *Check) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// An element with its content checksum and optional nested elements and locale
// checksums.
type ElementWithChecksums struct {
	// MD5 hash of translatable content.
	Checksum string `json:"checksum" api:"required"`
	// Element type (text, meta, action, etc.).
	Type string `json:"type" api:"required"`
	ID   string `json:"id"`
	// Nested child elements (for group-type elements).
	Elements []ElementWithChecksums `json:"elements"`
	// Locale-specific content with checksums.
	Locales     map[string]ElementWithChecksumsLocale `json:"locales"`
	ExtraFields map[string]any                        `json:"" api:"extrafields"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Checksum    respjson.Field
		Type        respjson.Field
		ID          respjson.Field
		Elements    respjson.Field
		Locales     respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ElementWithChecksums) RawJSON() string { return r.JSON.raw }
func (r *ElementWithChecksums) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ElementWithChecksumsLocale struct {
	Checksum string `json:"checksum" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Checksum    respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ElementWithChecksumsLocale) RawJSON() string { return r.JSON.raw }
func (r *ElementWithChecksumsLocale) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Elemental content response for V2 templates. Contains versioned elements with
// content checksums.
type NotificationContentGetResponse struct {
	Elements []ElementWithChecksums `json:"elements" api:"required"`
	// Content version identifier.
	Version string `json:"version" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Elements    respjson.Field
		Version     respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r NotificationContentGetResponse) RawJSON() string { return r.JSON.raw }
func (r *NotificationContentGetResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Shared mutation response for `PUT` content, `PUT` element, and `PUT` locale
// operations. Contains the template ID, content version, per-element checksums,
// and resulting state.
type NotificationContentMutationResponse struct {
	// Template ID.
	ID       string                                       `json:"id" api:"required"`
	Elements []NotificationContentMutationResponseElement `json:"elements" api:"required"`
	// Template state. Defaults to `DRAFT`.
	//
	// Any of "DRAFT", "PUBLISHED".
	State NotificationTemplateState `json:"state" api:"required"`
	// Content version identifier.
	Version string `json:"version" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		Elements    respjson.Field
		State       respjson.Field
		Version     respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r NotificationContentMutationResponse) RawJSON() string { return r.JSON.raw }
func (r *NotificationContentMutationResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type NotificationContentMutationResponseElement struct {
	ID       string `json:"id" api:"required"`
	Checksum string `json:"checksum" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		Checksum    respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r NotificationContentMutationResponseElement) RawJSON() string { return r.JSON.raw }
func (r *NotificationContentMutationResponseElement) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Request body for replacing the elemental content of a notification template.
//
// The property Content is required.
type NotificationContentPutRequestParam struct {
	// Elemental content payload. It replaces the template's draft content.
	Content NotificationContentPutRequestContentParam `json:"content,omitzero" api:"required"`
	// Template state. Defaults to `DRAFT`.
	//
	// Any of "DRAFT", "PUBLISHED".
	State NotificationTemplateState `json:"state,omitzero"`
	paramObj
}

func (r NotificationContentPutRequestParam) MarshalJSON() (data []byte, err error) {
	type shadow NotificationContentPutRequestParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *NotificationContentPutRequestParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Elemental content payload. It replaces the template's draft content.
//
// The properties Elements, Version are required.
type NotificationContentPutRequestContentParam struct {
	Elements []shared.ElementalNodeUnionParam `json:"elements,omitzero" api:"required"`
	// The Elemental content version. Use `2022-01-01`. A request without it is
	// rejected.
	Version string `json:"version" api:"required"`
	paramObj
}

func (r NotificationContentPutRequestContentParam) MarshalJSON() (data []byte, err error) {
	type shadow NotificationContentPutRequestContentParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *NotificationContentPutRequestContentParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Request body for updating a single element. Additional type-specific fields are
// allowed.
//
// The property Type is required.
type NotificationElementPutRequestParam struct {
	// Element type (text, meta, action, image, etc.).
	Type     string            `json:"type" api:"required"`
	If       param.Opt[string] `json:"if,omitzero"`
	Loop     param.Opt[string] `json:"loop,omitzero"`
	Ref      param.Opt[string] `json:"ref,omitzero"`
	Channels []string          `json:"channels,omitzero"`
	Data     map[string]any    `json:"data,omitzero"`
	// Template state. Defaults to `DRAFT`.
	//
	// Any of "DRAFT", "PUBLISHED".
	State       NotificationTemplateState `json:"state,omitzero"`
	ExtraFields map[string]any            `json:"-"`
	paramObj
}

func (r NotificationElementPutRequestParam) MarshalJSON() (data []byte, err error) {
	type shadow NotificationElementPutRequestParam
	return param.MarshalWithExtras(r, (*shadow)(&r), r.ExtraFields)
}
func (r *NotificationElementPutRequestParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type NotificationGetContent struct {
	Blocks   []NotificationGetContentBlock   `json:"blocks" api:"nullable"`
	Channels []NotificationGetContentChannel `json:"channels" api:"nullable"`
	Checksum string                          `json:"checksum" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Blocks      respjson.Field
		Channels    respjson.Field
		Checksum    respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r NotificationGetContent) RawJSON() string { return r.JSON.raw }
func (r *NotificationGetContent) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type NotificationGetContentBlock struct {
	ID string `json:"id" api:"required"`
	// Any of "action", "divider", "image", "jsonnet", "list", "markdown", "quote",
	// "template", "text".
	Type     string                                            `json:"type" api:"required"`
	Alias    string                                            `json:"alias" api:"nullable"`
	Checksum string                                            `json:"checksum" api:"nullable"`
	Content  NotificationGetContentBlockContentUnion           `json:"content" api:"nullable"`
	Context  string                                            `json:"context" api:"nullable"`
	Locales  map[string]NotificationGetContentBlockLocaleUnion `json:"locales" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		Type        respjson.Field
		Alias       respjson.Field
		Checksum    respjson.Field
		Content     respjson.Field
		Context     respjson.Field
		Locales     respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r NotificationGetContentBlock) RawJSON() string { return r.JSON.raw }
func (r *NotificationGetContentBlock) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// NotificationGetContentBlockContentUnion contains all possible properties and
// values from [string],
// [NotificationGetContentBlockContentNotificationContentHierarchy].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
//
// If the underlying value is not a json object, one of the following properties
// will be valid: OfString]
type NotificationGetContentBlockContentUnion struct {
	// This field will be present if the value is a [string] instead of an object.
	OfString string `json:",inline"`
	// This field is from variant
	// [NotificationGetContentBlockContentNotificationContentHierarchy].
	Children string `json:"children"`
	// This field is from variant
	// [NotificationGetContentBlockContentNotificationContentHierarchy].
	Parent string `json:"parent"`
	JSON   struct {
		OfString respjson.Field
		Children respjson.Field
		Parent   respjson.Field
		raw      string
	} `json:"-"`
}

func (u NotificationGetContentBlockContentUnion) AsString() (v string) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u NotificationGetContentBlockContentUnion) AsNotificationContentHierarchy() (v NotificationGetContentBlockContentNotificationContentHierarchy) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u NotificationGetContentBlockContentUnion) RawJSON() string { return u.JSON.raw }

func (r *NotificationGetContentBlockContentUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type NotificationGetContentBlockContentNotificationContentHierarchy struct {
	Children string `json:"children" api:"nullable"`
	Parent   string `json:"parent" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Children    respjson.Field
		Parent      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r NotificationGetContentBlockContentNotificationContentHierarchy) RawJSON() string {
	return r.JSON.raw
}
func (r *NotificationGetContentBlockContentNotificationContentHierarchy) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// NotificationGetContentBlockLocaleUnion contains all possible properties and
// values from [string],
// [NotificationGetContentBlockLocaleNotificationContentHierarchy].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
//
// If the underlying value is not a json object, one of the following properties
// will be valid: OfString]
type NotificationGetContentBlockLocaleUnion struct {
	// This field will be present if the value is a [string] instead of an object.
	OfString string `json:",inline"`
	// This field is from variant
	// [NotificationGetContentBlockLocaleNotificationContentHierarchy].
	Children string `json:"children"`
	// This field is from variant
	// [NotificationGetContentBlockLocaleNotificationContentHierarchy].
	Parent string `json:"parent"`
	JSON   struct {
		OfString respjson.Field
		Children respjson.Field
		Parent   respjson.Field
		raw      string
	} `json:"-"`
}

func (u NotificationGetContentBlockLocaleUnion) AsString() (v string) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u NotificationGetContentBlockLocaleUnion) AsNotificationContentHierarchy() (v NotificationGetContentBlockLocaleNotificationContentHierarchy) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u NotificationGetContentBlockLocaleUnion) RawJSON() string { return u.JSON.raw }

func (r *NotificationGetContentBlockLocaleUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type NotificationGetContentBlockLocaleNotificationContentHierarchy struct {
	Children string `json:"children" api:"nullable"`
	Parent   string `json:"parent" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Children    respjson.Field
		Parent      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r NotificationGetContentBlockLocaleNotificationContentHierarchy) RawJSON() string {
	return r.JSON.raw
}
func (r *NotificationGetContentBlockLocaleNotificationContentHierarchy) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type NotificationGetContentChannel struct {
	ID       string                                         `json:"id" api:"required"`
	Checksum string                                         `json:"checksum" api:"nullable"`
	Content  NotificationGetContentChannelContent           `json:"content" api:"nullable"`
	Locales  map[string]NotificationGetContentChannelLocale `json:"locales" api:"nullable"`
	Type     string                                         `json:"type" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		Checksum    respjson.Field
		Content     respjson.Field
		Locales     respjson.Field
		Type        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r NotificationGetContentChannel) RawJSON() string { return r.JSON.raw }
func (r *NotificationGetContentChannel) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type NotificationGetContentChannelContent struct {
	Subject string `json:"subject" api:"nullable"`
	Title   string `json:"title" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Subject     respjson.Field
		Title       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r NotificationGetContentChannelContent) RawJSON() string { return r.JSON.raw }
func (r *NotificationGetContentChannelContent) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type NotificationGetContentChannelLocale struct {
	Subject string `json:"subject" api:"nullable"`
	Title   string `json:"title" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Subject     respjson.Field
		Title       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r NotificationGetContentChannelLocale) RawJSON() string { return r.JSON.raw }
func (r *NotificationGetContentChannelLocale) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Request body for setting locale-specific content overrides. Each element
// override must include the target element ID.
//
// The property Elements is required.
type NotificationLocalePutRequestParam struct {
	// Elements with locale-specific content overrides.
	Elements []NotificationLocalePutRequestElementParam `json:"elements,omitzero" api:"required"`
	// Template state. Defaults to `DRAFT`.
	//
	// Any of "DRAFT", "PUBLISHED".
	State NotificationTemplateState `json:"state,omitzero"`
	paramObj
}

func (r NotificationLocalePutRequestParam) MarshalJSON() (data []byte, err error) {
	type shadow NotificationLocalePutRequestParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *NotificationLocalePutRequestParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// One element's translated fields. Send the element's `id` and only the fields its
// type localizes, never `type` or other structural fields, which the default
// content already sets. A text element localizes `content` and `elements`. An
// action localizes `content` and `href`. An image localizes `href` and `src`. A
// meta element localizes `title`. A channel localizes `elements` and `raw`. Quote
// and html elements localize `content`. Columns, column and list elements localize
// `elements`. A list item localizes `content` and `elements`. Group, divider,
// jsonnet, partial and comment elements can't be localized.
//
// The property ID is required.
type NotificationLocalePutRequestElementParam struct {
	// Target element ID.
	ID string `json:"id" api:"required"`
	// Localized text.
	Content param.Opt[string] `json:"content,omitzero"`
	// Localized link.
	Href param.Opt[string] `json:"href,omitzero"`
	// Localized image source.
	Src param.Opt[string] `json:"src,omitzero"`
	// Localized title, for a meta element.
	Title param.Opt[string] `json:"title,omitzero"`
	// Localized child elements.
	Elements []map[string]any `json:"elements,omitzero"`
	// Localized raw channel content.
	Raw         map[string]any `json:"raw,omitzero"`
	ExtraFields map[string]any `json:"-"`
	paramObj
}

func (r NotificationLocalePutRequestElementParam) MarshalJSON() (data []byte, err error) {
	type shadow NotificationLocalePutRequestElementParam
	return param.MarshalWithExtras(r, (*shadow)(&r), r.ExtraFields)
}
func (r *NotificationLocalePutRequestElementParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type NotificationMetricsResponse struct {
	// End of the window actually queried, ceiled onto the granularity grid.
	// Second-precision UTC.
	End time.Time `json:"end" api:"required" format:"date-time"`
	// Bucket size the series was built at.
	//
	// Any of "HOUR", "DAY", "WEEK", "MONTH".
	Granularity NotificationMetricsResponseGranularity `json:"granularity" api:"required"`
	// The template the series describes, echoed from the request.
	NotificationID string `json:"notificationId" api:"required"`
	// One entry per bucket between `start` and `end`, oldest first, including buckets
	// with no activity.
	Series []NotificationMetricsResponseSeries `json:"series" api:"required"`
	// Inclusive start of the window actually queried, floored onto the granularity
	// grid. Second-precision UTC.
	Start time.Time `json:"start" api:"required" format:"date-time"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		End            respjson.Field
		Granularity    respjson.Field
		NotificationID respjson.Field
		Series         respjson.Field
		Start          respjson.Field
		ExtraFields    map[string]respjson.Field
		raw            string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r NotificationMetricsResponse) RawJSON() string { return r.JSON.raw }
func (r *NotificationMetricsResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Bucket size the series was built at.
type NotificationMetricsResponseGranularity string

const (
	NotificationMetricsResponseGranularityHour  NotificationMetricsResponseGranularity = "HOUR"
	NotificationMetricsResponseGranularityDay   NotificationMetricsResponseGranularity = "DAY"
	NotificationMetricsResponseGranularityWeek  NotificationMetricsResponseGranularity = "WEEK"
	NotificationMetricsResponseGranularityMonth NotificationMetricsResponseGranularity = "MONTH"
)

type NotificationMetricsResponseSeries struct {
	// One entry per provider and channel that handled a message in this bucket. Empty
	// when nothing was sent.
	Data []NotificationMetricsResponseSeriesData `json:"data" api:"required"`
	// Start of the bucket, second-precision UTC.
	Period time.Time `json:"period" api:"required" format:"date-time"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		Period      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r NotificationMetricsResponseSeries) RawJSON() string { return r.JSON.raw }
func (r *NotificationMetricsResponseSeries) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type NotificationMetricsResponseSeriesData struct {
	// Channel the provider delivered on, e.g. `email`.
	Channel string `json:"channel" api:"required"`
	// Messages with at least one tracked link click.
	Clicked int64 `json:"clicked" api:"required"`
	// Messages the provider confirmed as delivered.
	Delivered int64 `json:"delivered" api:"required"`
	// Messages the provider rejected or failed on, including ones a later provider
	// then delivered.
	Errors int64 `json:"errors" api:"required"`
	// Messages opened at least once. Always `0` on channels with no open tracking.
	Opened int64 `json:"opened" api:"required"`
	// Provider that handled the messages, e.g. `sendgrid`.
	Provider string `json:"provider" api:"required"`
	// Messages handed to the provider.
	Sent int64 `json:"sent" api:"required"`
	// Messages Courier could not deliver on any provider for the channel.
	Undeliverable int64 `json:"undeliverable" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Channel       respjson.Field
		Clicked       respjson.Field
		Delivered     respjson.Field
		Errors        respjson.Field
		Opened        respjson.Field
		Provider      respjson.Field
		Sent          respjson.Field
		Undeliverable respjson.Field
		ExtraFields   map[string]respjson.Field
		raw           string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r NotificationMetricsResponseSeriesData) RawJSON() string { return r.JSON.raw }
func (r *NotificationMetricsResponseSeriesData) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// NotificationTemplateAliasUnion contains all possible properties and values from
// [string], [[]string].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
//
// If the underlying value is not a json object, one of the following properties
// will be valid: OfString OfStringArray]
type NotificationTemplateAliasUnion struct {
	// This field will be present if the value is a [string] instead of an object.
	OfString string `json:",inline"`
	// This field will be present if the value is a [[]string] instead of an object.
	OfStringArray []string `json:",inline"`
	JSON          struct {
		OfString      respjson.Field
		OfStringArray respjson.Field
		raw           string
	} `json:"-"`
}

func (u NotificationTemplateAliasUnion) AsString() (v string) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u NotificationTemplateAliasUnion) AsStringArray() (v []string) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u NotificationTemplateAliasUnion) RawJSON() string { return u.JSON.raw }

func (r *NotificationTemplateAliasUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Elemental content of a notification template. Template variables read the data
// sent with the message through the `data.` prefix, as in `{{data.name}}`, and the
// recipient's profile through `profile.`.
type NotificationTemplateContent struct {
	Elements []shared.ElementalNodeUnion `json:"elements" api:"required"`
	// For example, "2022-01-01"
	Version string `json:"version" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Elements    respjson.Field
		Version     respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r NotificationTemplateContent) RawJSON() string { return r.JSON.raw }
func (r *NotificationTemplateContent) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this NotificationTemplateContent to a
// NotificationTemplateContentParam.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// NotificationTemplateContentParam.Overrides()
func (r NotificationTemplateContent) ToParam() NotificationTemplateContentParam {
	return param.Override[NotificationTemplateContentParam](json.RawMessage(r.RawJSON()))
}

// Elemental content of a notification template. Template variables read the data
// sent with the message through the `data.` prefix, as in `{{data.name}}`, and the
// recipient's profile through `profile.`.
//
// The properties Elements, Version are required.
type NotificationTemplateContentParam struct {
	Elements []shared.ElementalNodeUnionParam `json:"elements,omitzero" api:"required"`
	// For example, "2022-01-01"
	Version string `json:"version" api:"required"`
	paramObj
}

func (r NotificationTemplateContentParam) MarshalJSON() (data []byte, err error) {
	type shadow NotificationTemplateContentParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *NotificationTemplateContentParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Request body for creating a notification template.
//
// The property Notification is required.
type NotificationTemplateCreateRequestParam struct {
	// Template fields accepted in POST and PUT request bodies, nested under a
	// `notification` key.
	Notification NotificationTemplateWritePayloadParam `json:"notification,omitzero" api:"required"`
	// Template state after creation. Case-insensitive input, normalized to uppercase
	// in the response. Defaults to "DRAFT".
	//
	// Any of "DRAFT", "PUBLISHED".
	State NotificationTemplateCreateRequestState `json:"state,omitzero"`
	paramObj
}

func (r NotificationTemplateCreateRequestParam) MarshalJSON() (data []byte, err error) {
	type shadow NotificationTemplateCreateRequestParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *NotificationTemplateCreateRequestParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Template state after creation. Case-insensitive input, normalized to uppercase
// in the response. Defaults to "DRAFT".
type NotificationTemplateCreateRequestState string

const (
	NotificationTemplateCreateRequestStateDraft     NotificationTemplateCreateRequestState = "DRAFT"
	NotificationTemplateCreateRequestStatePublished NotificationTemplateCreateRequestState = "PUBLISHED"
)

// Email header fields for the template's email channel: the From, Reply-to, CC and
// BCC values set in the Studio email channel settings. Each value may use template
// variables, such as `{{data.cc}}`, which are resolved at send time. Reads omit
// `email` when no header is set, and omit each unset field. Writes treat it as
// optional, with three meanings. Omit it to keep the stored headers. Send null to
// clear all four. Send an object to replace all four: a field the object leaves
// out is cleared. Other email channel settings, such as the subject, are kept
// either way. Headers only apply while `content` has an email channel; with no
// email channel they are not stored.
type NotificationTemplateEmail struct {
	// BCC addresses.
	Bcc []string `json:"bcc"`
	// CC addresses.
	Cc []string `json:"cc"`
	// The From address.
	From string `json:"from"`
	// The Reply-to address.
	ReplyTo string `json:"reply_to"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Bcc         respjson.Field
		Cc          respjson.Field
		From        respjson.Field
		ReplyTo     respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r NotificationTemplateEmail) RawJSON() string { return r.JSON.raw }
func (r *NotificationTemplateEmail) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this NotificationTemplateEmail to a
// NotificationTemplateEmailParam.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// NotificationTemplateEmailParam.Overrides()
func (r NotificationTemplateEmail) ToParam() NotificationTemplateEmailParam {
	return param.Override[NotificationTemplateEmailParam](json.RawMessage(r.RawJSON()))
}

// Email header fields for the template's email channel: the From, Reply-to, CC and
// BCC values set in the Studio email channel settings. Each value may use template
// variables, such as `{{data.cc}}`, which are resolved at send time. Reads omit
// `email` when no header is set, and omit each unset field. Writes treat it as
// optional, with three meanings. Omit it to keep the stored headers. Send null to
// clear all four. Send an object to replace all four: a field the object leaves
// out is cleared. Other email channel settings, such as the subject, are kept
// either way. Headers only apply while `content` has an email channel; with no
// email channel they are not stored.
type NotificationTemplateEmailParam struct {
	// The From address.
	From param.Opt[string] `json:"from,omitzero"`
	// The Reply-to address.
	ReplyTo param.Opt[string] `json:"reply_to,omitzero"`
	// BCC addresses.
	Bcc []string `json:"bcc,omitzero"`
	// CC addresses.
	Cc []string `json:"cc,omitzero"`
	paramObj
}

func (r NotificationTemplateEmailParam) MarshalJSON() (data []byte, err error) {
	type shadow NotificationTemplateEmailParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *NotificationTemplateEmailParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Core template fields used in POST and PUT request bodies (nested under a
// `notification` key) and returned at the top level in responses.
type NotificationTemplatePayload struct {
	// Brand reference, or null for no brand.
	Brand NotificationTemplatePayloadBrand `json:"brand" api:"required"`
	// Elemental content definition.
	Content NotificationTemplateContent `json:"content" api:"required"`
	// Display name for the template.
	Name string `json:"name" api:"required"`
	// Routing strategy reference, or null for none.
	Routing NotificationTemplatePayloadRouting `json:"routing" api:"required"`
	// Subscription topic reference, or null for none.
	Subscription NotificationTemplatePayloadSubscription `json:"subscription" api:"required"`
	// Tags for categorization. Send empty array for none.
	Tags []string `json:"tags" api:"required"`
	// Email header fields for the template's email channel: the From, Reply-to, CC and
	// BCC values set in the Studio email channel settings. Each value may use template
	// variables, such as `{{data.cc}}`, which are resolved at send time. Reads omit
	// `email` when no header is set, and omit each unset field. Writes treat it as
	// optional, with three meanings. Omit it to keep the stored headers. Send null to
	// clear all four. Send an object to replace all four: a field the object leaves
	// out is cleared. Other email channel settings, such as the subject, are kept
	// either way. Headers only apply while `content` has an email channel; with no
	// email channel they are not stored.
	Email NotificationTemplateEmail `json:"email" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Brand        respjson.Field
		Content      respjson.Field
		Name         respjson.Field
		Routing      respjson.Field
		Subscription respjson.Field
		Tags         respjson.Field
		Email        respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r NotificationTemplatePayload) RawJSON() string { return r.JSON.raw }
func (r *NotificationTemplatePayload) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this NotificationTemplatePayload to a
// NotificationTemplatePayloadParam.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// NotificationTemplatePayloadParam.Overrides()
func (r NotificationTemplatePayload) ToParam() NotificationTemplatePayloadParam {
	return param.Override[NotificationTemplatePayloadParam](json.RawMessage(r.RawJSON()))
}

// Brand reference, or null for no brand.
type NotificationTemplatePayloadBrand struct {
	ID string `json:"id" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r NotificationTemplatePayloadBrand) RawJSON() string { return r.JSON.raw }
func (r *NotificationTemplatePayloadBrand) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Routing strategy reference, or null for none.
type NotificationTemplatePayloadRouting struct {
	StrategyID string `json:"strategy_id" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		StrategyID  respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r NotificationTemplatePayloadRouting) RawJSON() string { return r.JSON.raw }
func (r *NotificationTemplatePayloadRouting) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Subscription topic reference, or null for none.
type NotificationTemplatePayloadSubscription struct {
	TopicID string `json:"topic_id" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		TopicID     respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r NotificationTemplatePayloadSubscription) RawJSON() string { return r.JSON.raw }
func (r *NotificationTemplatePayloadSubscription) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Core template fields used in POST and PUT request bodies (nested under a
// `notification` key) and returned at the top level in responses.
//
// The properties Brand, Content, Name, Routing, Subscription, Tags are required.
type NotificationTemplatePayloadParam struct {
	// Brand reference, or null for no brand.
	Brand NotificationTemplatePayloadBrandParam `json:"brand,omitzero" api:"required"`
	// Routing strategy reference, or null for none.
	Routing NotificationTemplatePayloadRoutingParam `json:"routing,omitzero" api:"required"`
	// Subscription topic reference, or null for none.
	Subscription NotificationTemplatePayloadSubscriptionParam `json:"subscription,omitzero" api:"required"`
	// Elemental content definition.
	Content NotificationTemplateContentParam `json:"content,omitzero" api:"required"`
	// Display name for the template.
	Name string `json:"name" api:"required"`
	// Tags for categorization. Send empty array for none.
	Tags []string `json:"tags,omitzero" api:"required"`
	// Email header fields for the template's email channel: the From, Reply-to, CC and
	// BCC values set in the Studio email channel settings. Each value may use template
	// variables, such as `{{data.cc}}`, which are resolved at send time. Reads omit
	// `email` when no header is set, and omit each unset field. Writes treat it as
	// optional, with three meanings. Omit it to keep the stored headers. Send null to
	// clear all four. Send an object to replace all four: a field the object leaves
	// out is cleared. Other email channel settings, such as the subject, are kept
	// either way. Headers only apply while `content` has an email channel; with no
	// email channel they are not stored.
	Email NotificationTemplateEmailParam `json:"email,omitzero"`
	paramObj
}

func (r NotificationTemplatePayloadParam) MarshalJSON() (data []byte, err error) {
	type shadow NotificationTemplatePayloadParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *NotificationTemplatePayloadParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Brand reference, or null for no brand.
//
// The property ID is required.
type NotificationTemplatePayloadBrandParam struct {
	ID string `json:"id" api:"required"`
	paramObj
}

func (r NotificationTemplatePayloadBrandParam) MarshalJSON() (data []byte, err error) {
	type shadow NotificationTemplatePayloadBrandParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *NotificationTemplatePayloadBrandParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Routing strategy reference, or null for none.
//
// The property StrategyID is required.
type NotificationTemplatePayloadRoutingParam struct {
	StrategyID string `json:"strategy_id" api:"required"`
	paramObj
}

func (r NotificationTemplatePayloadRoutingParam) MarshalJSON() (data []byte, err error) {
	type shadow NotificationTemplatePayloadRoutingParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *NotificationTemplatePayloadRoutingParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Subscription topic reference, or null for none.
//
// The property TopicID is required.
type NotificationTemplatePayloadSubscriptionParam struct {
	TopicID string `json:"topic_id" api:"required"`
	paramObj
}

func (r NotificationTemplatePayloadSubscriptionParam) MarshalJSON() (data []byte, err error) {
	type shadow NotificationTemplatePayloadSubscriptionParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *NotificationTemplatePayloadSubscriptionParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Optional request body for publishing a notification template. Omit or send an
// empty object to publish the current draft.
type NotificationTemplatePublishRequestParam struct {
	// Historical version to publish (e.g. "v001"). Omit to publish the current draft.
	Version param.Opt[string] `json:"version,omitzero"`
	paramObj
}

func (r NotificationTemplatePublishRequestParam) MarshalJSON() (data []byte, err error) {
	type shadow NotificationTemplatePublishRequestParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *NotificationTemplatePublishRequestParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Response for GET /notifications/{id}, POST /notifications, and PUT
// /notifications/{id}. Returns all template fields at the top level.
type NotificationTemplateResponse struct {
	// The template ID.
	ID string `json:"id" api:"required"`
	// Epoch milliseconds when the template was created.
	Created int64 `json:"created" api:"required"`
	// User ID of the creator.
	Creator string `json:"creator" api:"required"`
	// The template state. Always uppercase.
	//
	// Any of "DRAFT", "PUBLISHED".
	State string `json:"state" api:"required"`
	// A template's send-time alias as returned by a read, omitted entirely when it has
	// none. Usually a single string; an array for a template that resolves from
	// several aliases, which writes through this API can no longer produce — only
	// templates predating that restriction, or aliases attached outside this API, hold
	// more than one.
	Alias NotificationTemplateAliasUnion `json:"alias"`
	// Epoch milliseconds of last update.
	Updated int64 `json:"updated"`
	// User ID of the last updater.
	Updater string `json:"updater"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		Created     respjson.Field
		Creator     respjson.Field
		State       respjson.Field
		Alias       respjson.Field
		Updated     respjson.Field
		Updater     respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
	NotificationTemplatePayload
}

// Returns the unmodified JSON received from the API
func (r NotificationTemplateResponse) RawJSON() string { return r.JSON.raw }
func (r *NotificationTemplateResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Template state. Defaults to `DRAFT`.
type NotificationTemplateState string

const (
	NotificationTemplateStateDraft     NotificationTemplateState = "DRAFT"
	NotificationTemplateStatePublished NotificationTemplateState = "PUBLISHED"
)

// V2 (CDS) template summary returned in list responses.
type NotificationTemplateSummary struct {
	ID string `json:"id" api:"required"`
	// Epoch milliseconds when the template was created.
	Created int64 `json:"created" api:"required"`
	// User ID of the creator.
	Creator string `json:"creator" api:"required"`
	Name    string `json:"name" api:"required"`
	// Any of "DRAFT", "PUBLISHED".
	State NotificationTemplateSummaryState `json:"state" api:"required"`
	Tags  []string                         `json:"tags" api:"required"`
	// The linked subscription (preference) topic of the published version. Omitted
	// when no topic is linked or the template has never been published.
	SubscriptionTopicID string `json:"subscription_topic_id"`
	// Alias of subscription_topic_id, provided under the same name V1 list items use
	// for the linked topic. Always carries the same value as subscription_topic_id.
	TopicID string `json:"topic_id"`
	// Epoch milliseconds of last update.
	Updated int64 `json:"updated"`
	// User ID of the last updater.
	Updater string `json:"updater"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID                  respjson.Field
		Created             respjson.Field
		Creator             respjson.Field
		Name                respjson.Field
		State               respjson.Field
		Tags                respjson.Field
		SubscriptionTopicID respjson.Field
		TopicID             respjson.Field
		Updated             respjson.Field
		Updater             respjson.Field
		ExtraFields         map[string]respjson.Field
		raw                 string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r NotificationTemplateSummary) RawJSON() string { return r.JSON.raw }
func (r *NotificationTemplateSummary) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type NotificationTemplateSummaryState string

const (
	NotificationTemplateSummaryStateDraft     NotificationTemplateSummaryState = "DRAFT"
	NotificationTemplateSummaryStatePublished NotificationTemplateSummaryState = "PUBLISHED"
)

// Request body for replacing a notification template. All fields are required,
// since `PUT` is a full replacement, except `alias`, whose omission leaves the
// existing aliases in place. Unlike `NotificationTemplateCreateRequest`,
// `notification.content` is not required to place its elements inside a channel
// block: the requirement applies to creation only, so templates already stored
// without one stay editable.
//
// The property Notification is required.
type NotificationTemplateUpdateRequestParam struct {
	// Template fields accepted in POST and PUT request bodies, nested under a
	// `notification` key.
	Notification NotificationTemplateWritePayloadParam `json:"notification,omitzero" api:"required"`
	// Template state after update. Case-insensitive input, normalized to uppercase in
	// the response. Defaults to "DRAFT".
	//
	// Any of "DRAFT", "PUBLISHED".
	State NotificationTemplateUpdateRequestState `json:"state,omitzero"`
	paramObj
}

func (r NotificationTemplateUpdateRequestParam) MarshalJSON() (data []byte, err error) {
	type shadow NotificationTemplateUpdateRequestParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *NotificationTemplateUpdateRequestParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Template state after update. Case-insensitive input, normalized to uppercase in
// the response. Defaults to "DRAFT".
type NotificationTemplateUpdateRequestState string

const (
	NotificationTemplateUpdateRequestStateDraft     NotificationTemplateUpdateRequestState = "DRAFT"
	NotificationTemplateUpdateRequestStatePublished NotificationTemplateUpdateRequestState = "PUBLISHED"
)

type NotificationTemplateVersionListResponse struct {
	Paging   shared.Paging `json:"paging" api:"required"`
	Versions []VersionNode `json:"versions" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Paging      respjson.Field
		Versions    respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r NotificationTemplateVersionListResponse) RawJSON() string { return r.JSON.raw }
func (r *NotificationTemplateVersionListResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Template fields accepted in POST and PUT request bodies, nested under a
// `notification` key.
type NotificationTemplateWritePayloadParam struct {
	// Send-time alias for this template — the value you pass as `event` to POST /send.
	// Writes accept a single alias only. Optional, with three distinct meanings. Omit
	// it to leave any existing aliases untouched. Send a string to make this the
	// template's only alias — a template that already resolved from several aliases
	// keeps just this one and the rest are detached. Send null to remove every alias
	// from the template. An alias may not be claimed by another template — doing so
	// returns 409 — and may not begin with "tenant/".
	Alias param.Opt[string] `json:"alias,omitzero"`
	NotificationTemplatePayloadParam
}

func (r NotificationTemplateWritePayloadParam) MarshalJSON() (data []byte, err error) {
	type shadow struct {
		*NotificationTemplateWritePayloadParam
		MarshalJSON bool `json:"-"` // Prevent inheriting [json.Marshaler] from the embedded field
	}
	return param.MarshalObject(r, shadow{&r, false})
}

// A version entry for a notification template.
type VersionNode struct {
	// Epoch milliseconds when this version was created.
	Created int64 `json:"created" api:"required"`
	// User ID of the version creator.
	Creator string `json:"creator" api:"required"`
	// Version identifier. One of "draft", "published:vNNN" (current published
	// version), or "vNNN" (historical version).
	Version string `json:"version" api:"required"`
	// Whether the draft has unpublished changes. Only present on the draft version.
	HasChanges bool `json:"has_changes"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Created     respjson.Field
		Creator     respjson.Field
		Version     respjson.Field
		HasChanges  respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r VersionNode) RawJSON() string { return r.JSON.raw }
func (r *VersionNode) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type NotificationListResponse struct {
	Paging shared.Paging `json:"paging" api:"required"`
	// Notification templates in this workspace.
	Results []NotificationListResponseResultUnion `json:"results" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Paging      respjson.Field
		Results     respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r NotificationListResponse) RawJSON() string { return r.JSON.raw }
func (r *NotificationListResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// NotificationListResponseResultUnion contains all possible properties and values
// from [NotificationListResponseResultNotification],
// [NotificationTemplateSummary].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
type NotificationListResponseResultUnion struct {
	ID string `json:"id"`
	// This field is from variant [NotificationListResponseResultNotification].
	CreatedAt int64 `json:"created_at"`
	// This field is from variant [NotificationListResponseResultNotification].
	EventIDs []string `json:"event_ids"`
	// This field is from variant [NotificationListResponseResultNotification].
	Routing shared.MessageRouting `json:"routing"`
	TopicID string                `json:"topic_id"`
	// This field is from variant [NotificationListResponseResultNotification].
	UpdatedAt int64 `json:"updated_at"`
	// This field is from variant [NotificationListResponseResultNotification].
	Note string `json:"note"`
	// This field is a union of [NotificationListResponseResultNotificationTags],
	// [[]string]
	Tags NotificationListResponseResultUnionTags `json:"tags"`
	// This field is from variant [NotificationListResponseResultNotification].
	Title string `json:"title"`
	// This field is from variant [NotificationTemplateSummary].
	Created int64 `json:"created"`
	// This field is from variant [NotificationTemplateSummary].
	Creator string `json:"creator"`
	// This field is from variant [NotificationTemplateSummary].
	Name string `json:"name"`
	// This field is from variant [NotificationTemplateSummary].
	State NotificationTemplateSummaryState `json:"state"`
	// This field is from variant [NotificationTemplateSummary].
	SubscriptionTopicID string `json:"subscription_topic_id"`
	// This field is from variant [NotificationTemplateSummary].
	Updated int64 `json:"updated"`
	// This field is from variant [NotificationTemplateSummary].
	Updater string `json:"updater"`
	JSON    struct {
		ID                  respjson.Field
		CreatedAt           respjson.Field
		EventIDs            respjson.Field
		Routing             respjson.Field
		TopicID             respjson.Field
		UpdatedAt           respjson.Field
		Note                respjson.Field
		Tags                respjson.Field
		Title               respjson.Field
		Created             respjson.Field
		Creator             respjson.Field
		Name                respjson.Field
		State               respjson.Field
		SubscriptionTopicID respjson.Field
		Updated             respjson.Field
		Updater             respjson.Field
		raw                 string
	} `json:"-"`
}

func (u NotificationListResponseResultUnion) AsNotification() (v NotificationListResponseResultNotification) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u NotificationListResponseResultUnion) AsNotificationTemplateSummary() (v NotificationTemplateSummary) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u NotificationListResponseResultUnion) RawJSON() string { return u.JSON.raw }

func (r *NotificationListResponseResultUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// NotificationListResponseResultUnionTags is an implicit subunion of
// [NotificationListResponseResultUnion]. NotificationListResponseResultUnionTags
// provides convenient access to the sub-properties of the union.
//
// For type safety it is recommended to directly use a variant of the
// [NotificationListResponseResultUnion].
//
// If the underlying value is not a json object, one of the following properties
// will be valid: OfStringArray]
type NotificationListResponseResultUnionTags struct {
	// This field will be present if the value is a [[]string] instead of an object.
	OfStringArray []string `json:",inline"`
	// This field is from variant [NotificationListResponseResultNotificationTags].
	Data []NotificationListResponseResultNotificationTagsData `json:"data"`
	JSON struct {
		OfStringArray respjson.Field
		Data          respjson.Field
		raw           string
	} `json:"-"`
}

func (r *NotificationListResponseResultUnionTags) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type NotificationListResponseResultNotification struct {
	ID        string `json:"id" api:"required"`
	CreatedAt int64  `json:"created_at" api:"required"`
	// Array of event IDs associated with this notification
	EventIDs  []string                                       `json:"event_ids" api:"required"`
	Routing   shared.MessageRouting                          `json:"routing" api:"required"`
	TopicID   string                                         `json:"topic_id" api:"required"`
	UpdatedAt int64                                          `json:"updated_at" api:"required"`
	Note      string                                         `json:"note"`
	Tags      NotificationListResponseResultNotificationTags `json:"tags" api:"nullable"`
	Title     string                                         `json:"title" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		CreatedAt   respjson.Field
		EventIDs    respjson.Field
		Routing     respjson.Field
		TopicID     respjson.Field
		UpdatedAt   respjson.Field
		Note        respjson.Field
		Tags        respjson.Field
		Title       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r NotificationListResponseResultNotification) RawJSON() string { return r.JSON.raw }
func (r *NotificationListResponseResultNotification) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type NotificationListResponseResultNotificationTags struct {
	Data []NotificationListResponseResultNotificationTagsData `json:"data" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r NotificationListResponseResultNotificationTags) RawJSON() string { return r.JSON.raw }
func (r *NotificationListResponseResultNotificationTags) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type NotificationListResponseResultNotificationTagsData struct {
	ID   string `json:"id" api:"required"`
	Name string `json:"name" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		Name        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r NotificationListResponseResultNotificationTagsData) RawJSON() string { return r.JSON.raw }
func (r *NotificationListResponseResultNotificationTagsData) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// NotificationGetContentResponseUnion contains all possible properties and values
// from [NotificationContentGetResponse], [NotificationGetContent].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
type NotificationGetContentResponseUnion struct {
	// This field is from variant [NotificationContentGetResponse].
	Elements []ElementWithChecksums `json:"elements"`
	// This field is from variant [NotificationContentGetResponse].
	Version string `json:"version"`
	// This field is from variant [NotificationGetContent].
	Blocks []NotificationGetContentBlock `json:"blocks"`
	// This field is from variant [NotificationGetContent].
	Channels []NotificationGetContentChannel `json:"channels"`
	// This field is from variant [NotificationGetContent].
	Checksum string `json:"checksum"`
	JSON     struct {
		Elements respjson.Field
		Version  respjson.Field
		Blocks   respjson.Field
		Channels respjson.Field
		Checksum respjson.Field
		raw      string
	} `json:"-"`
}

func (u NotificationGetContentResponseUnion) AsNotificationContentGetResponse() (v NotificationContentGetResponse) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u NotificationGetContentResponseUnion) AsNotificationGetContentResponse() (v NotificationGetContent) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u NotificationGetContentResponseUnion) RawJSON() string { return u.JSON.raw }

func (r *NotificationGetContentResponseUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type NotificationNewParams struct {
	// Request body for creating a notification template.
	NotificationTemplateCreateRequest NotificationTemplateCreateRequestParam
	IdempotencyKey                    param.Opt[string] `header:"Idempotency-Key,omitzero" json:"-"`
	XIdempotencyExpiration            param.Opt[string] `header:"x-idempotency-expiration,omitzero" json:"-"`
	paramObj
}

func (r NotificationNewParams) MarshalJSON() (data []byte, err error) {
	return shimjson.Marshal(r.NotificationTemplateCreateRequest)
}
func (r *NotificationNewParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type NotificationGetParams struct {
	// Version to retrieve. One of "draft", "published", or a version string like
	// "v001". Defaults to "published".
	Version param.Opt[string] `query:"version,omitzero" json:"-"`
	paramObj
}

// URLQuery serializes [NotificationGetParams]'s query parameters as `url.Values`.
func (r NotificationGetParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatComma,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

type NotificationListParams struct {
	// Opaque pagination cursor from a previous response. Omit for the first page.
	Cursor param.Opt[string] `query:"cursor,omitzero" json:"-"`
	// Include template notes in the response. Only applies to legacy templates.
	Notes param.Opt[bool] `query:"notes,omitzero" json:"-"`
	// Filter to templates linked to this event map ID.
	EventID param.Opt[string] `query:"event_id,omitzero" json:"-"`
	// The number of templates to return per page. Defaults to 25, with a maximum
	// of 100.
	Limit param.Opt[int64] `query:"limit,omitzero" json:"-"`
	// Comma-delimited list of tag names. Only templates carrying all of the listed
	// tags are returned. Matching is case-insensitive. Filtering is applied before
	// pagination.
	Tags param.Opt[string] `query:"tags,omitzero" json:"-"`
	paramObj
}

// URLQuery serializes [NotificationListParams]'s query parameters as `url.Values`.
func (r NotificationListParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatComma,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

type NotificationGetMetricsParams struct {
	// The end of the window, as an ISO 8601 timestamp with an offset. Must be supplied
	// together with `start`. An `end` in the future is accepted and not clamped — the
	// trailing buckets come back empty.
	End param.Opt[time.Time] `query:"end,omitzero" format:"date-time" json:"-"`
	// The length of the window, counted back from now, as an ISO 8601 duration
	// (`P30D`, `P12W`, `PT12H`). Leave it out when you send `start` and `end`:
	// combining them returns `400`. With none of the three, the window is the last 30
	// days. A malformed or non-positive duration returns `400`.
	Lookback param.Opt[string] `query:"lookback,omitzero" json:"-"`
	// The inclusive start of the window, as an ISO 8601 timestamp with an offset
	// (`2026-04-01T00:00:00Z`). Must be supplied together with `end` and be earlier
	// than it; either one alone returns `400`.
	Start param.Opt[time.Time] `query:"start,omitzero" format:"date-time" json:"-"`
	// The size of each bucket in the series. Defaults to `DAY`. `WEEK` buckets start
	// on Sunday. A fine granularity caps the window it can cover: `HOUR` spans at most
	// 7 days and `DAY` at most 90 days, and a wider window returns `400` — request a
	// coarser granularity instead. `WEEK` and `MONTH` are uncapped, subject to the
	// 1000-bucket limit on a single response.
	//
	// Any of "HOUR", "DAY", "WEEK", "MONTH".
	Granularity NotificationGetMetricsParamsGranularity `query:"granularity,omitzero" json:"-"`
	paramObj
}

// URLQuery serializes [NotificationGetMetricsParams]'s query parameters as
// `url.Values`.
func (r NotificationGetMetricsParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatComma,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

// The size of each bucket in the series. Defaults to `DAY`. `WEEK` buckets start
// on Sunday. A fine granularity caps the window it can cover: `HOUR` spans at most
// 7 days and `DAY` at most 90 days, and a wider window returns `400` — request a
// coarser granularity instead. `WEEK` and `MONTH` are uncapped, subject to the
// 1000-bucket limit on a single response.
type NotificationGetMetricsParamsGranularity string

const (
	NotificationGetMetricsParamsGranularityHour  NotificationGetMetricsParamsGranularity = "HOUR"
	NotificationGetMetricsParamsGranularityDay   NotificationGetMetricsParamsGranularity = "DAY"
	NotificationGetMetricsParamsGranularityWeek  NotificationGetMetricsParamsGranularity = "WEEK"
	NotificationGetMetricsParamsGranularityMonth NotificationGetMetricsParamsGranularity = "MONTH"
)

type NotificationListVersionsParams struct {
	// Opaque pagination cursor from a previous response. Omit for the first page.
	Cursor param.Opt[string] `query:"cursor,omitzero" json:"-"`
	// Maximum number of versions to return per page. Default 10, max 10.
	Limit param.Opt[int64] `query:"limit,omitzero" json:"-"`
	paramObj
}

// URLQuery serializes [NotificationListVersionsParams]'s query parameters as
// `url.Values`.
func (r NotificationListVersionsParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatComma,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

type NotificationPublishParams struct {
	IdempotencyKey         param.Opt[string] `header:"Idempotency-Key,omitzero" json:"-"`
	XIdempotencyExpiration param.Opt[string] `header:"x-idempotency-expiration,omitzero" json:"-"`
	// Optional request body for publishing a notification template. Omit or send an
	// empty object to publish the current draft.
	NotificationTemplatePublishRequest NotificationTemplatePublishRequestParam
	paramObj
}

func (r NotificationPublishParams) MarshalJSON() (data []byte, err error) {
	return shimjson.Marshal(r.NotificationTemplatePublishRequest)
}
func (r *NotificationPublishParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type NotificationPutContentParams struct {
	// Request body for replacing the elemental content of a notification template.
	NotificationContentPutRequest NotificationContentPutRequestParam
	paramObj
}

func (r NotificationPutContentParams) MarshalJSON() (data []byte, err error) {
	return shimjson.Marshal(r.NotificationContentPutRequest)
}
func (r *NotificationPutContentParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type NotificationPutElementParams struct {
	ID string `path:"id" api:"required" json:"-"`
	// Request body for updating a single element. Additional type-specific fields are
	// allowed.
	NotificationElementPutRequest NotificationElementPutRequestParam
	paramObj
}

func (r NotificationPutElementParams) MarshalJSON() (data []byte, err error) {
	return shimjson.Marshal(r.NotificationElementPutRequest)
}
func (r *NotificationPutElementParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type NotificationPutLocaleParams struct {
	ID string `path:"id" api:"required" json:"-"`
	// Request body for setting locale-specific content overrides. Each element
	// override must include the target element ID.
	NotificationLocalePutRequest NotificationLocalePutRequestParam
	paramObj
}

func (r NotificationPutLocaleParams) MarshalJSON() (data []byte, err error) {
	return shimjson.Marshal(r.NotificationLocalePutRequest)
}
func (r *NotificationPutLocaleParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type NotificationReplaceParams struct {
	// Request body for replacing a notification template. All fields are required,
	// since `PUT` is a full replacement, except `alias`, whose omission leaves the
	// existing aliases in place. Unlike `NotificationTemplateCreateRequest`,
	// `notification.content` is not required to place its elements inside a channel
	// block: the requirement applies to creation only, so templates already stored
	// without one stay editable.
	NotificationTemplateUpdateRequest NotificationTemplateUpdateRequestParam
	paramObj
}

func (r NotificationReplaceParams) MarshalJSON() (data []byte, err error) {
	return shimjson.Marshal(r.NotificationTemplateUpdateRequest)
}
func (r *NotificationReplaceParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type NotificationGetContentParams struct {
	// Accepts `draft`, `published`, or a version string (e.g., `v001`). Defaults to
	// `published`.
	Version param.Opt[string] `query:"version,omitzero" json:"-"`
	paramObj
}

// URLQuery serializes [NotificationGetContentParams]'s query parameters as
// `url.Values`.
func (r NotificationGetContentParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatComma,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}
