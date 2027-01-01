package serde

// Close releases a pooled shape serializer or deserializer. It does nothing for
// one that is not pooled.
func Close(s any) {
	if c, ok := s.(interface{ Close() }); ok {
		c.Close()
	}
}
