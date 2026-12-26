package buildkit

import (
	"context"
	"crypto/ed25519"
	"encoding/base64"
	"errors"
	"net"
	"strings"
	"testing"
	"time"

	"github.com/moby/buildkit/session"
	"github.com/moby/buildkit/session/auth"
	"github.com/moby/buildkit/util/grpcerrors"
	"golang.org/x/crypto/nacl/sign"
	"golang.org/x/sync/errgroup"
	"google.golang.org/grpc/codes"

	"github.com/wyrd-company/devcontainer-builder/pkg/registryauth"
)

func sessionCredentials(t *testing.T, creds RegistryAuth, host string) (*auth.CredentialsResponse, error) {
	t.Helper()
	server, ok := newSessionAuth(creds).(auth.AuthServer)
	if !ok {
		t.Fatal("session attachable is not an auth server")
	}
	return server.Credentials(context.Background(), &auth.CredentialsRequest{Host: host})
}

func TestSessionAuth_AnswersWithRegistryCredentials(t *testing.T) {
	creds := registryauth.New(dockerConfig(t, `{"auths":{"registry.example.test":{"auth":"`+
		base64.StdEncoding.EncodeToString([]byte("testuser:testpassword"))+`"}}}`))
	resp, err := sessionCredentials(t, creds, "registry.example.test")
	if err != nil {
		t.Fatal(err)
	}
	if resp.Username != "testuser" || resp.Secret != "testpassword" {
		t.Fatalf("Credentials = %+v, want the configured credentials", resp)
	}
	resp, err = sessionCredentials(t, creds, "other.example.test")
	if err != nil || resp.Username != "" || resp.Secret != "" {
		t.Fatalf("Credentials for an unconfigured host = %+v, %v; want anonymous", resp, err)
	}
}

func TestSessionAuth_IdentityTokenIsTheSecret(t *testing.T) {
	creds := registryauth.New(dockerConfig(t, `{"auths":{"registry.example.test":{"auth":"`+
		base64.StdEncoding.EncodeToString([]byte("testuser:"))+`","identitytoken":"test-refresh-token"}}}`))
	resp, err := sessionCredentials(t, creds, "registry.example.test")
	if err != nil {
		t.Fatal(err)
	}
	if resp.Username != "" || resp.Secret != "test-refresh-token" {
		t.Fatalf("Credentials = %+v, want the identity token as the secret", resp)
	}
}

func TestSessionAuth_CredentialErrorFails(t *testing.T) {
	_, err := sessionCredentials(t, failingAuth{}, "registry.example.test")
	if err == nil || !strings.Contains(err.Error(), "credential helper failed") {
		t.Fatalf("Credentials err = %v, want the credential error", err)
	}
}

// BuildKit fetches tokens itself when the session has no token authority.
func TestSessionAuth_HasNoTokenAuthority(t *testing.T) {
	server := newSessionAuth(anonymous(t)).(auth.AuthServer)
	if _, err := server.GetTokenAuthority(context.Background(), &auth.GetTokenAuthorityRequest{Host: "registry.example.test"}); err == nil {
		t.Fatal("GetTokenAuthority succeeded, want unimplemented")
	}
}

func TestRegistryAuth_DefaultsToTheDockerConfiguration(t *testing.T) {
	t.Setenv("DOCKER_CONFIG", dockerConfig(t, `{"auths":{"registry.example.test":{"auth":"`+
		base64.StdEncoding.EncodeToString([]byte("testuser:testpassword"))+`"}}}`))
	got, err := registryAuth(SolveOptions{}).Credentials("registry.example.test")
	if err != nil {
		t.Fatal(err)
	}
	if got.Username != "testuser" || got.Password != "testpassword" {
		t.Fatalf("default Credentials = %+v, want the DOCKER_CONFIG entry", got)
	}
	explicit := anonymous(t)
	if registryAuth(SolveOptions{RegistryAuth: explicit}) != explicit {
		t.Fatal("registryAuth replaced an explicit RegistryAuth")
	}
}

// A static registry token reaches BuildKit: the session is the token
// authority for that host and FetchToken returns the token.
func TestSessionAuth_RegistryTokenOverBuildKitSession(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()
	const tokenHost = "token.example.test"
	const basicHost = "basic.example.test"
	credentials := registryauth.Static{
		tokenHost: {RegistryToken: "synthetic-registry-token"},
		basicHost: {Username: "test-user", Password: "test-password"},
	}
	bkSession, err := session.NewSession(ctx, "")
	if err != nil {
		t.Fatal(err)
	}
	bkSession.Allow(newSessionAuth(credentials))
	manager, err := session.NewManager()
	if err != nil {
		t.Fatal(err)
	}

	// Exercise the SDK's real session transport between the CLI and BuildKit.
	dcbuildConn, daemonConn := net.Pipe()
	workers, sessionCtx := errgroup.WithContext(ctx)
	workers.Go(func() error {
		return bkSession.Run(sessionCtx, func(_ context.Context, _ string, metadata map[string][]string) (net.Conn, error) {
			workers.Go(func() error {
				return manager.HandleConn(sessionCtx, daemonConn, metadata)
			})
			return dcbuildConn, nil
		})
	})
	defer func() {
		cancel()
		_ = dcbuildConn.Close()
		_ = daemonConn.Close()
		if err := workers.Wait(); err != nil {
			t.Errorf("BuildKit session: %v", err)
		}
	}()

	caller, err := manager.Get(sessionCtx, bkSession.ID(), false)
	if err != nil {
		t.Fatal(err)
	}
	authClient := auth.NewAuthClient(caller.Conn())
	authority, err := authClient.GetTokenAuthority(sessionCtx, &auth.GetTokenAuthorityRequest{Host: tokenHost, Salt: []byte("salt")})
	if err != nil || len(authority.PublicKey) != ed25519.PublicKeySize {
		t.Fatalf("GetTokenAuthority = %v, %v; want an ed25519 public key", authority, err)
	}
	payload := []byte("synthetic-payload-0123456789abcdef")
	verified, err := authClient.VerifyTokenAuthority(sessionCtx, &auth.VerifyTokenAuthorityRequest{Host: tokenHost, Salt: []byte("salt"), Payload: payload})
	if err != nil {
		t.Fatal(err)
	}
	var pub [32]byte
	copy(pub[:], authority.PublicKey)
	if got, ok := sign.Open(nil, verified.Signed, &pub); !ok || string(got) != string(payload) {
		t.Fatal("VerifyTokenAuthority did not sign the payload with the authority key")
	}
	tok, err := authClient.FetchToken(sessionCtx, &auth.FetchTokenRequest{Host: tokenHost, Scopes: []string{"repository:team/app:pull"}})
	if err != nil || tok.Token != "synthetic-registry-token" {
		t.Fatalf("FetchToken = %v, %v; want the registry token", tok, err)
	}
	creds, err := authClient.Credentials(sessionCtx, &auth.CredentialsRequest{Host: tokenHost})
	if err != nil || creds.Secret != "" {
		t.Fatalf("Credentials = %v, %v; want no secret for a token-only host", creds, err)
	}

	// BuildKit falls back to its own token fetch when there is no token authority.
	if _, err := authClient.GetTokenAuthority(sessionCtx, &auth.GetTokenAuthorityRequest{Host: basicHost}); grpcerrors.Code(err) != codes.Unimplemented {
		t.Fatalf("GetTokenAuthority for a basic-auth host = %v, want Unimplemented", err)
	}
	creds, err = authClient.Credentials(sessionCtx, &auth.CredentialsRequest{Host: basicHost})
	if err != nil || creds.Username != "test-user" || creds.Secret != "test-password" {
		t.Fatalf("Credentials after Unimplemented = %v, %v; want configured basic credentials", creds, err)
	}
}

func TestWithCredentialError_KeepsTheSourceErrorTyped(t *testing.T) {
	sentinel := errors.New("synthetic credential source failure")
	session := newSessionAuth(sentinelAuth{sentinel})
	server, ok := session.(auth.AuthServer)
	if !ok {
		t.Fatal("session attachable is not an auth server")
	}
	if _, err := server.Credentials(context.Background(), &auth.CredentialsRequest{Host: "registry.example.test"}); !errors.Is(err, sentinel) {
		t.Fatalf("Credentials err = %v, want the source error", err)
	}
	solve := errors.New("failed to solve: synthetic")
	err := withCredentialError(solve, session)
	if !errors.Is(err, sentinel) || !errors.Is(err, solve) || err.Error() != solve.Error() {
		t.Fatalf("withCredentialError = %v, want the solve message wrapping both errors", err)
	}
}

func TestWithCredentialError_KeepsOtherErrorsUnchanged(t *testing.T) {
	session := newSessionAuth(anonymous(t))
	solve := errors.New("failed to solve: synthetic")
	if err := withCredentialError(solve, session); err != solve {
		t.Fatalf("withCredentialError = %v, want the solve error itself", err)
	}
	if err := withCredentialError(nil, session); err != nil {
		t.Fatalf("withCredentialError(nil) = %v, want nil", err)
	}
}

type sentinelAuth struct{ err error }

func (a sentinelAuth) Credentials(string) (registryauth.Credentials, error) {
	return registryauth.Credentials{}, a.err
}
func (a sentinelAuth) EngineAuth(string) (string, error) { return "", a.err }
