# EyeTracking server

Minimal Go server for face detection on Raspberry Pi 4. The project follows the organizational approach used by ImageServer: root deployment files, Go sources in `src`, application composition in `internal/appeyetracking`, and functional packages in `internal/pkg`.

## Current state

The initial skeleton includes configuration loading, logging, in-memory metrics, an HTTP health endpoint, and graceful shutdown. Face detection, the detection REST endpoint, and the web interface are implemented in later plan subtasks.

## Configuration

The server reads YAML configuration from `/data/options.yml`. Override the path with `EYETRACKING_CONFIG`.

An example is provided in `examples/options.yml`. Authorization is explicitly disabled in that local-development example. Production configuration must enable authorization and provide at least one API key.

Do not add real API keys to the tracked example. Store a local configuration under `server/config` (ignored by Git) and point Compose to it with `EYETRACKING_CONFIG_FILE`. Local `.env` files and downloaded `.onnx` models are ignored as well.

## Endpoints

- `GET /healthz` returns process health and basic counters.

The planned face-detection endpoint is `POST /api/v1/detect`.

## Model

The YuNet model is not downloaded automatically. See `models/README.md` for the expected filename, source, and SHA-256 checksum.

The example configuration uses `/models/face_detection_yunet_2023mar.onnx`, which is the path inside the planned container. For a local IDE run, copy the example to an ignored local configuration file and set `detection.model_path` to the absolute path of the model under `server/models`.

The application now loads the detector during startup. Until the model and compatible OpenCV 4.13.0 libraries are present, startup is expected to fail with a detector initialization error.

## Validation policy

Builds, tests, local server runs, container runs, and Raspberry Pi checks are performed only after an explicit user request.
