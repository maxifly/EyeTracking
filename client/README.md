# ESP32-CAM client

The first integration uses the existing `WatchMe/WatchMe.ino` camera and servo wiring. In Arduino IDE, select **AI Thinker ESP32-CAM** with the ESP32 board package **1.0.6**. Install **ArduinoJson 6.x** through Library Manager; it is an additional dependency for parsing the server response.

Copy `WatchMe/local_config.example.h` to `WatchMe/local_config.h` and fill in the Wi-Fi SSID/password and the VM's address. The URL must point to `http://<reachable-VM-IP>:8100/api/v1/detect`, not to `127.0.0.1`. If the server has `auth.enabled: true`, also enter its API key; otherwise leave `kApiKey` empty. The local header is ignored by Git. Do not copy real credentials into the example file or commit them. The current HTTP connection is not encrypted, so use only a trusted local network.

The sketch captures a QVGA JPEG and sends its original bytes in `POST /api/v1/detect` with `Content-Type: image/jpeg` and `X-Frame-Source: esp32-cam`. It optionally sends `X-API-Key`. The response coordinates drive the existing servos. With no face, the server decides whether `center` is the frame center or `null`; `null`, an HTTP error, malformed JSON, or a disconnected Wi-Fi network leaves the servos at their last position. Frames are not queued or saved to disk.

Before uploading, adjust `kPanTravelPercent` and `kTiltTravelPercent` near the top of `WatchMe/WatchMe.ino` to tune horizontal and vertical servo travel separately. Both start at `50`: this halves the old deviation from the neutral 90° position. Use values from `0` (stay centered) to `100` (original travel); lower values reduce movement. The direction of each servo is unchanged.

Build and upload manually in Arduino IDE when ready; the agent does not run them automatically. Start the server on the VM and open `http://<reachable-VM-IP>:8100/` to see the last processed device frame and overlay. Check a face, an empty frame, and an unavailable server while observing the servos and Serial Monitor at 115200 baud. If authorization is enabled, enter the same API key in the web page to read the latest frame.
