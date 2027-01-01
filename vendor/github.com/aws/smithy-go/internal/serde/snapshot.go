package serde

// SnapshotSize is how much of an error response is kept for diagnosing a
// failure to decode it.
const SnapshotSize = 1024

// Snapshot returns a copy of the last SnapshotSize bytes of read, the part of a
// payload that had been consumed when decoding it failed.
func Snapshot(read []byte) []byte {
	if len(read) > SnapshotSize {
		read = read[len(read)-SnapshotSize:]
	}
	return append([]byte(nil), read...)
}
