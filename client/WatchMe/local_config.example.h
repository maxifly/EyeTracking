#pragma once

// Copy this file to local_config.h in the same folder and edit only that copy.
// local_config.h is ignored by Git. Never commit real network credentials.
constexpr char kWifiSsid[] = "YOUR_2_4_GHZ_WIFI_SSID";
constexpr char kWifiPassword[] = "YOUR_WIFI_PASSWORD";

// Use the VM's LAN address reachable from the ESP32-CAM, not 127.0.0.1.
// 192.0.2.1 is only a documentation placeholder and will not reach your VM.
constexpr char kServerDetectUrl[] = "http://192.0.2.1:8100/api/v1/detect";

// Leave empty only when auth.enabled: false on the server.
constexpr char kApiKey[] = "";
