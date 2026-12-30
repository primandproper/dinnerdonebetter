package grpcapi

import (
	"context"
	"testing"
	"time"

	"github.com/primandproper/dinnerdonebetter/backend/internal/authentication/sessions"
	"github.com/primandproper/dinnerdonebetter/backend/internal/config"

	billingpb "github.com/primandproper/platform-go/v16/billing/billingpb"
	cachecfg "github.com/primandproper/primitives-go/v3/cache/config"
	primitivesconfig "github.com/primandproper/primitives-go/v3/config"
	distributedlockcfg "github.com/primandproper/primitives-go/v3/distributedlock/config"
	idempotencycfg "github.com/primandproper/primitives-go/v3/idempotency/config"
	idempotencygrpc "github.com/primandproper/primitives-go/v3/idempotency/grpc"
	loggingnoop "github.com/primandproper/primitives-go/v3/observability/logging/noop"
	metricsnoop "github.com/primandproper/primitives-go/v3/observability/metrics/noop"
	tracingnoop "github.com/primandproper/primitives-go/v3/observability/tracing/noop"
	"github.com/primandproper/primitives-go/v3/pointer"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/grpc"
	"google.golang.org/grpc/metadata"
)

// enabledIdempotencyConfig is a memory-backed manager. That is wrong in production for the
// reason IdempotencyConfig.Enabled documents, and exactly right here: one process, one test.
func enabledIdempotencyConfig() *config.APIServiceConfig {
	return &config.APIServiceConfig{
		Idempotency: config.IdempotencyConfig{
			Enabled: true,
			Manager: idempotencycfg.Config{
				KeyPrefix:   "test.",
				Cache:       cachecfg.Config{Provider: cachecfg.ProviderMemory, Expiry: pointer.To(primitivesconfig.Duration(time.Hour))},
				Lock:        distributedlockcfg.Config{Provider: distributedlockcfg.MemoryProvider},
				TTL:         primitivesconfig.Duration(time.Hour),
				InFlightTTL: primitivesconfig.Duration(time.Minute),
			},
		},
	}
}

func withPrincipal(ctx context.Context, userID string) context.Context {
	return sessions.AttachToContext(ctx, &sessions.ContextData{
		Requester: sessions.RequesterInfo{UserID: userID},
	})
}

func withIdempotencyKey(ctx context.Context, key string) context.Context {
	return metadata.NewIncomingContext(ctx, metadata.Pairs(idempotencygrpc.MetadataKey, key))
}

func buildTestIdempotencyInterceptor(t *testing.T) grpc.UnaryServerInterceptor {
	t.Helper()

	interceptor, err := ProvideIdempotencyInterceptor(
		t.Context(),
		enabledIdempotencyConfig(),
		loggingnoop.NewLogger(),
		tracingnoop.NewTracerProvider(),
		metricsnoop.NewMetricsProvider(),
		nil,
	)
	require.NoError(t, err)

	return interceptor
}

func TestProvideIdempotencyInterceptor(T *testing.T) {
	T.Parallel()

	T.Run("replays a repeated key instead of re-running the handler", func(t *testing.T) {
		t.Parallel()

		interceptor := buildTestIdempotencyInterceptor(t)

		calls := 0
		handler := func(context.Context, any) (any, error) {
			calls++

			return &billingpb.ArchiveSubscriptionResponse{}, nil
		}

		info := &grpc.UnaryServerInfo{FullMethod: billingpb.BillingService_ArchiveSubscription_FullMethodName}
		ctx := withIdempotencyKey(withPrincipal(t.Context(), "user_1"), "key_1")

		first, err := interceptor(ctx, &billingpb.ArchiveSubscriptionRequest{}, info, handler)
		require.NoError(t, err)
		require.NotNil(t, first)

		second, err := interceptor(ctx, &billingpb.ArchiveSubscriptionRequest{}, info, handler)
		require.NoError(t, err)
		require.NotNil(t, second)

		assert.Equal(t, 1, calls, "the handler ran twice for one idempotency key")
	})

	T.Run("with a different key the handler runs again", func(t *testing.T) {
		t.Parallel()

		interceptor := buildTestIdempotencyInterceptor(t)

		calls := 0
		handler := func(context.Context, any) (any, error) {
			calls++

			return &billingpb.ArchiveSubscriptionResponse{}, nil
		}

		info := &grpc.UnaryServerInfo{FullMethod: billingpb.BillingService_ArchiveSubscription_FullMethodName}

		_, err := interceptor(withIdempotencyKey(withPrincipal(t.Context(), "user_1"), "key_1"), &billingpb.ArchiveSubscriptionRequest{}, info, handler)
		require.NoError(t, err)

		_, err = interceptor(withIdempotencyKey(withPrincipal(t.Context(), "user_1"), "key_2"), &billingpb.ArchiveSubscriptionRequest{}, info, handler)
		require.NoError(t, err)

		assert.Equal(t, 2, calls)
	})

	T.Run("with the same key from a different principal the work runs again", func(t *testing.T) {
		t.Parallel()

		interceptor := buildTestIdempotencyInterceptor(t)

		calls := 0
		handler := func(context.Context, any) (any, error) {
			calls++

			return &billingpb.ArchiveSubscriptionResponse{}, nil
		}

		info := &grpc.UnaryServerInfo{FullMethod: billingpb.BillingService_ArchiveSubscription_FullMethodName}

		first, err := interceptor(withIdempotencyKey(withPrincipal(t.Context(), "user_1"), "key_1"), &billingpb.ArchiveSubscriptionRequest{}, info, handler)
		require.NoError(t, err)

		// Each principal has a key space of its own, so a second user's key is a new one and
		// its request runs. The property that matters is that user_2 is never handed the
		// response recorded for user_1.
		second, err := interceptor(withIdempotencyKey(withPrincipal(t.Context(), "user_2"), "key_1"), &billingpb.ArchiveSubscriptionRequest{}, info, handler)
		require.NoError(t, err)
		assert.NotSame(t, first, second, "another principal's recorded response was returned")

		assert.Equal(t, 2, calls)
	})

	T.Run("with a method outside the filter the handler always runs", func(t *testing.T) {
		t.Parallel()

		interceptor := buildTestIdempotencyInterceptor(t)

		calls := 0
		handler := func(context.Context, any) (any, error) {
			calls++

			return &billingpb.ListProductsResponse{}, nil
		}

		// Reads are not idempotency-eligible: replaying them buys nothing and would serve
		// stale data for the whole TTL.
		info := &grpc.UnaryServerInfo{FullMethod: billingpb.BillingService_ListProducts_FullMethodName}
		ctx := withIdempotencyKey(withPrincipal(t.Context(), "user_1"), "key_1")

		for range 2 {
			_, err := interceptor(ctx, &billingpb.ListProductsRequest{}, info, handler)
			require.NoError(t, err)
		}

		assert.Equal(t, 2, calls)
	})

	T.Run("with no key the handler always runs", func(t *testing.T) {
		t.Parallel()

		interceptor := buildTestIdempotencyInterceptor(t)

		calls := 0
		handler := func(context.Context, any) (any, error) {
			calls++

			return &billingpb.ArchiveSubscriptionResponse{}, nil
		}

		info := &grpc.UnaryServerInfo{FullMethod: billingpb.BillingService_ArchiveSubscription_FullMethodName}
		ctx := withPrincipal(t.Context(), "user_1")

		for range 2 {
			_, err := interceptor(ctx, &billingpb.ArchiveSubscriptionRequest{}, info, handler)
			require.NoError(t, err)
		}

		assert.Equal(t, 2, calls, "a call with no key was treated as idempotent")
	})

	T.Run("when disabled the handler always runs", func(t *testing.T) {
		t.Parallel()

		interceptor, err := ProvideIdempotencyInterceptor(
			t.Context(),
			&config.APIServiceConfig{},
			loggingnoop.NewLogger(),
			tracingnoop.NewTracerProvider(),
			metricsnoop.NewMetricsProvider(),
			nil,
		)
		require.NoError(t, err)

		calls := 0
		handler := func(context.Context, any) (any, error) {
			calls++

			return &billingpb.ArchiveSubscriptionResponse{}, nil
		}

		info := &grpc.UnaryServerInfo{FullMethod: billingpb.BillingService_ArchiveSubscription_FullMethodName}
		ctx := withIdempotencyKey(withPrincipal(t.Context(), "user_1"), "key_1")

		for range 2 {
			_, err = interceptor(ctx, &billingpb.ArchiveSubscriptionRequest{}, info, handler)
			require.NoError(t, err)
		}

		assert.Equal(t, 2, calls)
	})
}
