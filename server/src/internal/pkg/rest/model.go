package rest

import (
	"time"

	"eyetracking/internal/pkg/detector"
	"eyetracking/internal/pkg/facetracker"
	"eyetracking/internal/pkg/metrics"
)

type HealthResponse struct {
	Status  string           `json:"status"`
	Metrics metrics.Snapshot `json:"metrics"`
}

type ErrorAttributes struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

type ErrorResponse struct {
	Error ErrorAttributes `json:"error"`
}

type Point struct {
	X int `json:"x"`
	Y int `json:"y"`
}

type Target struct {
	X float64 `json:"x"`
	Y float64 `json:"y"`
}

type ImageSize struct {
	Width  int `json:"width"`
	Height int `json:"height"`
}

type Face struct {
	X      int `json:"x"`
	Y      int `json:"y"`
	Width  int `json:"width"`
	Height int `json:"height"`
}

type Landmarks struct {
	RightEye   Point `json:"right_eye"`
	LeftEye    Point `json:"left_eye"`
	Nose       Point `json:"nose"`
	RightMouth Point `json:"right_mouth"`
	LeftMouth  Point `json:"left_mouth"`
}

type DetectResponse struct {
	Detected     bool       `json:"detected"`
	Confidence   float32    `json:"confidence"`
	Image        ImageSize  `json:"image"`
	Face         *Face      `json:"face"`
	Landmarks    *Landmarks `json:"landmarks"`
	Center       *Point     `json:"center"`
	Target       *Target    `json:"target"`
	ProcessingMS int64      `json:"processing_ms"`
}

type LatestFrameResponse struct {
	Sequence   uint64         `json:"sequence"`
	UpdatedAt  time.Time      `json:"updated_at"`
	JPEGBase64 string         `json:"jpeg_base64"`
	Detection  DetectResponse `json:"detection"`
}

func detectResponse(result facetracker.Result, returnToCenter bool, processingMS int64) DetectResponse {
	response := DetectResponse{
		Detected:     result.Detected,
		Image:        ImageSize{Width: result.Image.Width, Height: result.Image.Height},
		ProcessingMS: processingMS,
	}
	if result.Detected || returnToCenter {
		response.Center = point(result.Center)
		response.Target = &Target{X: result.Target.X, Y: result.Target.Y}
	}
	if result.Face != nil {
		face := result.Face
		response.Confidence = face.Confidence
		response.Face = &Face{X: face.Rectangle.X, Y: face.Rectangle.Y, Width: face.Rectangle.Width, Height: face.Rectangle.Height}
		response.Landmarks = &Landmarks{
			RightEye:   *point(face.Landmarks.RightEye),
			LeftEye:    *point(face.Landmarks.LeftEye),
			Nose:       *point(face.Landmarks.Nose),
			RightMouth: *point(face.Landmarks.RightMouth),
			LeftMouth:  *point(face.Landmarks.LeftMouth),
		}
	}
	return response
}

func point(value detector.Point) *Point {
	return &Point{X: value.X, Y: value.Y}
}
