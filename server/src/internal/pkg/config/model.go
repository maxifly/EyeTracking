package config

type Options struct {
	Log       LogOptions       `yaml:"log"`
	Server    ServerOptions    `yaml:"server"`
	Detection DetectionOptions `yaml:"detection"`
	Auth      AuthOptions      `yaml:"auth"`
	UI        UIOptions        `yaml:"ui"`
}

type LogOptions struct {
	Level string `yaml:"level"`
}

type ServerOptions struct {
	Port                   int `yaml:"port"`
	ReadTimeoutSeconds     int `yaml:"read_timeout_seconds"`
	WriteTimeoutSeconds    int `yaml:"write_timeout_seconds"`
	IdleTimeoutSeconds     int `yaml:"idle_timeout_seconds"`
	ShutdownTimeoutSeconds int `yaml:"shutdown_timeout_seconds"`
}

type DetectionOptions struct {
	ModelPath                string  `yaml:"model_path"`
	ConfidenceThreshold      float32 `yaml:"confidence_threshold"`
	MaximumJPEGBytes         int64   `yaml:"maximum_jpeg_bytes"`
	MaximumImageWidth        int     `yaml:"maximum_image_width"`
	MaximumImageHeight       int     `yaml:"maximum_image_height"`
	ProcessingTimeoutMillis  int     `yaml:"processing_timeout_millis"`
	OpenCVThreads            int     `yaml:"opencv_threads"`
	ReturnToCenterWhenNoFace bool    `yaml:"return_to_center_when_no_face"`
}

type AuthOptions struct {
	Enabled bool     `yaml:"enabled"`
	APIKeys []string `yaml:"api_keys"`
}

type UIOptions struct {
	CenterSquareRatio float64 `yaml:"center_square_ratio"`
}
