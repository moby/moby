// Package credentials holds internal helpers for credential providers and the credentials cache.
package credentials

import (
	"github.com/aws/aws-sdk-go-v2/aws"
)

// refreshLifecycleProvider is implemented by credential providers that use the credential refresh
// lifecycle. The provider declares this itself; eligibility is not inferred from ProviderSources.
type refreshLifecycleProvider interface {
	UsesRefreshLifecycle() bool
}

// usesRefreshLifecycle reports whether provider opts into the credential refresh lifecycle.
func usesRefreshLifecycle(provider aws.CredentialsProvider) bool {
	p, ok := provider.(refreshLifecycleProvider)
	return ok && p.UsesRefreshLifecycle()
}

// Wrap returns the provider wrapped in an aws.CredentialsCache if it uses the refresh lifecycle and is not
// already wrapped. Generated clients call it so a provider set directly on Options.Credentials still gets cached.
func Wrap(provider aws.CredentialsProvider, optFns ...func(options *aws.CredentialsCacheOptions)) aws.CredentialsProvider {
	if provider == nil {
		return nil
	}
	if _, ok := provider.(*aws.CredentialsCache); ok {
		return provider
	}
	if !usesRefreshLifecycle(provider) {
		return provider
	}
	return aws.NewCredentialsCache(provider, optFns...)
}
