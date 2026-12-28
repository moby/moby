/*
   Copyright The containerd Authors.

   Licensed under the Apache License, Version 2.0 (the "License");
   you may not use this file except in compliance with the License.
   You may obtain a copy of the License at

       http://www.apache.org/licenses/LICENSE-2.0

   Unless required by applicable law or agreed to in writing, software
   distributed under the License is distributed on an "AS IS" BASIS,
   WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
   See the License for the specific language governing permissions and
   limitations under the License.
*/

package callscreen

import (
	"context"
	"errors"
)

// ReportOnly lets requests proceed after class and scheme violations. Use it
// with OnDenial to record potential denials before enabling enforcement.
// Enforcement is the default.
//
// This mode can record the target's classes on a request it allows. Later
// address checks permit those classes.
//
// Report-only mode applies at every check, including the pre-connect check.
// It allows connections to destinations that enforcement would refuse.
func ReportOnly() Option {
	return func(c *config) error {
		c.reportOnly = true
		return nil
	}
}

// OnDenial calls fn for each policy violation with its context and Denial.
// Permitted destinations are not reported.
//
// In report-only mode, fn receives violations even when the request proceeds.
// This enables an application to add logging and determine whether enforcement
// would refuse any of its requests or connection attempts. One request may be
// reported more than once: by the scheme check and for each refused address its
// dial attempts. A failed dial may coexist with a successful request if the
// transport uses another connection.
//
// A direct dial reports each refused address that the dialer attempts. When a
// direct dial to a hostname target bypasses the pre-connect check and another
// request records a different class first, the RoundTripper reports a class
// violation when a write is rejected or when the response returns. Reusing a
// pooled connection skips those address checks. For a request sent through a
// proxy, the policy does not check the address, so only a scheme violation is
// reported. The scheme check runs for every request.
//
// The callback receives the request context above the transport and the dial
// context in the dialer. Both preserve request context values. net/http
// detaches request cancellation and deadlines from the dial context (see
// Transport.getConn in net/http); the dialer's own timeout or deadline can
// still apply.
//
// fn runs synchronously on the goroutine performing the check. The policy
// does not hold a lock during the call. fn is intended for logging or metrics
// and should not block or make network requests. A panic propagates. When the
// callback runs on a net/http dial goroutine, an unrecovered panic terminates
// the process.
func OnDenial(fn func(context.Context, *Denial)) Option {
	return func(c *config) error {
		if fn == nil {
			return errors.New("callscreen: OnDenial: nil callback")
		}
		c.onDenial = fn
		return nil
	}
}

// decide reports d and returns the denial to enforce, or nil when report-only
// mode permits it. Request and dial checks pass their results through decide.
// A nil denial is not reported.
func (p *Policy) decide(ctx context.Context, d *Denial) *Denial {
	if d == nil {
		return nil
	}
	if p.onDenial != nil {
		p.onDenial(ctx, d)
	}
	if p.reportOnly {
		return nil
	}
	return d
}
