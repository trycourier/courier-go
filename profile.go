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
	"github.com/trycourier/courier-go/v4/packages/respjson"
	"github.com/trycourier/courier-go/v4/shared"
)

// Store the contact information Courier delivers to for each user — email, phone
// number, push tokens, and any custom data you send to.
//
// ProfileService contains methods and other services that help with interacting
// with the Courier API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewProfileService] method instead.
type ProfileService struct {
	Options []option.RequestOption
	// Store the contact information Courier delivers to for each user — email, phone
	// number, push tokens, and any custom data you send to.
	Lists ProfileListService
}

// NewProfileService generates a new service that applies the given options to each
// request. These options are applied after the parent client's options (if there
// is one), and before any request-specific options.
func NewProfileService(opts ...option.RequestOption) (r ProfileService) {
	r = ProfileService{}
	r.Options = opts
	r.Lists = NewProfileListService(opts...)
	return
}

// Merges the supplied values into a user's profile, creating it if absent and
// leaving any key you omit untouched. Prefer this for everyday writes.
func (r *ProfileService) New(ctx context.Context, userID string, params ProfileNewParams, opts ...option.RequestOption) (res *ProfileNewResponse, err error) {
	if !param.IsOmitted(params.IdempotencyKey) {
		opts = append(opts, option.WithHeader("Idempotency-Key", fmt.Sprintf("%v", params.IdempotencyKey.Value)))
	}
	if !param.IsOmitted(params.XIdempotencyExpiration) {
		opts = append(opts, option.WithHeader("x-idempotency-expiration", fmt.Sprintf("%v", params.XIdempotencyExpiration.Value)))
	}
	opts = slices.Concat(r.Options, opts)
	if userID == "" {
		err = errors.New("missing required user_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("profiles/%s", userID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, params, &res, opts...)
	return res, err
}

// Returns a user's stored profile, including the email address, phone number, and
// push tokens Courier can reach them on. `preferences` holds the legacy
// per-notification and per-category preferences, which sends still apply. For
// subscription topic preferences, use `GET /users/{user_id}/preferences`.
func (r *ProfileService) Get(ctx context.Context, userID string, opts ...option.RequestOption) (res *ProfileGetResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if userID == "" {
		err = errors.New("missing required user_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("profiles/%s", userID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, nil, &res, opts...)
	return res, err
}

// Applies a JSON Patch to a user profile, adding, removing, or replacing
// individual fields without sending the whole object.
func (r *ProfileService) Update(ctx context.Context, userID string, body ProfileUpdateParams, opts ...option.RequestOption) (err error) {
	opts = slices.Concat(r.Options, opts)
	opts = append([]option.RequestOption{option.WithHeader("Accept", "*/*")}, opts...)
	if userID == "" {
		err = errors.New("missing required user_id parameter")
		return err
	}
	path := fmt.Sprintf("profiles/%s", userID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPatch, path, body, nil, opts...)
	return err
}

// Deletes a user's profile and stored contact details. List subscriptions and
// preferences are separate resources, so remove those too if required.
func (r *ProfileService) Delete(ctx context.Context, userID string, opts ...option.RequestOption) (err error) {
	opts = slices.Concat(r.Options, opts)
	opts = append([]option.RequestOption{option.WithHeader("Accept", "*/*")}, opts...)
	if userID == "" {
		err = errors.New("missing required user_id parameter")
		return err
	}
	path := fmt.Sprintf("profiles/%s", userID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodDelete, path, nil, nil, opts...)
	return err
}

// Overwrites a user profile in full, removing any key absent from the request
// body. Use the patch endpoint when changing a single field. The legacy
// `preferences` are kept apart from `profile` on the user's record, so a replace
// leaves them unchanged.
func (r *ProfileService) Replace(ctx context.Context, userID string, body ProfileReplaceParams, opts ...option.RequestOption) (res *ProfileReplaceResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if userID == "" {
		err = errors.New("missing required user_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("profiles/%s", userID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPut, path, body, &res, opts...)
	return res, err
}

// The property ListID is required.
type SubscribeToListsRequestItemParam struct {
	ListID      string                           `json:"listId" api:"required"`
	Preferences shared.RecipientPreferencesParam `json:"preferences,omitzero"`
	paramObj
}

func (r SubscribeToListsRequestItemParam) MarshalJSON() (data []byte, err error) {
	type shadow SubscribeToListsRequestItemParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *SubscribeToListsRequestItemParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ProfileNewResponse struct {
	// Any of "SUCCESS".
	Status ProfileNewResponseStatus `json:"status" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Status      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ProfileNewResponse) RawJSON() string { return r.JSON.raw }
func (r *ProfileNewResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ProfileNewResponseStatus string

const (
	ProfileNewResponseStatusSuccess ProfileNewResponseStatus = "SUCCESS"
)

type ProfileGetResponse struct {
	Profile map[string]any `json:"profile" api:"required"`
	// The legacy per-notification and per-category preferences: an object with
	// `notifications` (keyed by notification template ID) and `categories` (keyed by
	// category ID), or `{}` when none are set. Sends still apply them, and replacing
	// the profile leaves them unchanged. Subscription topic preferences are at
	// `GET /users/{user_id}/preferences`.
	Preferences shared.RecipientPreferences `json:"preferences" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Profile     respjson.Field
		Preferences respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ProfileGetResponse) RawJSON() string { return r.JSON.raw }
func (r *ProfileGetResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ProfileReplaceResponse struct {
	// Any of "SUCCESS".
	Status ProfileReplaceResponseStatus `json:"status" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Status      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ProfileReplaceResponse) RawJSON() string { return r.JSON.raw }
func (r *ProfileReplaceResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ProfileReplaceResponseStatus string

const (
	ProfileReplaceResponseStatusSuccess ProfileReplaceResponseStatus = "SUCCESS"
)

type ProfileNewParams struct {
	Profile                map[string]any    `json:"profile,omitzero" api:"required"`
	IdempotencyKey         param.Opt[string] `header:"Idempotency-Key,omitzero" json:"-"`
	XIdempotencyExpiration param.Opt[string] `header:"x-idempotency-expiration,omitzero" json:"-"`
	paramObj
}

func (r ProfileNewParams) MarshalJSON() (data []byte, err error) {
	type shadow ProfileNewParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *ProfileNewParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ProfileUpdateParams struct {
	// List of patch operations to apply to the profile.
	Patch []ProfileUpdateParamsPatch `json:"patch,omitzero" api:"required"`
	paramObj
}

func (r ProfileUpdateParams) MarshalJSON() (data []byte, err error) {
	type shadow ProfileUpdateParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *ProfileUpdateParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// One JSON Patch (RFC 6902) operation.
//
// The properties Op, Path are required.
type ProfileUpdateParamsPatch struct {
	// The operation to perform: `add`, `remove`, `replace`, `move`, `copy` or `test`.
	Op string `json:"op" api:"required"`
	// The JSON Pointer to the part of the profile to operate on, such as `/email`.
	Path string `json:"path" api:"required"`
	// The JSON Pointer to copy or move from, for `move` and `copy`.
	From param.Opt[string] `json:"from,omitzero"`
	// The value for `add`, `replace` and `test`, as any JSON value: a string, number,
	// boolean, object, array or null. `remove`, `move` and `copy` take no value.
	Value any `json:"value,omitzero"`
	paramObj
}

func (r ProfileUpdateParamsPatch) MarshalJSON() (data []byte, err error) {
	type shadow ProfileUpdateParamsPatch
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *ProfileUpdateParamsPatch) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ProfileReplaceParams struct {
	Profile map[string]any `json:"profile,omitzero" api:"required"`
	paramObj
}

func (r ProfileReplaceParams) MarshalJSON() (data []byte, err error) {
	type shadow ProfileReplaceParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *ProfileReplaceParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}
