package detector

import "context"

// Detector decodes an image and returns every face found in it.
type Detector interface {
	Detect(ctx context.Context, jpeg []byte) (Result, error)
	Close() error
}
