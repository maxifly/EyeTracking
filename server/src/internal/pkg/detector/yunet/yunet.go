package yunet

import (
	"context"
	"errors"
	"fmt"
	"image"
	"math"
	"os"
	"sync"

	"eyetracking/internal/pkg/detector"
	"gocv.io/x/gocv"
)

const yunetResultColumns = 15

var (
	ErrEmptyImage  = errors.New("image is empty")
	ErrInvalidJPEG = errors.New("image is not a valid JPEG")
	ErrClosed      = errors.New("detector is closed")
)

type Options struct {
	ModelPath           string
	ConfidenceThreshold float32
	OpenCVThreads       int
	InitialInputSize    image.Point
}

type Detector struct {
	mu                  sync.Mutex
	native              gocv.FaceDetectorYN
	confidenceThreshold float32
	closed              bool
}

func New(options Options) (*Detector, error) {
	if options.ModelPath == "" {
		return nil, errors.New("model path is required")
	}
	modelInfo, err := os.Stat(options.ModelPath)
	if err != nil {
		return nil, fmt.Errorf("access YuNet model: %w", err)
	}
	if modelInfo.IsDir() {
		return nil, errors.New("YuNet model path points to a directory")
	}
	if options.ConfidenceThreshold <= 0 || options.ConfidenceThreshold > 1 {
		return nil, errors.New("confidence threshold must be in range (0, 1]")
	}
	if options.OpenCVThreads < 1 {
		return nil, errors.New("OpenCV thread count must be positive")
	}
	if options.InitialInputSize.X <= 0 || options.InitialInputSize.Y <= 0 {
		return nil, errors.New("initial input size must be positive")
	}

	gocv.SetNumThreads(options.OpenCVThreads)
	if err := gocv.LastExceptionError(); err != nil {
		return nil, fmt.Errorf("set OpenCV thread count: %w", err)
	}
	native := gocv.NewFaceDetectorYN(options.ModelPath, "", options.InitialInputSize)
	if err := gocv.LastExceptionError(); err != nil {
		native.Close()
		return nil, fmt.Errorf("load YuNet model: %w", err)
	}

	native.SetScoreThreshold(options.ConfidenceThreshold)
	if err := gocv.LastExceptionError(); err != nil {
		native.Close()
		return nil, fmt.Errorf("set YuNet confidence threshold: %w", err)
	}

	return &Detector{
		native:              native,
		confidenceThreshold: options.ConfidenceThreshold,
	}, nil
}

func (faceDetector *Detector) Detect(ctx context.Context, jpeg []byte) (detector.Result, error) {
	if len(jpeg) == 0 {
		return detector.Result{}, ErrEmptyImage
	}
	if !hasJPEGSignature(jpeg) {
		return detector.Result{}, ErrInvalidJPEG
	}
	if err := ctx.Err(); err != nil {
		return detector.Result{}, err
	}

	faceDetector.mu.Lock()
	defer faceDetector.mu.Unlock()

	if faceDetector.closed {
		return detector.Result{}, ErrClosed
	}
	if err := ctx.Err(); err != nil {
		return detector.Result{}, err
	}

	frame, err := gocv.IMDecode(jpeg, gocv.IMReadColor)
	if err != nil {
		return detector.Result{}, fmt.Errorf("decode JPEG: %w", err)
	}
	defer frame.Close()
	if frame.Empty() {
		return detector.Result{}, ErrInvalidJPEG
	}

	imageSize := detector.ImageSize{Width: frame.Cols(), Height: frame.Rows()}
	if imageSize.Width <= 0 || imageSize.Height <= 0 {
		return detector.Result{}, ErrInvalidJPEG
	}

	faceDetector.native.SetInputSize(image.Pt(imageSize.Width, imageSize.Height))
	if err := gocv.LastExceptionError(); err != nil {
		return detector.Result{}, fmt.Errorf("set YuNet input size: %w", err)
	}

	facesMatrix := gocv.NewMat()
	defer facesMatrix.Close()
	faceDetector.native.Detect(frame, &facesMatrix)
	if err := gocv.LastExceptionError(); err != nil {
		return detector.Result{}, fmt.Errorf("run YuNet detector: %w", err)
	}
	if err := ctx.Err(); err != nil {
		return detector.Result{}, err
	}

	result := detector.Result{Image: imageSize}
	if facesMatrix.Empty() {
		return result, nil
	}
	if facesMatrix.Cols() < yunetResultColumns {
		return detector.Result{}, fmt.Errorf("unexpected YuNet result: got %d columns, want at least %d", facesMatrix.Cols(), yunetResultColumns)
	}

	result.Faces = make([]detector.Face, 0, facesMatrix.Rows())
	for row := 0; row < facesMatrix.Rows(); row++ {
		face := parseFace(facesMatrix, row, imageSize)
		if face.Rectangle.Area() == 0 || face.Confidence < faceDetector.confidenceThreshold {
			continue
		}
		result.Faces = append(result.Faces, face)
	}
	return result, nil
}

func (faceDetector *Detector) Close() error {
	faceDetector.mu.Lock()
	defer faceDetector.mu.Unlock()
	if faceDetector.closed {
		return nil
	}
	faceDetector.native.Close()
	faceDetector.closed = true
	return nil
}

func parseFace(matrix gocv.Mat, row int, imageSize detector.ImageSize) detector.Face {
	x := matrix.GetFloatAt(row, 0)
	y := matrix.GetFloatAt(row, 1)
	width := matrix.GetFloatAt(row, 2)
	height := matrix.GetFloatAt(row, 3)

	return detector.Face{
		Rectangle: rectangle(x, y, width, height, imageSize),
		Landmarks: detector.Landmarks{
			RightEye:   point(matrix.GetFloatAt(row, 4), matrix.GetFloatAt(row, 5), imageSize),
			LeftEye:    point(matrix.GetFloatAt(row, 6), matrix.GetFloatAt(row, 7), imageSize),
			Nose:       point(matrix.GetFloatAt(row, 8), matrix.GetFloatAt(row, 9), imageSize),
			RightMouth: point(matrix.GetFloatAt(row, 10), matrix.GetFloatAt(row, 11), imageSize),
			LeftMouth:  point(matrix.GetFloatAt(row, 12), matrix.GetFloatAt(row, 13), imageSize),
		},
		Confidence: matrix.GetFloatAt(row, 14),
	}
}

func rectangle(x, y, width, height float32, imageSize detector.ImageSize) detector.Rectangle {
	left := clampInt(round(x), 0, imageSize.Width)
	top := clampInt(round(y), 0, imageSize.Height)
	right := clampInt(round(x+width), 0, imageSize.Width)
	bottom := clampInt(round(y+height), 0, imageSize.Height)

	return detector.Rectangle{
		X:      left,
		Y:      top,
		Width:  maxInt(0, right-left),
		Height: maxInt(0, bottom-top),
	}
}

func point(x, y float32, imageSize detector.ImageSize) detector.Point {
	return detector.Point{
		X: clampInt(round(x), 0, maxInt(0, imageSize.Width-1)),
		Y: clampInt(round(y), 0, maxInt(0, imageSize.Height-1)),
	}
}

func round(value float32) int {
	return int(math.Round(float64(value)))
}

func clampInt(value, minimum, maximum int) int {
	if value < minimum {
		return minimum
	}
	if value > maximum {
		return maximum
	}
	return value
}

func maxInt(left, right int) int {
	if left > right {
		return left
	}
	return right
}

func hasJPEGSignature(data []byte) bool {
	return len(data) >= 3 && data[0] == 0xff && data[1] == 0xd8 && data[2] == 0xff
}
