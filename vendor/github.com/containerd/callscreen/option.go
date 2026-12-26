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
	"fmt"
	"net"
	"net/url"
)

// Option configures a Policy. Options are applied in the order given and the
// first one that fails stops New.
type Option func(*config) error

// config is what the options write and New reads.
type config struct {
	dialer     *net.Dialer
	target     *url.URL
	reportOnly bool
	onDenial   func(context.Context, *Denial)
}

// WithTarget sets the address class and scheme baselines from a target URL.
// The URL must contain an http or https scheme and a host, such as
// "http://127.0.0.1:5000". The port does not affect the policy.
//
// The target host adds an address class to the baseline. An address literal
// adds its class. A hostname adds the peer's address class on the first direct
// request to it that receives an HTTP response.
//
// A policy accepts one target.
func WithTarget(rawURL string) Option {
	return func(c *config) error {
		if c.target != nil {
			return fmt.Errorf("callscreen: WithTarget: target already set to %q", redactURL(c.target))
		}
		u, err := url.Parse(rawURL)
		if err != nil {
			return errors.New("callscreen: WithTarget: invalid target URL")
		}
		switch u.Scheme {
		case "http", "https":
		case "":
			return fmt.Errorf("callscreen: WithTarget(%q): scheme required", redactURL(u))
		default:
			return fmt.Errorf("callscreen: WithTarget(%q): scheme %q must be http or https", redactURL(u), u.Scheme)
		}
		// A target must have a host. "http://:5000" has a Host of
		// ":5000", a port with no host, and a Hostname of "".
		if u.Hostname() == "" {
			return fmt.Errorf("callscreen: WithTarget(%q): host required", redactURL(u))
		}
		c.target = u
		return nil
	}
}
