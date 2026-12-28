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

// Package traversal defines the limits image graph traversals share.
package traversal

const (
	// DefaultMaxConcurrency is the capacity of the limiter a traversal
	// uses when its caller passes a nil limiter.
	DefaultMaxConcurrency = 32

	// MaxReferences caps the references one traversal admits. Duplicate
	// references count toward this limit.
	MaxReferences = 10_000
)
