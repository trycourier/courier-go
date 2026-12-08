// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package courier_test

import (
	"context"
	"errors"
	"os"
	"testing"
	"time"

	"github.com/trycourier/courier-go/v4"
	"github.com/trycourier/courier-go/v4/internal/testutil"
	"github.com/trycourier/courier-go/v4/option"
	"github.com/trycourier/courier-go/v4/shared"
)

func TestNotificationNewWithOptionalParams(t *testing.T) {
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
	_, err := client.Notifications.New(context.TODO(), courier.NotificationNewParams{
		NotificationTemplateCreateRequest: courier.NotificationTemplateCreateRequestParam{
			Notification: courier.NotificationTemplateWritePayloadParam{
				NotificationTemplatePayloadParam: courier.NotificationTemplatePayloadParam{
					Brand: courier.NotificationTemplatePayloadBrandParam{
						ID: "bnd_01kx4mrd0pfzw8wt7pn7p2fzag",
					},
					Content: courier.NotificationTemplateContentParam{
						Elements: []shared.ElementalNodeUnionParam{{
							OfElementalChannelNodeWithType: &shared.ElementalChannelNodeWithTypeParam{
								ElementalChannelNodeParam: shared.ElementalChannelNodeParam{
									ElementalBaseNodeParam: shared.ElementalBaseNodeParam{},
								},
								Type: "channel",
							},
						}},
						Version: "2022-01-01",
					},
					Name: "Welcome Email",
					Routing: courier.NotificationTemplatePayloadRoutingParam{
						StrategyID: "rs_01kx4h2jdafq8bk9amzvy6hbv0",
					},
					Subscription: courier.NotificationTemplatePayloadSubscriptionParam{
						TopicID: "pt_01kx4h2jdafq8bk9a26x0kvd1t",
					},
					Tags: []string{"onboarding", "welcome"},
					Email: courier.NotificationTemplateEmailParam{
						Bcc:     []string{"string"},
						Cc:      []string{"string"},
						From:    courier.String("from"),
						ReplyTo: courier.String("reply_to"),
					},
				},
				Alias: courier.String("welcome"),
			},
			State: courier.NotificationTemplateCreateRequestStateDraft,
		},
		IdempotencyKey:         courier.String("order-ORD-456-user-123"),
		XIdempotencyExpiration: courier.String("604800"),
	})
	if err != nil {
		var apierr *courier.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestNotificationGetWithOptionalParams(t *testing.T) {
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
	_, err := client.Notifications.Get(
		context.TODO(),
		"id",
		courier.NotificationGetParams{
			Version: courier.String("version"),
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

func TestNotificationListWithOptionalParams(t *testing.T) {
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
	_, err := client.Notifications.List(context.TODO(), courier.NotificationListParams{
		Cursor:  courier.String("cursor"),
		EventID: courier.String("event_id"),
		Limit:   courier.Int(1),
		Notes:   courier.Bool(true),
		Tags:    courier.String("tags"),
	})
	if err != nil {
		var apierr *courier.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestNotificationArchive(t *testing.T) {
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
	err := client.Notifications.Archive(context.TODO(), "id")
	if err != nil {
		var apierr *courier.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestNotificationGetMetricsWithOptionalParams(t *testing.T) {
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
	_, err := client.Notifications.GetMetrics(
		context.TODO(),
		"x",
		courier.NotificationGetMetricsParams{
			End:         courier.Time(time.Now()),
			Granularity: courier.NotificationGetMetricsParamsGranularityHour,
			Lookback:    courier.String("lookback"),
			Start:       courier.Time(time.Now()),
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

func TestNotificationListVersionsWithOptionalParams(t *testing.T) {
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
	_, err := client.Notifications.ListVersions(
		context.TODO(),
		"id",
		courier.NotificationListVersionsParams{
			Cursor: courier.String("cursor"),
			Limit:  courier.Int(10),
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

func TestNotificationPublishWithOptionalParams(t *testing.T) {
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
	err := client.Notifications.Publish(
		context.TODO(),
		"id",
		courier.NotificationPublishParams{
			NotificationTemplatePublishRequest: courier.NotificationTemplatePublishRequestParam{
				Version: courier.String("v321669910225"),
			},
			IdempotencyKey:         courier.String("order-ORD-456-user-123"),
			XIdempotencyExpiration: courier.String("604800"),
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

func TestNotificationPutContentWithOptionalParams(t *testing.T) {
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
	_, err := client.Notifications.PutContent(
		context.TODO(),
		"id",
		courier.NotificationPutContentParams{
			NotificationContentPutRequest: courier.NotificationContentPutRequestParam{
				Content: courier.NotificationContentPutRequestContentParam{
					Elements: []shared.ElementalNodeUnionParam{{
						OfElementalChannelNodeWithType: &shared.ElementalChannelNodeWithTypeParam{
							ElementalChannelNodeParam: shared.ElementalChannelNodeParam{
								ElementalBaseNodeParam: shared.ElementalBaseNodeParam{},
							},
							Type: "channel",
						},
					}},
					Version: "2022-01-01",
				},
				State: courier.NotificationTemplateStateDraft,
			},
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

func TestNotificationPutElementWithOptionalParams(t *testing.T) {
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
	_, err := client.Notifications.PutElement(
		context.TODO(),
		"elementId",
		courier.NotificationPutElementParams{
			ID: "id",
			NotificationElementPutRequest: courier.NotificationElementPutRequestParam{
				Type:     "text",
				Channels: []string{"string"},
				Data: map[string]any{
					"content": "bar",
				},
				If:    courier.String("if"),
				Loop:  courier.String("loop"),
				Ref:   courier.String("ref"),
				State: courier.NotificationTemplateStateDraft,
			},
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

func TestNotificationPutLocaleWithOptionalParams(t *testing.T) {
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
	_, err := client.Notifications.PutLocale(
		context.TODO(),
		"localeId",
		courier.NotificationPutLocaleParams{
			ID: "id",
			NotificationLocalePutRequest: courier.NotificationLocalePutRequestParam{
				Elements: []courier.NotificationLocalePutRequestElementParam{{
					ID:      "elem_1",
					Content: courier.String("Hola {{data.name}}."),
					Elements: []map[string]any{{
						"foo": "bar",
					}},
					Href: courier.String("href"),
					Raw: map[string]any{
						"foo": "bar",
					},
					Src:   courier.String("src"),
					Title: courier.String("title"),
				}, {
					ID:      "elem_2",
					Content: courier.String("content"),
					Elements: []map[string]any{{
						"foo": "bar",
					}},
					Href: courier.String("href"),
					Raw: map[string]any{
						"foo": "bar",
					},
					Src:   courier.String("src"),
					Title: courier.String("Bienvenido!"),
				}},
				State: courier.NotificationTemplateStateDraft,
			},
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

func TestNotificationReplaceWithOptionalParams(t *testing.T) {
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
	_, err := client.Notifications.Replace(
		context.TODO(),
		"id",
		courier.NotificationReplaceParams{
			NotificationTemplateUpdateRequest: courier.NotificationTemplateUpdateRequestParam{
				Notification: courier.NotificationTemplateWritePayloadParam{
					NotificationTemplatePayloadParam: courier.NotificationTemplatePayloadParam{
						Brand: courier.NotificationTemplatePayloadBrandParam{
							ID: "id",
						},
						Content: courier.NotificationTemplateContentParam{
							Elements: []shared.ElementalNodeUnionParam{{
								OfElementalChannelNodeWithType: &shared.ElementalChannelNodeWithTypeParam{
									ElementalChannelNodeParam: shared.ElementalChannelNodeParam{
										ElementalBaseNodeParam: shared.ElementalBaseNodeParam{},
									},
									Type: "channel",
								},
							}},
							Version: "2022-01-01",
						},
						Name: "Updated Name",
						Routing: courier.NotificationTemplatePayloadRoutingParam{
							StrategyID: "strategy_id",
						},
						Subscription: courier.NotificationTemplatePayloadSubscriptionParam{
							TopicID: "topic_id",
						},
						Tags: []string{"updated"},
						Email: courier.NotificationTemplateEmailParam{
							Bcc:     []string{"string"},
							Cc:      []string{"string"},
							From:    courier.String("from"),
							ReplyTo: courier.String("reply_to"),
						},
					},
					Alias: courier.String("alias"),
				},
				State: courier.NotificationTemplateUpdateRequestStatePublished,
			},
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

func TestNotificationGetContentWithOptionalParams(t *testing.T) {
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
	_, err := client.Notifications.GetContent(
		context.TODO(),
		"id",
		courier.NotificationGetContentParams{
			Version: courier.String("version"),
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
