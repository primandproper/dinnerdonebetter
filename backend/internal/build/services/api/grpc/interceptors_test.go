package grpcapi

import (
	"bytes"
	"context"
	"slices"
	"testing"

	"github.com/primandproper/dinnerdonebetter/backend/internal/services/auth/grpc/interceptors"

	authzgrpc "github.com/primandproper/primitives-go/v3/authorization/grpc"
	platformerrors "github.com/primandproper/primitives-go/v3/errors"
	errorsgrpc "github.com/primandproper/primitives-go/v3/errors/grpc"
	loggingnoop "github.com/primandproper/primitives-go/v3/observability/logging/noop"
	metricsnoop "github.com/primandproper/primitives-go/v3/observability/metrics/noop"
	platformgrpc "github.com/primandproper/primitives-go/v3/server/grpc"

	fake "github.com/brianvoe/gofakeit/v7"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// chainUnary composes interceptors the way grpc.ChainUnaryInterceptor does: the first is outermost.
func chainUnary(chain []grpc.UnaryServerInterceptor, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) grpc.UnaryHandler {
	for _, c := range slices.Backward(chain) {
		interceptor, next := c, handler
		handler = func(ctx context.Context, req any) (any, error) {
			return interceptor(ctx, req, info, next)
		}
	}

	return handler
}

// chainStream is chainUnary for streams.
func chainStream(chain []grpc.StreamServerInterceptor, info *grpc.StreamServerInfo, handler grpc.StreamHandler) grpc.StreamHandler {
	for _, c := range slices.Backward(chain) {
		interceptor, next := c, handler
		handler = func(srv any, ss grpc.ServerStream) error {
			return interceptor(srv, ss, info, next)
		}
	}

	return handler
}

type fakeServerStream struct {
	grpc.ServerStream
	ctx context.Context
}

func (s *fakeServerStream) Context() context.Context { return s.ctx }

// internalFailure is a failure shaped the way a handler in this codebase returns one: a sentinel
// deep in a chain whose wrapping names internals, handed to PrepareAndLogGRPCStatus with a
// client-safe description.
type internalFailure struct {
	_ struct{} `json:"-"`

	sentinel    error
	internal    string
	description string
}

func newInternalFailure(t *testing.T) *internalFailure {
	t.Helper()

	return &internalFailure{
		sentinel:    platformerrors.New(fake.Sentence()),
		internal:    fake.UUID(),
		description: fake.Sentence(),
	}
}

func (f *internalFailure) err() error {
	return errorsgrpc.PrepareAndLogGRPCStatus(
		platformerrors.Wrap(f.sentinel, f.internal),
		loggingnoop.NewLogger(), nil, codes.FailedPrecondition, "%s", f.description,
	)
}

// requireNoInternalText asserts that nothing on the status a client receives carries the text the
// message channel was careful to leave out — not the message, and not any detail, however encoded.
func (f *internalFailure) requireNoInternalText(t *testing.T, err error) {
	t.Helper()

	st, ok := status.FromError(err)
	require.True(t, ok)

	assert.NotContains(t, st.Message(), f.internal)
	for _, detail := range st.Proto().GetDetails() {
		assert.False(t, bytes.Contains(detail.GetValue(), []byte(f.internal)), "a %s detail carries internal text", detail.GetTypeUrl())
	}

	decoded := errorsgrpc.DecodeErrorFromStatus(t.Context(), err)
	assert.False(t, platformerrors.Is(decoded, f.sentinel), "the sentinel chain is still reconstructable from the status")
}

func buildTestAuthInterceptor(t *testing.T) *interceptors.AuthInterceptor {
	t.Helper()

	authInterceptor, err := interceptors.ProvideAuthInterceptor(loggingnoop.NewLogger(), nil, nil, MethodPermissions())
	require.NoError(t, err)

	return authInterceptor
}

// buildServerEnforcer is the enforcer the server builds, over its real table.
func buildServerEnforcer(t *testing.T, authInterceptor *interceptors.AuthInterceptor) *authzgrpc.Enforcer {
	t.Helper()

	enforcer, err := ProvideAuthorizationEnforcer(MethodPermissionFragments(), MethodPermissionOverrides(), authInterceptor, loggingnoop.NewLogger(), metricsnoop.NewMetricsProvider(), auditOnlyAuthorization)
	require.NoError(t, err)

	return enforcer
}

func TestErrorEncodingInterceptor_leaksWithoutStripping(T *testing.T) {
	T.Parallel()

	// The reason the strip exists, pinned so it cannot quietly stop being true: asked for peer
	// detail, the encoder hands whoever is calling the whole chain, and a stock decoder reads it back.
	T.Run("the encoder alone puts the chain on the wire", func(t *testing.T) {
		t.Parallel()

		f := newInternalFailure(t)

		_, err := errorsgrpc.UnaryErrorEncodingInterceptor(errorsgrpc.WithPeerDetail())(t.Context(), nil, &grpc.UnaryServerInfo{}, func(context.Context, any) (any, error) {
			return nil, f.err()
		})
		require.Error(t, err)

		decoded := errorsgrpc.DecodeErrorFromStatus(t.Context(), err)
		assert.True(t, platformerrors.Is(decoded, f.sentinel))
		assert.Contains(t, decoded.Error(), f.internal)
	})
}

func TestBuildUnaryServerInterceptors_stripsTheEncodedChain(T *testing.T) {
	T.Parallel()

	authInterceptor := buildTestAuthInterceptor(T)
	enforcer, enforcerErr := ProvideAuthorizationEnforcer(MethodPermissionFragments(), MethodPermissionOverrides(), authInterceptor, loggingnoop.NewLogger(), metricsnoop.NewMetricsProvider(), false)
	require.NoError(T, enforcerErr)

	passthrough := func(ctx context.Context, req any, _ *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (any, error) {
		return handler(ctx, req)
	}

	chain := BuildUnaryServerInterceptors(passthrough, authInterceptor, enforcer, passthrough)

	// A method any phone may call without a session, so the failure is the handler's and not a
	// refusal from the interceptors in front of it.
	public := authInterceptor.UnauthenticatedRoutes()
	require.NotEmpty(T, public)
	info := &grpc.UnaryServerInfo{FullMethod: public[0]}

	T.Run("the chain never reaches a client", func(t *testing.T) {
		t.Parallel()

		f := newInternalFailure(t)
		_, err := chainUnary(chain, info, func(context.Context, any) (any, error) {
			return nil, f.err()
		})(t.Context(), nil)
		require.Error(t, err)

		f.requireNoInternalText(t, err)
	})

	T.Run("the code and the client-safe message are untouched", func(t *testing.T) {
		t.Parallel()

		f := newInternalFailure(t)
		_, err := chainUnary(chain, info, func(context.Context, any) (any, error) {
			return nil, f.err()
		})(t.Context(), nil)
		require.Error(t, err)

		assert.Equal(t, codes.FailedPrecondition, status.Code(err))
		assert.Equal(t, f.description, status.Convert(err).Message())
	})

	T.Run("a registered reason still reaches the client", func(t *testing.T) {
		t.Parallel()

		f := newInternalFailure(t)
		reason := errorsgrpc.ClientReason{Err: f.sentinel, Reason: fake.UUID(), Domain: fake.DomainName()}
		errorsgrpc.RegisterClientSafeReasons(reason)

		_, err := chainUnary(chain, info, func(context.Context, any) (any, error) {
			return nil, f.err()
		})(t.Context(), nil)
		require.Error(t, err)

		got, ok := errorsgrpc.ClientReasonFromStatus(err)
		require.True(t, ok)
		assert.Equal(t, reason.Reason, got.GetReason())
		assert.Equal(t, reason.Domain, got.GetDomain())

		f.requireNoInternalText(t, err)
	})

	T.Run("success is untouched", func(t *testing.T) {
		t.Parallel()

		want := fake.UUID()
		resp, err := chainUnary(chain, info, func(context.Context, any) (any, error) {
			return want, nil
		})(t.Context(), nil)
		require.NoError(t, err)
		assert.Equal(t, want, resp)
	})
}

func TestBuildStreamServerInterceptors_stripsTheEncodedChain(T *testing.T) {
	T.Parallel()

	authInterceptor := buildTestAuthInterceptor(T)
	chain := BuildStreamServerInterceptors(authInterceptor, buildServerEnforcer(T, authInterceptor))

	public := authInterceptor.UnauthenticatedRoutes()
	require.NotEmpty(T, public)
	info := &grpc.StreamServerInfo{FullMethod: public[0]}

	T.Run("the chain never reaches a client, and the code and message do", func(t *testing.T) {
		t.Parallel()

		f := newInternalFailure(t)
		err := chainStream(chain, info, func(any, grpc.ServerStream) error {
			return f.err()
		})(nil, &fakeServerStream{ctx: t.Context()})
		require.Error(t, err)

		assert.Equal(t, codes.FailedPrecondition, status.Code(err))
		assert.Equal(t, f.description, status.Convert(err).Message())
		f.requireNoInternalText(t, err)
	})
}

// TestServerInterceptors_recoverOnlyInsidePrimitivesServer pins the arrangement that let this
// server's own recovery interceptor go: primitives-go's server installs RecoveryInterceptor ahead
// of every list it is given, so these chains carry none and a panic is recovered by that one.
//
// The chains are composed here the way platformgrpc.NewGRPCServer composes them — recovery first,
// then this server's — rather than through a running server, so what is asserted is the shape and
// not a listener.
func TestServerInterceptors_recoverOnlyInsidePrimitivesServer(T *testing.T) {
	T.Parallel()

	authInterceptor := buildTestAuthInterceptor(T)

	public := authInterceptor.UnauthenticatedRoutes()
	require.NotEmpty(T, public)

	T.Run("a panicking unary handler is answered Internal", func(t *testing.T) {
		t.Parallel()

		enforcer, err := ProvideAuthorizationEnforcer(MethodPermissionFragments(), MethodPermissionOverrides(), authInterceptor, loggingnoop.NewLogger(), metricsnoop.NewMetricsProvider(), false)
		require.NoError(t, err)

		passthrough := func(ctx context.Context, req any, _ *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (any, error) {
			return handler(ctx, req)
		}

		chain := append(
			[]grpc.UnaryServerInterceptor{platformgrpc.RecoveryInterceptor(loggingnoop.NewLogger())},
			BuildUnaryServerInterceptors(passthrough, authInterceptor, enforcer, passthrough)...,
		)

		_, err = chainUnary(chain, &grpc.UnaryServerInfo{FullMethod: public[0]}, func(context.Context, any) (any, error) {
			panic(fake.Sentence())
		})(t.Context(), nil)
		require.Error(t, err)
		assert.Equal(t, codes.Internal, status.Code(err))
	})

	T.Run("a panicking stream handler is answered Internal", func(t *testing.T) {
		t.Parallel()

		chain := append(
			[]grpc.StreamServerInterceptor{platformgrpc.StreamRecoveryInterceptor(loggingnoop.NewLogger())},
			BuildStreamServerInterceptors(authInterceptor, buildServerEnforcer(T, authInterceptor))...,
		)

		err := chainStream(chain, &grpc.StreamServerInfo{FullMethod: public[0]}, func(any, grpc.ServerStream) error {
			panic(fake.Sentence())
		})(nil, &fakeServerStream{ctx: t.Context()})
		require.Error(t, err)
		assert.Equal(t, codes.Internal, status.Code(err))
	})
}
