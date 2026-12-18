package serde

// SerializationError returns the error a shape serializer recorded while
// writing, or nil if it recorded none or does not record errors.
//
// Serializers cannot return errors from their Write methods. One that can fail
// implements SerializationError() error, records the first failure, and keeps
// accepting writes. Callers check it once serialization is finished.
func SerializationError(s any) error {
	if e, ok := s.(interface{ SerializationError() error }); ok {
		return e.SerializationError()
	}
	return nil
}
