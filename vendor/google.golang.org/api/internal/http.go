// Copyright 2026 Google LLC.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package internal

import (
	"context"
	"net/http"
	"time"

	"golang.org/x/oauth2"
)

type clonableTransport interface {
	Clone() *http.Transport
}

// DisableRedirects is an [http.Client.CheckRedirect] function that disables
// following HTTP redirects by returning [http.ErrUseLastResponse].
func DisableRedirects(*http.Request, []*http.Request) error {
	return http.ErrUseLastResponse
}

// DefaultClient returns an [http.Client] with some defaults set, including
// disabling HTTP redirects. If the current [http.DefaultTransport] is a
// [clonableTransport], as is the case for an [*http.Transport], the clone will
// be used. Otherwise the [http.DefaultTransport] is used directly.
func DefaultClient() *http.Client {
	transport := http.DefaultTransport
	if clonable, ok := http.DefaultTransport.(clonableTransport); ok {
		transport = clonable.Clone()
	}

	return &http.Client{
		Transport:     transport,
		Timeout:       30 * time.Second,
		CheckRedirect: DisableRedirects,
	}
}

// ContextClient returns the [*http.Client] associated with ctx via
// [oauth2.HTTPClient], or a default [*http.Client] with HTTP redirects
// disabled if none is present.
func ContextClient(ctx context.Context) *http.Client {
	if ctx != nil {
		if hc, ok := ctx.Value(oauth2.HTTPClient).(*http.Client); ok && hc != nil {
			return hc
		}
	}
	return DefaultClient()
}
