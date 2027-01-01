package xml

import (
	"slices"
	"strings"

	"github.com/aws/smithy-go"
	"github.com/aws/smithy-go/traits"
)

// xmlExt is the per-schema lookup from wire names to members, so that reading a
// member does not walk all of them.
type xmlExt struct {
	elems map[string]*smithy.Schema
	// element members, ordered by member name, for case-insensitive matches
	members []namedMember
	// @xmlAttribute members
	attrs []namedMember
}

type namedMember struct {
	name   string
	schema *smithy.Schema
}

func getExt(s *smithy.Schema) *xmlExt {
	return smithy.SchemaExtension(s, smithy.ExtXML, buildExt)
}

func buildExt(s *smithy.Schema) *xmlExt {
	members := s.Members()
	names := make([]string, 0, len(members))
	for name := range members {
		names = append(names, name)
	}
	slices.Sort(names)

	ext := &xmlExt{elems: make(map[string]*smithy.Schema, len(members))}
	for _, name := range names {
		m := members[name]
		wire := xmlMemberName(m)
		if _, ok := smithy.SchemaTrait[*traits.XMLAttribute](m); ok {
			// never read from an element, even one with the same name
			ext.attrs = append(ext.attrs, namedMember{stripPrefix(wire), m})
			continue
		}
		ext.members = append(ext.members, namedMember{wire, m})
	}
	for _, m := range ext.members {
		ext.elems[m.name] = m.schema
	}
	return ext
}

func foldLookup(members []namedMember, name string) *smithy.Schema {
	for _, m := range members {
		if strings.EqualFold(m.name, name) {
			return m.schema
		}
	}
	return nil
}
