package ssocreds

import (
	"context"
	"errors"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/internal/credentials/nonrecoverable"
	"github.com/aws/aws-sdk-go-v2/internal/sdk"
	"github.com/aws/aws-sdk-go-v2/service/sso"
	ssotypes "github.com/aws/aws-sdk-go-v2/service/sso/types"
)

// ProviderName is the name of the provider used to specify the source of
// credentials.
const ProviderName = "SSOProvider"

// GetRoleCredentialsAPIClient is a API client that implements the
// GetRoleCredentials operation.
type GetRoleCredentialsAPIClient interface {
	GetRoleCredentials(context.Context, *sso.GetRoleCredentialsInput, ...func(*sso.Options)) (
		*sso.GetRoleCredentialsOutput, error,
	)
}

// Options is the Provider options structure.
type Options struct {
	// The Client which is configured for the AWS Region where the AWS SSO user
	// portal is located.
	Client GetRoleCredentialsAPIClient

	// The AWS account that is assigned to the user.
	AccountID string

	// The role name that is assigned to the user.
	RoleName string

	// The URL that points to the organization's AWS Single Sign-On (AWS SSO)
	// user portal.
	StartURL string

	// The filepath the cached token will be retrieved from. If unset Provider will
	// use the startURL to determine the filepath at.
	//
	//    ~/.aws/sso/cache/<sha1-hex-encoded-startURL>.json
	//
	// If custom cached token filepath is used, the Provider's startUrl
	// parameter will be ignored.
	CachedTokenFilepath string

	// Used by the SSOCredentialProvider if a token configuration
	// profile is used in the shared config
	SSOTokenProvider *SSOTokenProvider

	// The chain of providers that was used to create this provider.
	// These values are for reporting purposes and are not meant to be set up directly
	CredentialSources []aws.CredentialSource
}

// Provider is an AWS credential provider that retrieves temporary AWS
// credentials by exchanging an SSO login token.
type Provider struct {
	options Options

	cachedTokenFilepath string
}

// New returns a new AWS Single Sign-On (AWS SSO) credential provider. The
// provided client is expected to be configured for the AWS Region where the
// AWS SSO user portal is located.
func New(client GetRoleCredentialsAPIClient, accountID, roleName, startURL string, optFns ...func(options *Options)) *Provider {
	options := Options{
		Client:    client,
		AccountID: accountID,
		RoleName:  roleName,
		StartURL:  startURL,
	}

	for _, fn := range optFns {
		fn(&options)
	}

	return &Provider{
		options:             options,
		cachedTokenFilepath: options.CachedTokenFilepath,
	}
}

// Retrieve retrieves temporary AWS credentials from the configured Amazon
// Single Sign-On (AWS SSO) user portal by exchanging the accessToken present
// in ~/.aws/sso/cache. However, if a token provider configuration exists
// in the shared config, then we ought to use the token provider rather then
// direct access on the cached token.
func (p *Provider) Retrieve(ctx context.Context) (aws.Credentials, error) {
	var accessToken *string
	if p.options.SSOTokenProvider != nil {
		token, err := p.options.SSOTokenProvider.RetrieveBearerToken(ctx)
		if err != nil {
			const actionable = "the SSO session has expired or is invalid, run `aws sso login`"
			var expired *TokenExpiredError
			if errors.As(err, &expired) {
				// Expired token that can't be refreshed: recoverable while the cached role
				// credentials are still valid, non-recoverable once they have expired.
				return aws.Credentials{}, &nonrecoverable.RecoverableWhileValid{
					Err:               err,
					ActionableMessage: actionable,
				}
			}
			var invalid *InvalidTokenError
			if errors.As(err, &invalid) {
				// Missing or malformed cached token: can't be refreshed, so non-recoverable.
				return aws.Credentials{}, &nonrecoverable.Failure{
					Err:               err,
					ActionableMessage: actionable,
				}
			}
			return aws.Credentials{}, err
		}
		accessToken = &token.Value
	} else {
		if p.cachedTokenFilepath == "" {
			cachedTokenFilepath, err := StandardCachedTokenFilepath(p.options.StartURL)
			if err != nil {
				return aws.Credentials{}, &nonrecoverable.Failure{
					Err:               &InvalidTokenError{Err: err},
					ActionableMessage: "the SSO session has expired or is invalid, run `aws sso login`",
				}
			}
			p.cachedTokenFilepath = cachedTokenFilepath
		}

		tokenFile, err := loadCachedToken(p.cachedTokenFilepath)
		if err != nil {
			return aws.Credentials{}, &nonrecoverable.Failure{
				Err:               &InvalidTokenError{Err: err},
				ActionableMessage: "the SSO session has expired or is invalid, run `aws sso login`",
			}
		}

		if tokenFile.ExpiresAt == nil || sdk.NowTime().After(time.Time(*tokenFile.ExpiresAt)) {
			// The SSO token has expired. This only blocks fetching new role credentials; any role
			// credentials already cached stay usable until they expire, so this is recoverable while
			// the cached credentials are still valid and non-recoverable once they are gone.
			return aws.Credentials{}, &nonrecoverable.RecoverableWhileValid{
				Err:               &InvalidTokenError{},
				ActionableMessage: "the SSO session has expired or is invalid, run `aws sso login`",
			}
		}
		accessToken = &tokenFile.AccessToken
	}

	output, err := p.options.Client.GetRoleCredentials(ctx, &sso.GetRoleCredentialsInput{
		AccessToken: accessToken,
		AccountId:   &p.options.AccountID,
		RoleName:    &p.options.RoleName,
	})
	if err != nil {
		var unauthorized *ssotypes.UnauthorizedException
		if errors.As(err, &unauthorized) {
			return aws.Credentials{}, &nonrecoverable.Failure{
				Err: err,
				ActionableMessage: "AWS IAM Identity Center rejected the cached SSO token. " +
					"Sign in again, for example with `aws sso login`.",
			}
		}
		return aws.Credentials{}, err
	}

	creds := aws.Credentials{
		AccessKeyID:     aws.ToString(output.RoleCredentials.AccessKeyId),
		SecretAccessKey: aws.ToString(output.RoleCredentials.SecretAccessKey),
		SessionToken:    aws.ToString(output.RoleCredentials.SessionToken),
		Source:          ProviderName,
		AccountID:       p.options.AccountID,
	}
	// GetRoleCredentials can omit Expiration; its modeled zero value means no expiration, so treat it
	// as credentials that do not expire rather than ones expiring at the Unix epoch (1970-01-01),
	// which the cache would otherwise reject as already expired.
	if exp := output.RoleCredentials.Expiration; exp != 0 {
		creds.CanExpire = true
		creds.Expires = time.Unix(0, exp*int64(time.Millisecond)).UTC()
	}
	return creds, nil
}

// UsesRefreshLifecycle reports that this provider uses the credential refresh lifecycle.
func (p *Provider) UsesRefreshLifecycle() bool { return true }

// ProviderSources returns the credential chain that was used to construct this provider
func (p *Provider) ProviderSources() []aws.CredentialSource {
	if p.options.CredentialSources == nil {
		return []aws.CredentialSource{aws.CredentialSourceSSO}
	}
	return p.options.CredentialSources
}

// InvalidTokenError is the error type that is returned if loaded token has
// expired or is otherwise invalid. To refresh the SSO session run AWS SSO
// login with the corresponding profile.
type InvalidTokenError struct {
	Err error
}

func (i *InvalidTokenError) Unwrap() error {
	return i.Err
}

func (i *InvalidTokenError) Error() string {
	const msg = "the SSO session has expired or is invalid"
	if i.Err == nil {
		return msg
	}
	return msg + ": " + i.Err.Error()
}

// TokenExpiredError is returned when a cached SSO token has expired and cannot be refreshed, for
// example because it lacks the client registration needed to refresh it. It is recoverable while the
// cached role credentials are still valid, and non-recoverable once they have expired.
type TokenExpiredError struct {
	Err error
}

func (e *TokenExpiredError) Unwrap() error {
	return e.Err
}

func (e *TokenExpiredError) Error() string {
	const msg = "cached SSO token is expired, or not present, and cannot be refreshed"
	if e.Err == nil {
		return msg
	}
	return msg + ": " + e.Err.Error()
}
