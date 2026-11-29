package facetracker

import (
	"context"
	"errors"
	"fmt"

	"eyetracking/internal/pkg/detector"
)

var ErrInvalidImageSize = errors.New("detector returned invalid image size")

type Tracker struct {
	detector detector.Detector
}

func New(faceDetector detector.Detector) (*Tracker, error) {
	if faceDetector == nil {
		return nil, errors.New("detector is required")
	}
	return &Tracker{detector: faceDetector}, nil
}

func (tracker *Tracker) Detect(ctx context.Context, jpeg []byte) (Result, error) {
	detection, err := tracker.detector.Detect(ctx, jpeg)
	if err != nil {
		return Result{}, fmt.Errorf("detect faces: %w", err)
	}
	if detection.Image.Width <= 0 || detection.Image.Height <= 0 {
		return Result{}, ErrInvalidImageSize
	}

	result := Result{
		Image: detection.Image,
		Center: detector.Point{
			X: detection.Image.Width / 2,
			Y: detection.Image.Height / 2,
		},
		Target: Target{X: 0.5, Y: 0.5},
	}

	face := largestFace(detection.Faces)
	if face == nil {
		return result, nil
	}

	center := face.Rectangle.Center()
	result.Detected = true
	result.Face = face
	result.Center = center
	result.Target = Target{
		X: clamp(float64(center.X)/float64(detection.Image.Width), 0, 1),
		Y: clamp(float64(center.Y)/float64(detection.Image.Height), 0, 1),
	}
	return result, nil
}

func (tracker *Tracker) Close() error {
	return tracker.detector.Close()
}

func largestFace(faces []detector.Face) *detector.Face {
	if len(faces) == 0 {
		return nil
	}

	largest := faces[0]
	for i := 1; i < len(faces); i++ {
		if faces[i].Rectangle.Area() > largest.Rectangle.Area() {
			largest = faces[i]
		}
	}
	return &largest
}

func clamp(value, minimum, maximum float64) float64 {
	if value < minimum {
		return minimum
	}
	if value > maximum {
		return maximum
	}
	return value
}
