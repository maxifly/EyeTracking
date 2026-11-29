package detector

// Point is a pixel coordinate in the decoded image.
type Point struct {
	X int
	Y int
}

// Rectangle is a face bounding box in pixels.
type Rectangle struct {
	X      int
	Y      int
	Width  int
	Height int
}

func (rectangle Rectangle) Area() int64 {
	if rectangle.Width <= 0 || rectangle.Height <= 0 {
		return 0
	}
	return int64(rectangle.Width) * int64(rectangle.Height)
}

func (rectangle Rectangle) Center() Point {
	return Point{
		X: rectangle.X + rectangle.Width/2,
		Y: rectangle.Y + rectangle.Height/2,
	}
}

type ImageSize struct {
	Width  int
	Height int
}

// Landmarks contains the five points returned by YuNet.
type Landmarks struct {
	RightEye   Point
	LeftEye    Point
	Nose       Point
	RightMouth Point
	LeftMouth  Point
}

type Face struct {
	Rectangle  Rectangle
	Landmarks  Landmarks
	Confidence float32
}

type Result struct {
	Image ImageSize
	Faces []Face
}
