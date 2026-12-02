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

// Configure the channel providers Courier delivers through, and browse the
// provider types it supports.
//
// ProviderService contains methods and other services that help with interacting
// with the Courier API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewProviderService] method instead.
type ProviderService struct {
	Options []option.RequestOption
	// Configure the channel providers Courier delivers through, and browse the
	// provider types it supports.
	Catalog ProviderCatalogService
}

// NewProviderService generates a new service that applies the given options to
// each request. These options are applied after the parent client's options (if
// there is one), and before any request-specific options.
func NewProviderService(opts ...option.RequestOption) (r ProviderService) {
	r = ProviderService{}
	r.Options = opts
	r.Catalog = NewProviderCatalogService(opts...)
	return
}

// Configures a provider integration from a Courier provider key and its settings.
// Check the catalog endpoint for the schema each provider expects.
func (r *ProviderService) New(ctx context.Context, params ProviderNewParams, opts ...option.RequestOption) (res *Provider, err error) {
	if !param.IsOmitted(params.IdempotencyKey) {
		opts = append(opts, option.WithHeader("Idempotency-Key", fmt.Sprintf("%v", params.IdempotencyKey.Value)))
	}
	if !param.IsOmitted(params.XIdempotencyExpiration) {
		opts = append(opts, option.WithHeader("x-idempotency-expiration", fmt.Sprintf("%v", params.XIdempotencyExpiration.Value)))
	}
	opts = slices.Concat(r.Options, opts)
	path := "providers"
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, params, &res, opts...)
	return res, err
}

// Returns one configured provider by id, including its channel, provider key,
// alias, title, and current settings.
func (r *ProviderService) Get(ctx context.Context, id string, opts ...option.RequestOption) (res *Provider, err error) {
	opts = slices.Concat(r.Options, opts)
	if id == "" {
		err = errors.New("missing required id parameter")
		return nil, err
	}
	path := fmt.Sprintf("providers/%s", id)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, nil, &res, opts...)
	return res, err
}

// Replaces a provider's configuration in full, clearing any field you omit rather
// than merging it. Send the complete settings object.
func (r *ProviderService) Update(ctx context.Context, id string, body ProviderUpdateParams, opts ...option.RequestOption) (res *Provider, err error) {
	opts = slices.Concat(r.Options, opts)
	if id == "" {
		err = errors.New("missing required id parameter")
		return nil, err
	}
	path := fmt.Sprintf("providers/%s", id)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPut, path, body, &res, opts...)
	return res, err
}

// Lists the provider integrations configured in the workspace, one entry per
// channel and provider key with its alias and settings.
func (r *ProviderService) List(ctx context.Context, query ProviderListParams, opts ...option.RequestOption) (res *ProviderListResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	path := "providers"
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, query, &res, opts...)
	return res, err
}

// Deletes a provider configuration. A template that uses the provider directly
// blocks the delete with a 409. Routing strategies that name the provider block it
// only in a production environment. In any other environment the delete goes ahead
// and updates those strategies: the provider is removed from each one, and a
// strategy left with no providers is unlinked from every template that uses it and
// then archived. To keep a strategy, change it before deleting the provider.
func (r *ProviderService) Delete(ctx context.Context, id string, opts ...option.RequestOption) (err error) {
	opts = slices.Concat(r.Options, opts)
	opts = append([]option.RequestOption{option.WithHeader("Accept", "*/*")}, opts...)
	if id == "" {
		err = errors.New("missing required id parameter")
		return err
	}
	path := fmt.Sprintf("providers/%s", id)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodDelete, path, nil, nil, opts...)
	return err
}

// Applies JSON Patch (RFC 6902) operations to a provider configuration and keeps
// every field the operations don't touch. Paths address the provider as it is
// returned: /title, /alias and /settings/<key>. The operations apply in order, and
// if one fails, nothing is saved.
func (r *ProviderService) Patch(ctx context.Context, id string, body ProviderPatchParams, opts ...option.RequestOption) (res *Provider, err error) {
	opts = slices.Concat(r.Options, opts)
	if id == "" {
		err = errors.New("missing required id parameter")
		return nil, err
	}
	path := fmt.Sprintf("providers/%s", id)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPatch, path, body, &res, opts...)
	return res, err
}

// A configured provider in the workspace.
type Provider struct {
	// A unique identifier for the provider configuration.
	ID string `json:"id" api:"required"`
	// Unix timestamp (ms) of when the provider was created.
	Created int64 `json:"created" api:"required"`
	// The provider key (e.g. "sendgrid", "twilio", "slack").
	Provider string `json:"provider" api:"required"`
	// Provider-specific settings (snake_case keys on the wire). `rate_limit` is this
	// configuration's send rate limit,
	// `{ "rate": number, "period": "second" | "minute" | "hour" }`, or null for no
	// limit.
	Settings map[string]any `json:"settings" api:"required"`
	// Display title. Defaults to "Default Configuration" when not explicitly set.
	Title string `json:"title" api:"required"`
	// Optional alias for this configuration.
	Alias string `json:"alias"`
	// Unix timestamp (ms) of when the provider was last updated.
	Updated int64 `json:"updated" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		Created     respjson.Field
		Provider    respjson.Field
		Settings    respjson.Field
		Title       respjson.Field
		Alias       respjson.Field
		Updated     respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r Provider) RawJSON() string { return r.JSON.raw }
func (r *Provider) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// A provider type from the catalog. Contains the key, display name, description,
// and a `settings` object describing configuration schema fields.
type ProvidersCatalogEntry struct {
	// Courier taxonomy channel (e.g. email, push, sms, direct_message, inbox,
	// webhook).
	Channel string `json:"channel" api:"required"`
	// Short description of the provider.
	Description string `json:"description" api:"required"`
	// Human-readable display name.
	Name string `json:"name" api:"required"`
	// The provider key (e.g. "sendgrid", "twilio").
	Provider string `json:"provider" api:"required"`
	// Map of setting field names (snake_case) to their schema descriptors. Each
	// descriptor has `type` and `required`. Empty when the provider has no
	// configurable schema.
	Settings map[string]ProvidersCatalogEntrySetting `json:"settings" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Channel     respjson.Field
		Description respjson.Field
		Name        respjson.Field
		Provider    respjson.Field
		Settings    respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ProvidersCatalogEntry) RawJSON() string { return r.JSON.raw }
func (r *ProvidersCatalogEntry) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Describes a single configuration field in the provider catalog.
type ProvidersCatalogEntrySetting struct {
	// Whether this field is required when configuring the provider.
	Required bool `json:"required" api:"required"`
	// The field's data type (e.g. "string", "boolean", "enum").
	Type string `json:"type" api:"required"`
	// Allowed values when `type` is "enum".
	Values []string `json:"values"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Required    respjson.Field
		Type        respjson.Field
		Values      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ProvidersCatalogEntrySetting) RawJSON() string { return r.JSON.raw }
func (r *ProvidersCatalogEntrySetting) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Paginated list of provider configurations.
type ProviderListResponse struct {
	Paging  shared.Paging `json:"paging" api:"required"`
	Results []Provider    `json:"results" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Paging      respjson.Field
		Results     respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ProviderListResponse) RawJSON() string { return r.JSON.raw }
func (r *ProviderListResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ProviderNewParams struct {
	// The provider key identifying the type (e.g. "sendgrid", "twilio"). Must be a
	// known Courier provider — see the catalog endpoint for valid keys.
	Provider string `json:"provider" api:"required"`
	// Optional alias for this configuration.
	Alias param.Opt[string] `json:"alias,omitzero"`
	// Optional display title. Omit to use "Default Configuration".
	Title                  param.Opt[string] `json:"title,omitzero"`
	IdempotencyKey         param.Opt[string] `header:"Idempotency-Key,omitzero" json:"-"`
	XIdempotencyExpiration param.Opt[string] `header:"x-idempotency-expiration,omitzero" json:"-"`
	// Provider-specific settings (snake_case keys). Defaults to an empty object when
	// omitted. Use the catalog endpoint to discover required fields for a given
	// provider — omitting a required field returns a 400 validation error. Set
	// `rate_limit` to cap this configuration's send rate:
	// `{ "rate": <number greater than 0>, "period": "second" | "minute" | "hour" }`,
	// e.g. `{ "rate": 0.5, "period": "minute" }` for one send every 2 minutes. The
	// interval between sends (`period` divided by `rate`) must be from 1 millisecond
	// to 12 hours, otherwise the request returns a 400 `InvalidRateLimit` error. The
	// limit applies per configuration and per environment (a test-environment
	// configuration has its own limit). Sends above the rate are queued, not dropped,
	// and changes take up to 60 seconds to apply. It has no effect on observability or
	// CDP integrations, which do not send messages. Omit it or set it to null for no
	// limit.
	Settings map[string]any `json:"settings,omitzero"`
	paramObj
}

func (r ProviderNewParams) MarshalJSON() (data []byte, err error) {
	type shadow ProviderNewParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *ProviderNewParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ProviderUpdateParams struct {
	// The provider key identifying the type. Required on every request because it
	// selects the provider-specific settings schema for validation.
	Provider string `json:"provider" api:"required"`
	// Updated alias. Omit to clear.
	Alias param.Opt[string] `json:"alias,omitzero"`
	// Updated display title.
	Title param.Opt[string] `json:"title,omitzero"`
	// Provider-specific settings (snake_case keys). Replaces the full settings object
	// — omitted settings fields are removed. Use the catalog endpoint to check
	// required fields. Set `rate_limit` to cap this configuration's send rate:
	// `{ "rate": <number greater than 0>, "period": "second" | "minute" | "hour" }`,
	// e.g. `{ "rate": 0.5, "period": "minute" }` for one send every 2 minutes. The
	// interval between sends (`period` divided by `rate`) must be from 1 millisecond
	// to 12 hours, otherwise the request returns a 400 `InvalidRateLimit` error. The
	// limit applies per configuration and per environment (a test-environment
	// configuration has its own limit). Sends above the rate are queued, not dropped,
	// and changes take up to 60 seconds to apply. It has no effect on observability or
	// CDP integrations, which do not send messages. Omitting `rate_limit` or setting
	// it to null removes any existing limit, including one set in Studio.
	Settings map[string]any `json:"settings,omitzero"`
	paramObj
}

func (r ProviderUpdateParams) MarshalJSON() (data []byte, err error) {
	type shadow ProviderUpdateParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *ProviderUpdateParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ProviderListParams struct {
	// Opaque cursor for fetching the next page.
	Cursor param.Opt[string] `query:"cursor,omitzero" json:"-"`
	paramObj
}

// URLQuery serializes [ProviderListParams]'s query parameters as `url.Values`.
func (r ProviderListParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatComma,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

type ProviderPatchParams struct {
	// Operations to apply, in order. Paths address the provider as it is returned:
	// `/title`, `/alias`, `/provider`, and `/settings/<key>` with the snake_case
	// setting keys, including nested paths such as `/settings/rate_limit/rate`. If any
	// operation fails, for example a `test`, nothing is saved and the request returns
	// a 400. The result can't change `provider`, remove `title`, or add other
	// top-level fields. Removing `/alias` clears it.
	Patch []ProviderPatchParamsPatch `json:"patch,omitzero" api:"required"`
	paramObj
}

func (r ProviderPatchParams) MarshalJSON() (data []byte, err error) {
	type shadow ProviderPatchParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *ProviderPatchParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// One JSON Patch (RFC 6902) operation.
//
// The properties Op, Path are required.
type ProviderPatchParamsPatch struct {
	// The operation to perform.
	//
	// Any of "add", "remove", "replace", "move", "copy", "test".
	Op string `json:"op,omitzero" api:"required"`
	// JSON Pointer to the field to operate on, such as `/settings/api_key`.
	Path string `json:"path" api:"required"`
	// JSON Pointer to the source field for `move` and `copy`.
	From param.Opt[string] `json:"from,omitzero"`
	// The value for `add`, `replace` and `test`. Any JSON value.
	Value any `json:"value,omitzero"`
	paramObj
}

func (r ProviderPatchParamsPatch) MarshalJSON() (data []byte, err error) {
	type shadow ProviderPatchParamsPatch
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *ProviderPatchParamsPatch) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[ProviderPatchParamsPatch](
		"op", "add", "remove", "replace", "move", "copy", "test",
	)
}
