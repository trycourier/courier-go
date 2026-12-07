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

// Define filter-based groups whose membership Courier recalculates as user
// profiles change.
//
// AudienceService contains methods and other services that help with interacting
// with the Courier API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewAudienceService] method instead.
type AudienceService struct {
	Options []option.RequestOption
}

// NewAudienceService generates a new service that applies the given options to
// each request. These options are applied after the parent client's options (if
// there is one), and before any request-specific options.
func NewAudienceService(opts ...option.RequestOption) (r AudienceService) {
	r = AudienceService{}
	r.Options = opts
	return
}

// Returns one audience with its name, description, and the filter and AND or OR
// operator that decide which users belong to it.
func (r *AudienceService) Get(ctx context.Context, audienceID string, opts ...option.RequestOption) (res *Audience, err error) {
	opts = slices.Concat(r.Options, opts)
	if audienceID == "" {
		err = errors.New("missing required audience_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("audiences/%s", audienceID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, nil, &res, opts...)
	return res, err
}

// Creates or replaces an audience from a filter and an AND or OR operator.
// Membership recalculates automatically as profiles change.
func (r *AudienceService) Update(ctx context.Context, audienceID string, body AudienceUpdateParams, opts ...option.RequestOption) (res *AudienceUpdateResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if audienceID == "" {
		err = errors.New("missing required audience_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("audiences/%s", audienceID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPut, path, body, &res, opts...)
	return res, err
}

// Returns the audiences in the workspace with paging. Audiences are filter-based
// groups that recalculate as user profiles change.
func (r *AudienceService) List(ctx context.Context, query AudienceListParams, opts ...option.RequestOption) (res *AudienceListResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	path := "audiences"
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, query, &res, opts...)
	return res, err
}

// Deletes an audience permanently, so update any caller sending to it by audience
// id first. Those sends fail once the audience is gone.
func (r *AudienceService) Delete(ctx context.Context, audienceID string, opts ...option.RequestOption) (err error) {
	opts = slices.Concat(r.Options, opts)
	opts = append([]option.RequestOption{option.WithHeader("Accept", "*/*")}, opts...)
	if audienceID == "" {
		err = errors.New("missing required audience_id parameter")
		return err
	}
	path := fmt.Sprintf("audiences/%s", audienceID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodDelete, path, nil, nil, opts...)
	return err
}

// Returns the users currently matching an audience filter, with paging. Membership
// is recalculated, so results shift as profiles change.
func (r *AudienceService) ListMembers(ctx context.Context, audienceID string, query AudienceListMembersParams, opts ...option.RequestOption) (res *AudienceListMembersResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if audienceID == "" {
		err = errors.New("missing required audience_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("audiences/%s/members", audienceID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, query, &res, opts...)
	return res, err
}

type Audience struct {
	// A unique identifier representing the audience_id
	ID        string `json:"id" api:"required"`
	CreatedAt string `json:"created_at" api:"required"`
	// A description of the audience
	Description string `json:"description" api:"required"`
	// The name of the audience
	Name      string `json:"name" api:"required"`
	UpdatedAt string `json:"updated_at" api:"required"`
	// The audience's filter: a group of rules (`operator` and `filters`), or a single
	// condition (`operator`, `path` and `value`).
	Filter shared.AudienceFilterConfig `json:"filter" api:"nullable"`
	// The logical operator (AND/OR) combining the top-level `filter.filters`.
	// Convenience alias for `filter.operator`.
	//
	// Any of "AND", "OR".
	Operator AudienceOperator `json:"operator"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		CreatedAt   respjson.Field
		Description respjson.Field
		Name        respjson.Field
		UpdatedAt   respjson.Field
		Filter      respjson.Field
		Operator    respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r Audience) RawJSON() string { return r.JSON.raw }
func (r *Audience) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The logical operator (AND/OR) combining the top-level `filter.filters`.
// Convenience alias for `filter.operator`.
type AudienceOperator string

const (
	AudienceOperatorAnd AudienceOperator = "AND"
	AudienceOperatorOr  AudienceOperator = "OR"
)

type AudienceUpdateResponse struct {
	Audience Audience `json:"audience" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Audience    respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r AudienceUpdateResponse) RawJSON() string { return r.JSON.raw }
func (r *AudienceUpdateResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AudienceListResponse struct {
	Items  []Audience    `json:"items" api:"required"`
	Paging shared.Paging `json:"paging" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Items       respjson.Field
		Paging      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r AudienceListResponse) RawJSON() string { return r.JSON.raw }
func (r *AudienceListResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AudienceListMembersResponse struct {
	Items  []AudienceListMembersResponseItem `json:"items" api:"required"`
	Paging shared.Paging                     `json:"paging" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Items       respjson.Field
		Paging      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r AudienceListMembersResponse) RawJSON() string { return r.JSON.raw }
func (r *AudienceListMembersResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AudienceListMembersResponseItem struct {
	AddedAt         string `json:"added_at" api:"required"`
	AudienceID      string `json:"audience_id" api:"required"`
	AudienceVersion int64  `json:"audience_version" api:"required"`
	MemberID        string `json:"member_id" api:"required"`
	Reason          string `json:"reason" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		AddedAt         respjson.Field
		AudienceID      respjson.Field
		AudienceVersion respjson.Field
		MemberID        respjson.Field
		Reason          respjson.Field
		ExtraFields     map[string]respjson.Field
		raw             string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r AudienceListMembersResponseItem) RawJSON() string { return r.JSON.raw }
func (r *AudienceListMembersResponseItem) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AudienceUpdateParams struct {
	// A description of the audience
	Description param.Opt[string] `json:"description,omitzero"`
	// The name of the audience
	Name param.Opt[string] `json:"name,omitzero"`
	// The logical operator (AND/OR) combining the top-level `filter.filters`.
	// Convenience alias for `filter.operator`: if set, it is applied to the top-level
	// filter group. Prefer setting `operator` directly inside `filter`.
	//
	// Any of "AND", "OR".
	Operator AudienceUpdateParamsOperator `json:"operator,omitzero"`
	// The audience's filter: a group of rules (`operator` and `filters`), or a single
	// condition (`operator`, `path` and `value`).
	Filter shared.AudienceFilterConfigParam `json:"filter,omitzero"`
	paramObj
}

func (r AudienceUpdateParams) MarshalJSON() (data []byte, err error) {
	type shadow AudienceUpdateParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *AudienceUpdateParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The logical operator (AND/OR) combining the top-level `filter.filters`.
// Convenience alias for `filter.operator`: if set, it is applied to the top-level
// filter group. Prefer setting `operator` directly inside `filter`.
type AudienceUpdateParamsOperator string

const (
	AudienceUpdateParamsOperatorAnd AudienceUpdateParamsOperator = "AND"
	AudienceUpdateParamsOperatorOr  AudienceUpdateParamsOperator = "OR"
)

type AudienceListParams struct {
	// A unique identifier that allows for fetching the next set of audiences
	Cursor param.Opt[string] `query:"cursor,omitzero" json:"-"`
	paramObj
}

// URLQuery serializes [AudienceListParams]'s query parameters as `url.Values`.
func (r AudienceListParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatComma,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

type AudienceListMembersParams struct {
	// A unique identifier that allows for fetching the next set of members
	Cursor param.Opt[string] `query:"cursor,omitzero" json:"-"`
	paramObj
}

// URLQuery serializes [AudienceListMembersParams]'s query parameters as
// `url.Values`.
func (r AudienceListMembersParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatComma,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}
