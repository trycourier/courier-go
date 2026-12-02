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
)

func TestUserTokenGet(t *testing.T) {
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
	_, err := client.Users.Tokens.Get(
		context.TODO(),
		"token",
		courier.UserTokenGetParams{
			UserID: "user_id",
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

func TestUserTokenUpdate(t *testing.T) {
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
	err := client.Users.Tokens.Update(
		context.TODO(),
		"token",
		courier.UserTokenUpdateParams{
			UserID: "user_id",
			Patch: []courier.UserTokenUpdateParamsPatch{{
				Op:   "replace",
				Path: "/expiry_date",
				Value: courier.UserTokenUpdateParamsPatchValueUnion{
					OfString: courier.String("2024-12-31T00:00:00.000Z"),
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

func TestUserTokenList(t *testing.T) {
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
	_, err := client.Users.Tokens.List(context.TODO(), "user_id")
	if err != nil {
		var apierr *courier.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestUserTokenDelete(t *testing.T) {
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
	err := client.Users.Tokens.Delete(
		context.TODO(),
		"token",
		courier.UserTokenDeleteParams{
			UserID: "user_id",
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

func TestUserTokenAddMultiple(t *testing.T) {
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
	err := client.Users.Tokens.AddMultiple(
		context.TODO(),
		"user_id",
		courier.UserTokenAddMultipleParams{
			Tokens: []courier.UserTokenParam{{
				Token:       "token",
				ProviderKey: courier.UserTokenProviderKeyFirebaseFcm,
				Device: courier.UserTokenDeviceParam{
					AdID:         courier.String("ad_id"),
					AppID:        courier.String("app_id"),
					DeviceID:     courier.String("device_id"),
					Manufacturer: courier.String("manufacturer"),
					Model:        courier.String("model"),
					Platform:     courier.String("platform"),
				},
				ExpiryDate: courier.UserTokenExpiryDateUnionParam{
					OfString: courier.String("string"),
				},
				Properties: map[string]any{},
				Tracking: courier.UserTokenTrackingParam{
					IP:        courier.String("ip"),
					Lat:       courier.String("lat"),
					Long:      courier.String("long"),
					OsVersion: courier.String("os_version"),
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

func TestUserTokenAddSingleWithOptionalParams(t *testing.T) {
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
	err := client.Users.Tokens.AddSingle(
		context.TODO(),
		"token",
		courier.UserTokenAddSingleParams{
			UserID:      "user_id",
			ProviderKey: courier.UserTokenAddSingleParamsProviderKeyFirebaseFcm,
			Device: courier.UserTokenAddSingleParamsDevice{
				AdID:         courier.String("ad_id"),
				AppID:        courier.String("com.example.app"),
				DeviceID:     courier.String("device_id"),
				Manufacturer: courier.String("manufacturer"),
				Model:        courier.String("model"),
				Platform:     courier.String("platform"),
			},
			ExpiryDate: courier.UserTokenAddSingleParamsExpiryDateUnion{
				OfString: courier.String("string"),
			},
			Properties: map[string]any{},
			Tracking: courier.UserTokenAddSingleParamsTracking{
				IP:        courier.String("ip"),
				Lat:       courier.String("lat"),
				Long:      courier.String("long"),
				OsVersion: courier.String("os_version"),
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
