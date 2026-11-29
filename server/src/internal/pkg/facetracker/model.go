package facetracker

import "eyetracking/internal/pkg/detector"

type Target struct {
	X float64
	Y float64
}

type Result struct {
	Detected bool
	Image    detector.ImageSize
	Face     *detector.Face
	Center   detector.Point
	Target   Target
}
