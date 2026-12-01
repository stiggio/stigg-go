// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package stigg_test

import (
	"context"
	"errors"
	"os"
	"testing"

	"github.com/stiggio/stigg-go"
	"github.com/stiggio/stigg-go/internal/testutil"
	"github.com/stiggio/stigg-go/option"
)

func TestV1BetaCustomerEntityGetWithOptionalParams(t *testing.T) {
	t.Skip("Mock server tests are disabled")
	baseURL := "http://localhost:4010"
	if envURL, ok := os.LookupEnv("TEST_API_BASE_URL"); ok {
		baseURL = envURL
	}
	if !testutil.CheckTestServer(t, baseURL) {
		return
	}
	client := stigg.NewClient(
		option.WithBaseURL(baseURL),
		option.WithAPIKey("My API Key"),
	)
	_, err := client.V1Beta.Customers.Entities.Get(
		context.TODO(),
		"x",
		stigg.V1BetaCustomerEntityGetParams{
			ID:             "id",
			ResourceID:     stigg.String("resourceId"),
			XAccountID:     stigg.String("X-ACCOUNT-ID"),
			XEnvironmentID: stigg.String("X-ENVIRONMENT-ID"),
		},
	)
	if err != nil {
		var apierr *stigg.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestV1BetaCustomerEntityListWithOptionalParams(t *testing.T) {
	t.Skip("Mock server tests are disabled")
	baseURL := "http://localhost:4010"
	if envURL, ok := os.LookupEnv("TEST_API_BASE_URL"); ok {
		baseURL = envURL
	}
	if !testutil.CheckTestServer(t, baseURL) {
		return
	}
	client := stigg.NewClient(
		option.WithBaseURL(baseURL),
		option.WithAPIKey("My API Key"),
	)
	_, err := client.V1Beta.Customers.Entities.List(
		context.TODO(),
		"id",
		stigg.V1BetaCustomerEntityListParams{
			After:           stigg.String("182bd5e5-6e1a-4fe4-a799-aa6d9a6ab26e"),
			Before:          stigg.String("182bd5e5-6e1a-4fe4-a799-aa6d9a6ab26e"),
			EntityTypeID:    stigg.String("entityTypeId"),
			IncludeArchived: stigg.V1BetaCustomerEntityListParamsIncludeArchivedTrue,
			Limit:           stigg.Int(1),
			ResourceID:      stigg.String("resourceId"),
			XAccountID:      stigg.String("X-ACCOUNT-ID"),
			XEnvironmentID:  stigg.String("X-ENVIRONMENT-ID"),
		},
	)
	if err != nil {
		var apierr *stigg.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestV1BetaCustomerEntityArchiveWithOptionalParams(t *testing.T) {
	t.Skip("Mock server tests are disabled")
	baseURL := "http://localhost:4010"
	if envURL, ok := os.LookupEnv("TEST_API_BASE_URL"); ok {
		baseURL = envURL
	}
	if !testutil.CheckTestServer(t, baseURL) {
		return
	}
	client := stigg.NewClient(
		option.WithBaseURL(baseURL),
		option.WithAPIKey("My API Key"),
	)
	_, err := client.V1Beta.Customers.Entities.Archive(
		context.TODO(),
		"id",
		stigg.V1BetaCustomerEntityArchiveParams{
			IDs:            []string{"user-7f3a0c1d", "user-c4d1b2e9"},
			ResourceID:     stigg.String("resourceId"),
			XAccountID:     stigg.String("X-ACCOUNT-ID"),
			XEnvironmentID: stigg.String("X-ENVIRONMENT-ID"),
		},
	)
	if err != nil {
		var apierr *stigg.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestV1BetaCustomerEntityUnarchiveWithOptionalParams(t *testing.T) {
	t.Skip("Mock server tests are disabled")
	baseURL := "http://localhost:4010"
	if envURL, ok := os.LookupEnv("TEST_API_BASE_URL"); ok {
		baseURL = envURL
	}
	if !testutil.CheckTestServer(t, baseURL) {
		return
	}
	client := stigg.NewClient(
		option.WithBaseURL(baseURL),
		option.WithAPIKey("My API Key"),
	)
	_, err := client.V1Beta.Customers.Entities.Unarchive(
		context.TODO(),
		"id",
		stigg.V1BetaCustomerEntityUnarchiveParams{
			IDs:            []string{"user-7f3a0c1d", "user-c4d1b2e9"},
			ResourceID:     stigg.String("resourceId"),
			XAccountID:     stigg.String("X-ACCOUNT-ID"),
			XEnvironmentID: stigg.String("X-ENVIRONMENT-ID"),
		},
	)
	if err != nil {
		var apierr *stigg.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestV1BetaCustomerEntityUpsertWithOptionalParams(t *testing.T) {
	t.Skip("Mock server tests are disabled")
	baseURL := "http://localhost:4010"
	if envURL, ok := os.LookupEnv("TEST_API_BASE_URL"); ok {
		baseURL = envURL
	}
	if !testutil.CheckTestServer(t, baseURL) {
		return
	}
	client := stigg.NewClient(
		option.WithBaseURL(baseURL),
		option.WithAPIKey("My API Key"),
	)
	_, err := client.V1Beta.Customers.Entities.Upsert(
		context.TODO(),
		"id",
		stigg.V1BetaCustomerEntityUpsertParams{
			Entities: []stigg.V1BetaCustomerEntityUpsertParamsEntity{{
				ID:           "user-7f3a0c1d",
				DisplayName:  stigg.String("Jane Doe"),
				EntityTypeID: stigg.String("user"),
				Metadata: map[string]string{
					"email": "jane@acme.com",
					"role":  "admin",
				},
			}, {
				ID:           "user-c4d1b2e9",
				DisplayName:  stigg.String("John Roe"),
				EntityTypeID: stigg.String("user"),
				Metadata: map[string]string{
					"email": "john@acme.com",
				},
			}},
			ResourceID:     stigg.String("resourceId"),
			XAccountID:     stigg.String("X-ACCOUNT-ID"),
			XEnvironmentID: stigg.String("X-ENVIRONMENT-ID"),
		},
	)
	if err != nil {
		var apierr *stigg.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}
