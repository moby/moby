// Copyright 2017 Google LLC.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package internal

import (
	"context"
	"crypto/tls"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/http"
	"os"
	"time"

	"cloud.google.com/go/auth"
	"cloud.google.com/go/auth/credentials"
	"cloud.google.com/go/auth/oauth2adapt"
	"golang.org/x/oauth2"
	"google.golang.org/api/internal/cert"
	"google.golang.org/api/internal/credentialstype"
	"google.golang.org/api/internal/impersonate"

	"golang.org/x/oauth2/google"
)

const quotaProjectEnvVar = "GOOGLE_CLOUD_QUOTA_PROJECT"

// Creds returns credential information obtained from DialSettings, or if none, then
// it returns default credential information.
func Creds(ctx context.Context, ds *DialSettings) (*google.Credentials, error) {
	var creds *google.Credentials
	var err error
	if ds.IsNewAuthLibraryEnabled() {
		creds, err = credsNewAuth(ctx, ds)
	} else {
		creds, err = baseCreds(ctx, ds)
	}
	if err != nil {
		return nil, err
	}
	if ds.ImpersonationConfig != nil {
		return impersonateCredentials(ctx, creds, ds)
	}
	return creds, nil
}

// AuthCreds returns [cloud.google.com/go/auth.Credentials] based on credentials
// options provided via [option.ClientOption], including legacy oauth2/google
// options. If there are no applicable options, then it returns the result of
// [cloud.google.com/go/auth/credentials.DetectDefault].
// Note: If NoAuth is true, when [google.golang.org/api/option.WithoutAuthentication]
// is passed, then no authentication will be performed and this function will
// return nil, nil.
func AuthCreds(ctx context.Context, settings *DialSettings) (*auth.Credentials, error) {
	if settings.NoAuth {
		return nil, nil
	}
	if settings.AuthCredentials != nil {
		return settings.AuthCredentials, nil
	}
	// Support oauth2/google options
	var oauth2Creds *google.Credentials
	if settings.InternalCredentials != nil {
		oauth2Creds = settings.InternalCredentials
	} else if settings.Credentials != nil {
		oauth2Creds = settings.Credentials
	} else if settings.TokenSource != nil {
		oauth2Creds = &google.Credentials{TokenSource: settings.TokenSource}
	}
	if oauth2Creds != nil {
		return oauth2adapt.AuthCredentialsFromOauth2Credentials(oauth2Creds), nil
	}

	return detectDefaultFromDialSettings(ctx, settings)
}

// GetOAuth2Configuration determines configurations for the OAuth2 transport, which is separate from the API transport.
// The OAuth2 transport and endpoint will be configured for mTLS if applicable.
func GetOAuth2Configuration(ctx context.Context, settings *DialSettings) (string, *http.Client, error) {
	clientCertSource, err := getClientCertificateSource(settings)
	if err != nil {
		return "", nil, err
	}
	tokenURL := oAuth2Endpoint(clientCertSource)
	var oauth2Client *http.Client
	if clientCertSource != nil {
		tlsConfig := &tls.Config{
			GetClientCertificate: clientCertSource,
		}
		oauth2Client = customHTTPClient(tlsConfig)
	} else {
		oauth2Client = ContextClient(ctx)
	}
	return tokenURL, oauth2Client, nil
}

func credsNewAuth(ctx context.Context, settings *DialSettings) (*google.Credentials, error) {
	// Preserve old options behavior
	if settings.InternalCredentials != nil {
		return settings.InternalCredentials, nil
	} else if settings.Credentials != nil {
		return settings.Credentials, nil
	} else if settings.TokenSource != nil {
		return &google.Credentials{TokenSource: settings.TokenSource}, nil
	}

	if settings.AuthCredentials != nil {
		return oauth2adapt.Oauth2CredentialsFromAuthCredentials(settings.AuthCredentials), nil
	}

	creds, err := detectDefaultFromDialSettings(ctx, settings)
	if err != nil {
		return nil, err
	}
	return oauth2adapt.Oauth2CredentialsFromAuthCredentials(creds), nil
}

func contextHTTPClient(ctx context.Context) *http.Client {
	if ctx != nil {
		if hc, ok := ctx.Value(oauth2.HTTPClient).(*http.Client); ok && hc != nil {
			return hc
		}
	}
	return nil
}

func detectDefaultFromDialSettings(ctx context.Context, settings *DialSettings) (*auth.Credentials, error) {
	var useSelfSignedJWT bool
	var aud string
	var scopes []string
	// If scoped JWTs are enabled, user provided an aud, or a non-GDU universe
	// domain is configured on the client, prefer self-signed JWT so service
	// accounts never attempt a 2LO token exchange against oauth2.googleapis.com.
	if settings.EnableJwtWithScope || len(settings.Audiences) > 0 || !settings.IsUniverseDomainGDU() {
		useSelfSignedJWT = true
	}

	if len(settings.Scopes) > 0 {
		scopes = make([]string, len(settings.Scopes))
		copy(scopes, settings.Scopes)
	}
	if len(settings.Audiences) > 0 {
		aud = settings.Audiences[0]
	}
	// Only default scopes if user did not also set an audience.
	if len(settings.Scopes) == 0 && aud == "" && len(settings.DefaultScopes) > 0 {
		scopes = make([]string, len(settings.DefaultScopes))
		copy(scopes, settings.DefaultScopes)
	}
	if len(scopes) == 0 && aud == "" {
		aud = settings.DefaultAudience
	}

	credsFile, credsJSON, err := settings.GetAuthCredentialsWithTypeCheck()
	if err != nil {
		return nil, err
	}
	// Only pass Client when ctx explicitly carries an oauth2.HTTPClient;
	// leaving Client nil preserves cloud.google.com/go/auth's IsDefaultClient
	// detection (required for X.509 WIF default certificate config).
	return credentials.DetectDefault(&credentials.DetectOptions{
		Scopes:           scopes,
		Audience:         aud,
		CredentialsFile:  credsFile,
		CredentialsJSON:  credsJSON,
		UseSelfSignedJWT: useSelfSignedJWT,
		Client:           contextHTTPClient(ctx),
		Logger:           settings.Logger,
	})
}

// GetAuthCredentialsWithTypeCheck returns the credentials file path or JSON bytes
// for use with credentials.DetectOptions. When AuthCredentialsFile or
// AuthCredentialsJSON is configured, it checks that the JSON's "type" field
// matches AuthCredentialsType (reading AuthCredentialsFile once and returning
// the bytes as credsJSON to avoid re-reading the file).
func (ds *DialSettings) GetAuthCredentialsWithTypeCheck() (credsFile string, credsJSON []byte, err error) {
	if ds.AuthCredentialsFile != "" {
		b, err := os.ReadFile(ds.AuthCredentialsFile)
		if err != nil {
			return "", nil, fmt.Errorf("cannot read credentials file: %w", err)
		}
		if err := credentialstype.CheckCredentialType(b, ds.AuthCredentialsType); err != nil {
			return "", nil, err
		}
		return "", b, nil
	}
	if len(ds.AuthCredentialsJSON) > 0 {
		if err := credentialstype.CheckCredentialType(ds.AuthCredentialsJSON, ds.AuthCredentialsType); err != nil {
			return "", nil, err
		}
		return "", ds.AuthCredentialsJSON, nil
	}
	return ds.CredentialsFile, ds.CredentialsJSON, nil
}

func baseCreds(ctx context.Context, ds *DialSettings) (*google.Credentials, error) {
	if ds.InternalCredentials != nil {
		return ds.InternalCredentials, nil
	}
	if ds.Credentials != nil {
		return ds.Credentials, nil
	}
	if credsJSON, checkCredType := ds.GetAuthCredentialsJSON(); len(credsJSON) > 0 {
		return credentialsFromJSON(ctx, credsJSON, ds, checkCredType)
	}
	if credsFile, checkCredType := ds.GetAuthCredentialsFile(); credsFile != "" {
		data, err := os.ReadFile(credsFile)
		if err != nil {
			return nil, fmt.Errorf("cannot read credentials file: %v", err)
		}
		return credentialsFromJSON(ctx, data, ds, checkCredType)
	}
	if ds.TokenSource != nil {
		return &google.Credentials{TokenSource: ds.TokenSource}, nil
	}
	cred, err := google.FindDefaultCredentials(ctx, ds.GetScopes()...)
	if err != nil {
		return nil, err
	}
	if len(cred.JSON) > 0 {
		return credentialsFromJSON(ctx, cred.JSON, ds, credentialstype.Unknown)
	}
	// For GAE and GCE, the JSON is empty so return the default credentials directly.
	return cred, nil
}

// JSON key file type.
const (
	serviceAccountKey = "service_account"
)

// credentialsFromJSON returns a google.Credentials from the JSON data
//
// - A self-signed JWT flow will be executed if the following conditions are
// met:
//
//	(1) The key file or client specifies a non-GDU universe domain, OR
//	(2) At least one of the following is true AND there is no service account impersonation:
//	    (a) Scope for self-signed JWT flow is enabled
//	    (b) Audiences are explicitly provided by users
//
// - Otherwise, executes standard OAuth 2.0 flow
// More details: google.aip.dev/auth/4111
func credentialsFromJSON(ctx context.Context, data []byte, ds *DialSettings, checkCredType credentialstype.CredType) (*google.Credentials, error) {
	if checkCredType != credentialstype.Unknown {
		if err := credentialstype.CheckCredentialType(data, checkCredType); err != nil {
			return nil, err
		}
	}
	var params google.CredentialsParams
	params.Scopes = ds.GetScopes()

	tokenURL, oauth2Client, err := GetOAuth2Configuration(ctx, ds)
	if err != nil {
		return nil, err
	}
	params.TokenURL = tokenURL
	ctx = context.WithValue(ctx, oauth2.HTTPClient, oauth2Client)

	// By default, a standard OAuth 2.0 token source is created
	cred, err := google.CredentialsFromJSONWithParams(ctx, data, params)
	if err != nil {
		return nil, err
	}

	// Override the token source to use self-signed JWT if conditions are met
	isJWTFlow, err := isSelfSignedJWTFlow(data, ds)
	if err != nil {
		return nil, err
	}
	if isJWTFlow {
		ts, err := selfSignedJWTTokenSource(data, ds)
		if err != nil {
			return nil, err
		}
		cred.TokenSource = ts
	}

	return cred, err
}

func oAuth2Endpoint(clientCertSource cert.Source) string {
	if isMTLS(clientCertSource) {
		return google.MTLSTokenURL
	}
	return google.Endpoint.TokenURL
}

func isSelfSignedJWTFlow(data []byte, ds *DialSettings) (bool, error) {
	var f struct {
		Type           string `json:"type"`
		UniverseDomain string `json:"universe_domain"`
	}
	if err := json.Unmarshal(data, &f); err != nil {
		return false, err
	}
	if f.Type != serviceAccountKey {
		return false, nil
	}
	// For non-GDU universe domains (configured either in the key file or on
	// the client), token exchange is impossible and services must support
	// self-signed JWTs with scopes.
	if (f.UniverseDomain != "" && f.UniverseDomain != defaultUniverseDomain) || !ds.IsUniverseDomainGDU() {
		return true, nil
	}
	if (ds.EnableJwtWithScope || ds.HasCustomAudience()) && ds.ImpersonationConfig == nil {
		return true, nil
	}
	return false, nil
}

func selfSignedJWTTokenSource(data []byte, ds *DialSettings) (oauth2.TokenSource, error) {
	if len(ds.GetScopes()) > 0 && !ds.HasCustomAudience() {
		// Scopes are preferred in self-signed JWT unless the scope is not available
		// or a custom audience is used.
		return google.JWTAccessTokenSourceWithScope(data, ds.GetScopes()...)
	} else if ds.GetAudience() != "" {
		// Fallback to audience if scope is not provided
		return google.JWTAccessTokenSourceFromJSON(data, ds.GetAudience())
	} else {
		return nil, errors.New("neither scopes or audience are available for the self-signed JWT")
	}
}

// GetQuotaProject retrieves quota project with precedence being: client option,
// environment variable, creds file.
func GetQuotaProject(creds *google.Credentials, clientOpt string) string {
	if clientOpt != "" {
		return clientOpt
	}
	if env := os.Getenv(quotaProjectEnvVar); env != "" {
		return env
	}
	if creds == nil {
		return ""
	}
	var v struct {
		QuotaProject string `json:"quota_project_id"`
	}
	if err := json.Unmarshal(creds.JSON, &v); err != nil {
		return ""
	}
	return v.QuotaProject
}

func impersonateCredentials(ctx context.Context, creds *google.Credentials, ds *DialSettings) (*google.Credentials, error) {
	cfg := *ds.ImpersonationConfig
	if len(cfg.Scopes) == 0 {
		cfg.Scopes = ds.GetScopes()
	}
	clientUD := ds.GetUniverseDomain()
	if creds != nil && (len(creds.JSON) > 0 || creds.UniverseDomainProvider != nil) {
		credUD, err := creds.GetUniverseDomain()
		if err != nil {
			return nil, err
		}
		if credUD != "" && credUD != clientUD {
			return nil, fmt.Errorf("impersonate: configured universe domain (%q) does not match credentials universe domain (%q)", clientUD, credUD)
		}
	}
	cfg.UniverseDomain = clientUD
	ts, err := impersonate.TokenSource(ctx, creds.TokenSource, &cfg)
	if err != nil {
		return nil, err
	}
	return &google.Credentials{
		TokenSource:            ts,
		ProjectID:              creds.ProjectID,
		UniverseDomainProvider: func() (string, error) { return clientUD, nil },
	}, nil
}

// customHTTPClient constructs an HTTPClient using the provided tlsConfig, to
// support mTLS. HTTP redirects are disabled by default.
func customHTTPClient(tlsConfig *tls.Config) *http.Client {
	trans := baseTransport()
	trans.TLSClientConfig = tlsConfig
	return &http.Client{
		Transport:     trans,
		CheckRedirect: DisableRedirects,
	}
}

func baseTransport() *http.Transport {
	return &http.Transport{
		Proxy: http.ProxyFromEnvironment,
		DialContext: (&net.Dialer{
			Timeout:   30 * time.Second,
			KeepAlive: 30 * time.Second,
			DualStack: true,
		}).DialContext,
		MaxIdleConns:          100,
		MaxIdleConnsPerHost:   100,
		IdleConnTimeout:       90 * time.Second,
		TLSHandshakeTimeout:   10 * time.Second,
		ExpectContinueTimeout: 1 * time.Second,
	}
}
