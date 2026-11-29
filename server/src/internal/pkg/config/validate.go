package config

import (
	"fmt"
	"strings"
)

func (options Options) Validate() error {
	if options.Server.Port < 1 || options.Server.Port > 65535 {
		return fmt.Errorf("server.port must be between 1 and 65535")
	}
	if options.Server.ReadTimeoutSeconds < 1 || options.Server.WriteTimeoutSeconds < 1 {
		return fmt.Errorf("server read and write timeouts must be positive")
	}
	if options.Server.IdleTimeoutSeconds < 1 || options.Server.ShutdownTimeoutSeconds < 1 {
		return fmt.Errorf("server idle and shutdown timeouts must be positive")
	}
	if strings.TrimSpace(options.Detection.ModelPath) == "" {
		return fmt.Errorf("detection.model_path must not be empty")
	}
	if options.Detection.ConfidenceThreshold <= 0 || options.Detection.ConfidenceThreshold > 1 {
		return fmt.Errorf("detection.confidence_threshold must be in range (0, 1]")
	}
	if options.Detection.MaximumJPEGBytes < 1 {
		return fmt.Errorf("detection.maximum_jpeg_bytes must be positive")
	}
	if options.Detection.MaximumImageWidth < 1 || options.Detection.MaximumImageHeight < 1 {
		return fmt.Errorf("maximum image dimensions must be positive")
	}
	if options.Detection.ProcessingTimeoutMillis < 1 {
		return fmt.Errorf("detection.processing_timeout_millis must be positive")
	}
	if options.Detection.OpenCVThreads < 1 {
		return fmt.Errorf("detection.opencv_threads must be positive")
	}
	if options.UI.CenterSquareRatio <= 0 || options.UI.CenterSquareRatio > 1 {
		return fmt.Errorf("ui.center_square_ratio must be in range (0, 1]")
	}
	if options.Auth.Enabled {
		if len(options.Auth.APIKeys) == 0 {
			return fmt.Errorf("auth.api_keys must contain at least one key when authorization is enabled")
		}
		for i, key := range options.Auth.APIKeys {
			if strings.TrimSpace(key) == "" {
				return fmt.Errorf("auth.api_keys[%d] must not be empty", i)
			}
		}
	}
	return nil
}
