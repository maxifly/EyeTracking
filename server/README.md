# EyeTracking server

Minimal Go server for face detection on Raspberry Pi 4. The project follows the organizational approach used by ImageServer: root deployment files, Go sources in `src`, application composition in `internal/appeyetracking`, and functional packages in `internal/pkg`.

## Current state

The server includes configuration loading, logging, in-memory metrics, an HTTP health endpoint, graceful shutdown, and a YuNet detector behind an internal interface. The detection REST endpoint and a minimal latest-frame viewer are implemented. Integration with the ESP32-CAM firmware is the next step.

## Configuration

The server reads YAML configuration from the path in `EYETRACKING_CONFIG` (default `/data/options.yml` for a standalone run). In Docker Compose it reads `/config/options.yml` from a host-mounted configuration directory.

An example is provided in `examples/options.yml`. The `auth.enabled` setting is required: authorization is explicitly disabled in that local-development example. Production configuration must enable authorization and provide at least one API key.

Do not add real API keys to the tracked example. Store local configuration under `server/config` for GoLand or in a separate host directory for Docker. Local `.env` files and downloaded `.onnx` models are ignored by Git.

## Docker directory layout

Like ImageServer, Compose expects one host data root. The paths in `docker-compose.yml` use `/srv/eyetracking` as an example; **replace this prefix in all three volume mappings with your actual absolute path on the Raspberry Pi before deployment**. No data-root environment variable is needed. Under that root, prepare three directories:

```text
/srv/eyetracking/
├── config/
│   └── options.yml
├── log/
│   └── eyetracking.log   # created by the server
└── models/
    └── face_detection_yunet_2023mar.onnx
```

Compose mounts `config/` read-only at `/config`, `models/` read-only at `/models`, and `log/` read-write at `/log`. The server writes each structured log entry both to stdout (`docker logs`) and to `/log/eyetracking.log`; without `EYETRACKING_LOG_FILE`, as in GoLand, it logs only to stdout. As in ImageServer, the file rotates automatically at 100 MB, keeps up to three backups for up to 28 days, and compresses old backups. Host `logrotate` is not needed for this file. Docker's own stdout log is separate and follows the Docker daemon's logging configuration. The container runs as root in this preliminary setup, so protect the host configuration directory and its API keys accordingly.

Copy `examples/options.yml` to the host `config/options.yml`, set `auth.enabled` and API keys as needed, and keep `detection.model_path` at `/models/face_detection_yunet_2023mar.onnx` for the container. Place the separately obtained model in the host `models/` directory and verify its SHA-256 against `models/README.md`. Do not copy the host configuration, model or log into the Git repository or image. All three directories must exist before starting Compose; an empty or missing `options.yml` or model will prevent startup.

## Native Docker build on Raspberry Pi

The Dockerfile now has separate OpenCV, Go and runtime stages. It compiles OpenCV 4.13.0 from a SHA-256-checked source archive and builds the Go binary with `CGO_ENABLED=1` and `gocv_specific_modules,gocv_objdetect`. The OpenCV stage defaults to one compiler job (`OPENCV_BUILD_JOBS=1`) to limit memory use on the 4 GB Raspberry Pi. `.dockerignore` keeps local OpenCV artifacts, models, configuration and logs out of the build context.

Build on the Raspberry Pi itself (Debian 12, `arm64`) from `server/`; do not specify an AMD64 platform. Docker will then use native ARM64 base images, without emulation. Prepare `/srv/eyetracking/config/options.yml` and `/srv/eyetracking/models/face_detection_yunet_2023mar.onnx` on that host, or the corresponding paths after you replace the example prefix in Compose. `detection.model_path` in the container configuration must point to `/models/face_detection_yunet_2023mar.onnx`, not to a path from the development VM.

The Dockerfile has **not been built or run yet**. Its runtime library list and the archive checksum must be confirmed by the first user-authorized build on the Pi; if the build reports missing libraries or a checksum mismatch, record the exact error before changing versions or disabling verification. OpenCV compilation can require substantial time and temporary disk space. Base-image tags are versioned but not pinned by digest yet, so the final release remains to be hardened after the first successful build.

## Endpoints

- `GET /healthz` returns process health and basic counters.
- `POST /api/v1/detect` accepts a raw JPEG (`Content-Type: image/jpeg`) and returns a JSON result with `detected`, `confidence`, `image`, `face`, `landmarks`, `center`, `target`, and `processing_ms`. When authorization is enabled, send the configured key as `X-API-Key`.
- `GET /api/v1/latest` returns the last successfully processed device frame and its matching detection result as JSON (`sequence`, `updated_at`, `jpeg_base64`, `detection`). It returns 404 until a device frame arrives and requires `X-API-Key` when authorization is enabled.
- `GET /` opens the latest-frame viewer. It polls once per second and draws the JPEG and model overlay together on Canvas. The API key entered on the page stays in the current tab; it is not saved in browser storage.

For example, with the local configuration where authorization is disabled:

```sh
curl -H 'Content-Type: image/jpeg' --data-binary @photo.jpg http://127.0.0.1:8100/api/v1/detect
```

To publish a frame to the viewer during manual testing, add `X-Frame-Source: esp32-cam` to the POST request. The firmware will use the same header when it is implemented. Ordinary POST requests still get the detection response but do not replace the device frame shown on the page. The source header is not authentication.

```sh
curl -H 'Content-Type: image/jpeg' -H 'X-Frame-Source: esp32-cam' \
  --data-binary @photo.jpg http://127.0.0.1:8100/api/v1/detect
```

The `detection.return_to_center_when_no_face` option defaults to `true`. If no face is found, the response has `detected: false`, `face: null`, `landmarks: null`, and center coordinates. Set the option to `false` to return `center: null` and `target: null` instead; the controller can then keep its current position. Only the largest face is selected. The viewer always draws the configured central square when no face is found.

Only the most recent successfully processed device JPEG and its matching result are kept in RAM. No frame history or disk recording is used. The viewer shows when the latest frame was received so a stopped controller is visible.

The endpoint accepts JPEGs up to `detection.maximum_jpeg_bytes` and `detection.maximum_image_width` × `detection.maximum_image_height`. Invalid images get a 4xx JSON error. While one frame is being processed, another request gets HTTP 503 rather than waiting in a queue. The processing timeout prevents an expired result from being returned, but OpenCV's native call cannot be interrupted mid-inference.

## Model

The YuNet model is not downloaded automatically. See `models/README.md` for the expected filename, source, and SHA-256 checksum. The repository's `server/models/` directory is for local IDE runs; Docker Compose uses `/srv/eyetracking/models/` on the Raspberry Pi (or your replacement absolute path) instead.

The example configuration uses `/models/face_detection_yunet_2023mar.onnx`, which is the path inside the planned container. For a local IDE run, copy the example to an ignored local configuration file and set `detection.model_path` to the absolute path of the model under `server/models`.

The application now loads the detector during startup. Until the model and compatible OpenCV 4.13.0 libraries are present, startup is expected to fail with a detector initialization error.

## Local OpenCV and GoLand

The local OpenCV 4.13.0 build is installed under `server/.native/install/opencv-4.13.0`. The whole `server/.native` directory is ignored by Git.

Configure the GoLand run configuration with (the working directory also resolves `src/internal/pkg/rest/ui`):

- working directory: `/home/maxim/Work/EyeTracking/server`;
- environment variable `EYETRACKING_CONFIG=/home/maxim/Work/EyeTracking/server/config/options.yml`;
- environment variable `PKG_CONFIG_PATH=/home/maxim/Work/EyeTracking/server/.native/install/opencv-4.13.0/lib/pkgconfig`;
- environment variable `LD_LIBRARY_PATH=/home/maxim/Work/EyeTracking/server/.native/install/opencv-4.13.0/lib`;
- in `Run | Edit Configurations`, set **Go tool arguments** to
  `-tags=gocv_specific_modules,gocv_objdetect` (do not put these tags in
  **Program arguments**).

The ignored local configuration already points to the downloaded model under `server/models`. Do not commit local configuration or model files.

## Validation policy

Builds, tests, local server runs, container runs, and Raspberry Pi checks are performed only after an explicit user request.
