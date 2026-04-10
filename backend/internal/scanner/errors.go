package scanner

import "errors"

var (
	ErrUnsupportedFormat = errors.New("unsupported file format")
	ErrCorruptDocument   = errors.New("document is corrupt")
	ErrEncryptedDocument = errors.New("document is encrypted")
	ErrNoTextLayer       = errors.New("document has no extractable text layer")
)
