package httpbinding

import (
	"net/http"

	"github.com/aws/smithy-go"
	"github.com/aws/smithy-go/traits"
)

// bindingExt caches per-schema facts about HTTP bindings that would otherwise
// be recomputed on every request: those of a member itself, and those found by
// walking the members of a shape.
type bindingExt struct {
	// canonical name of the header bound to this member by @httpHeader
	headerName string
	// canonical form of this member's @httpPrefixHeaders prefix
	headerPrefix string

	hasBlobPayload   bool
	hasPayload       bool
	hasStructPayload bool
	hasBodyMembers   bool

	// content type of the streaming @httpPayload member, if there is one
	streamingContentType string

	// members that can be bound from a response
	outputBindings []*smithy.Schema
}

func getExt(s *smithy.Schema) *bindingExt {
	return smithy.SchemaExtension(s, smithy.ExtHTTPBinding, buildExt)
}

func buildExt(s *smithy.Schema) *bindingExt {
	ext := &bindingExt{}
	if h, ok := smithy.SchemaTrait[*traits.HTTPHeader](s); ok {
		ext.headerName = http.CanonicalHeaderKey(h.Name)
	}
	if ph, ok := smithy.SchemaTrait[*traits.HTTPPrefixHeaders](s); ok {
		ext.headerPrefix = http.CanonicalHeaderKey(ph.Prefix)
	}

	for _, member := range s.Members() {
		if !isHTTPBound(member) {
			ext.hasBodyMembers = true
		}
		if isOutputBinding(member) {
			ext.outputBindings = append(ext.outputBindings, member)
		}
		if !isHTTPPayload(member) {
			continue
		}

		ext.hasPayload = true
		if member.Type() == smithy.ShapeTypeBlob {
			ext.hasBlobPayload = true
		}
		if _, ok := smithy.SchemaTrait[*traits.Streaming](member); ok {
			ext.streamingContentType = "application/octet-stream"
			if mt, ok := smithy.SchemaTrait[*traits.MediaType](member); ok {
				ext.streamingContentType = mt.Type
			}
		} else if member.Type() == smithy.ShapeTypeStructure {
			ext.hasStructPayload = true
		}
	}
	return ext
}

func isOutputBinding(s *smithy.Schema) bool {
	if _, ok := smithy.SchemaTrait[*traits.HTTPHeader](s); ok {
		return true
	}
	if _, ok := isHTTPPrefixHeaders(s); ok {
		return true
	}
	if _, ok := smithy.SchemaTrait[*traits.HTTPResponseCode](s); ok {
		return true
	}
	return isHTTPPayload(s)
}
