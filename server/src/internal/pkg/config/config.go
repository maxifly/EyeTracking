package config

import (
	"fmt"
	"os"

	"gopkg.in/yaml.v3"
)

const (
	EnvironmentPath = "EYETRACKING_CONFIG"
	DefaultPath     = "/data/options.yml"
)

func PathFromEnvironment() string {
	if path := os.Getenv(EnvironmentPath); path != "" {
		return path
	}
	return DefaultPath
}

func Load(path string) (Options, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return Options{}, fmt.Errorf("read %q: %w", path, err)
	}

	options := defaultOptions()
	if err := yaml.Unmarshal(data, &options); err != nil {
		return Options{}, fmt.Errorf("decode %q: %w", path, err)
	}
	var explicitAuth struct {
		Auth struct {
			Enabled *bool `yaml:"enabled"`
		} `yaml:"auth"`
	}
	if err := yaml.Unmarshal(data, &explicitAuth); err != nil {
		return Options{}, fmt.Errorf("decode auth settings in %q: %w", path, err)
	}
	if explicitAuth.Auth.Enabled == nil {
		return Options{}, fmt.Errorf("auth.enabled must be explicitly set in %q", path)
	}

	if err := options.Validate(); err != nil {
		return Options{}, fmt.Errorf("validate %q: %w", path, err)
	}

	return options, nil
}

func defaultOptions() Options {
	return Options{
		Log: LogOptions{Level: "INFO"},
		Server: ServerOptions{
			Port:                   8100,
			ReadTimeoutSeconds:     5,
			WriteTimeoutSeconds:    5,
			IdleTimeoutSeconds:     30,
			ShutdownTimeoutSeconds: 30,
		},
		Detection: DetectionOptions{
			ModelPath:                "/models/face_detection_yunet_2023mar.onnx",
			ConfidenceThreshold:      0.75,
			MaximumJPEGBytes:         256 * 1024,
			MaximumImageWidth:        640,
			MaximumImageHeight:       480,
			ProcessingTimeoutMillis:  2000,
			OpenCVThreads:            1,
			ReturnToCenterWhenNoFace: true,
		},
		UI: UIOptions{CenterSquareRatio: 0.25},
	}
}
