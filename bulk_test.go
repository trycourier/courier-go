// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package courier_test

import (
	"context"
	"errors"
	"os"
	"testing"

	"github.com/trycourier/courier-go/v4"
	"github.com/trycourier/courier-go/v4/internal/testutil"
	"github.com/trycourier/courier-go/v4/option"
	"github.com/trycourier/courier-go/v4/shared"
)

func TestBulkAddUsers(t *testing.T) {
	t.Skip("Mock server tests are disabled")
	baseURL := "http://localhost:4010"
	if envURL, ok := os.LookupEnv("TEST_API_BASE_URL"); ok {
		baseURL = envURL
	}
	if !testutil.CheckTestServer(t, baseURL) {
		return
	}
	client := courier.NewClient(
		option.WithBaseURL(baseURL),
		option.WithAPIKey("My API Key"),
	)
	err := client.Bulk.AddUsers(
		context.TODO(),
		"job_id",
		courier.BulkAddUsersParams{
			Users: []courier.InboundBulkMessageUserParam{{
				Data: map[string]any{
					"name": "Jane",
				},
				Preferences: shared.RecipientPreferencesParam{
					Categories: map[string]shared.NotificationPreferenceDetailsParam{
						"foo": {
							Status: shared.PreferenceStatusOptedIn,
							ChannelPreferences: []shared.ChannelPreferenceParam{{
								Channel: shared.ChannelClassificationDirectMessage,
							}},
							Rules: []shared.RuleParam{{
								Until: "until",
								Start: courier.String("start"),
							}},
						},
					},
					Notifications: map[string]shared.NotificationPreferenceDetailsParam{
						"foo": {
							Status: shared.PreferenceStatusOptedIn,
							ChannelPreferences: []shared.ChannelPreferenceParam{{
								Channel: shared.ChannelClassificationDirectMessage,
							}},
							Rules: []shared.RuleParam{{
								Until: "until",
								Start: courier.String("start"),
							}},
						},
					},
				},
				Profile: map[string]any{
					"email": "bar",
				},
				Recipient: courier.String("user_abc"),
				To: shared.UserRecipientParam{
					AccountID: courier.String("account_id"),
					Context: shared.MessageContextParam{
						TenantID: courier.String("tenant_id"),
					},
					Data: map[string]any{
						"foo": "bar",
					},
					Email:       courier.String("email"),
					ListID:      courier.String("list_id"),
					Locale:      courier.String("locale"),
					PhoneNumber: courier.String("phone_number"),
					Preferences: shared.UserRecipientPreferencesParam{
						Notifications: map[string]shared.PreferenceParam{
							"foo": {
								Status: shared.PreferenceStatusOptedIn,
								ChannelPreferences: []shared.ChannelPreferenceParam{{
									Channel: shared.ChannelClassificationDirectMessage,
								}},
								Rules: []shared.RuleParam{{
									Until: "until",
									Start: courier.String("start"),
								}},
								Source: shared.PreferenceSourceSubscription,
							},
						},
						Categories: map[string]shared.PreferenceParam{
							"foo": {
								Status: shared.PreferenceStatusOptedIn,
								ChannelPreferences: []shared.ChannelPreferenceParam{{
									Channel: shared.ChannelClassificationDirectMessage,
								}},
								Rules: []shared.RuleParam{{
									Until: "until",
									Start: courier.String("start"),
								}},
								Source: shared.PreferenceSourceSubscription,
							},
						},
						TemplateID: courier.String("templateId"),
					},
					TenantID: courier.String("tenant_id"),
					UserID:   courier.String("user_id"),
				},
			}},
		},
	)
	if err != nil {
		var apierr *courier.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestBulkNewJobWithOptionalParams(t *testing.T) {
	t.Skip("Mock server tests are disabled")
	baseURL := "http://localhost:4010"
	if envURL, ok := os.LookupEnv("TEST_API_BASE_URL"); ok {
		baseURL = envURL
	}
	if !testutil.CheckTestServer(t, baseURL) {
		return
	}
	client := courier.NewClient(
		option.WithBaseURL(baseURL),
		option.WithAPIKey("My API Key"),
	)
	_, err := client.Bulk.NewJob(context.TODO(), courier.BulkNewJobParams{
		Message: courier.InboundBulkMessageParam{
			Event: "welcome-series",
			Brand: courier.String("bnd_01kx4mrd0pfzw8wt7pn7p2fzag"),
			Content: courier.InboundBulkMessageContentUnionParam{
				OfElementalContentSugar: &shared.ElementalContentSugarParam{
					Body:  "body",
					Title: "title",
				},
			},
			Data: map[string]any{
				"campaign": "bar",
			},
			Locale: map[string]map[string]any{
				"foo": {
					"foo": "bar",
				},
			},
			Message: courier.InboundBulkMessageMessageParam{
				BrandID: courier.String("brand_id"),
				Channels: shared.MessageChannelsParam{
					"foo": shared.ChannelParam{
						BrandID: courier.String("brand_id"),
						If:      courier.String("if"),
						Metadata: shared.ChannelMetadataParam{
							Utm: shared.UtmParam{
								Campaign: courier.String("campaign"),
								Content:  courier.String("content"),
								Medium:   courier.String("medium"),
								Source:   courier.String("source"),
								Term:     courier.String("term"),
							},
						},
						Override: map[string]any{
							"foo": "bar",
						},
						Providers:     []string{"string"},
						RoutingMethod: shared.ChannelRoutingMethodAll,
						Timeouts: shared.TimeoutsParam{
							Channel:  courier.Int(0),
							Provider: courier.Int(0),
						},
					},
				},
				Content: courier.InboundBulkMessageMessageContentUnionParam{
					OfElementalContentSugar: &shared.ElementalContentSugarParam{
						Body:  "body",
						Title: "title",
					},
				},
				Data: map[string]any{
					"foo": "bar",
				},
				Metadata: courier.InboundBulkMessageMessageMetadataParam{
					Event:   courier.String("event"),
					Tags:    []string{"string"},
					TraceID: courier.String("trace_id"),
					Utm: shared.UtmParam{
						Campaign: courier.String("campaign"),
						Content:  courier.String("content"),
						Medium:   courier.String("medium"),
						Source:   courier.String("source"),
						Term:     courier.String("term"),
					},
				},
				Providers: shared.MessageProvidersParam{
					"foo": shared.MessageProvidersTypeParam{
						If: courier.String("if"),
						Metadata: shared.MetadataParam{
							Utm: shared.UtmParam{
								Campaign: courier.String("campaign"),
								Content:  courier.String("content"),
								Medium:   courier.String("medium"),
								Source:   courier.String("source"),
								Term:     courier.String("term"),
							},
						},
						Override: map[string]any{
							"foo": "bar",
						},
						Timeouts: courier.Int(0),
					},
				},
				Routing: shared.MessageRoutingParam{
					Channels: []shared.MessageRoutingChannelUnionParam{{
						OfString: courier.String("string"),
					}},
					Method: shared.MessageRoutingMethodAll,
				},
				Template: courier.String("template"),
			},
			Override: map[string]any{
				"foo": "bar",
			},
			Template: courier.String("template"),
		},
	})
	if err != nil {
		var apierr *courier.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestBulkListUsersWithOptionalParams(t *testing.T) {
	t.Skip("Mock server tests are disabled")
	baseURL := "http://localhost:4010"
	if envURL, ok := os.LookupEnv("TEST_API_BASE_URL"); ok {
		baseURL = envURL
	}
	if !testutil.CheckTestServer(t, baseURL) {
		return
	}
	client := courier.NewClient(
		option.WithBaseURL(baseURL),
		option.WithAPIKey("My API Key"),
	)
	_, err := client.Bulk.ListUsers(
		context.TODO(),
		"job_id",
		courier.BulkListUsersParams{
			Cursor: courier.String("cursor"),
		},
	)
	if err != nil {
		var apierr *courier.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestBulkGetJob(t *testing.T) {
	t.Skip("Mock server tests are disabled")
	baseURL := "http://localhost:4010"
	if envURL, ok := os.LookupEnv("TEST_API_BASE_URL"); ok {
		baseURL = envURL
	}
	if !testutil.CheckTestServer(t, baseURL) {
		return
	}
	client := courier.NewClient(
		option.WithBaseURL(baseURL),
		option.WithAPIKey("My API Key"),
	)
	_, err := client.Bulk.GetJob(context.TODO(), "job_id")
	if err != nil {
		var apierr *courier.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestBulkRunJob(t *testing.T) {
	t.Skip("Mock server tests are disabled")
	baseURL := "http://localhost:4010"
	if envURL, ok := os.LookupEnv("TEST_API_BASE_URL"); ok {
		baseURL = envURL
	}
	if !testutil.CheckTestServer(t, baseURL) {
		return
	}
	client := courier.NewClient(
		option.WithBaseURL(baseURL),
		option.WithAPIKey("My API Key"),
	)
	err := client.Bulk.RunJob(context.TODO(), "job_id")
	if err != nil {
		var apierr *courier.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}
