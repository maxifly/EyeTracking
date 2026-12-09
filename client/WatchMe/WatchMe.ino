#include <Arduino.h>
#include <ArduinoJson.h>
#include <HTTPClient.h>
#include <WiFi.h>
#include <WiFiClient.h>
#include <WebServer.h>
#include <stdio.h>
#include "esp_camera.h"
#include "soc/rtc_cntl_reg.h"
#include "soc/soc.h"
#include "local_config.h"

// Existing servo setup for the AI Thinker ESP32-CAM.
#define COUNT_LOW 1638
#define COUNT_HIGH 7864
#define LED_BUILTIN 4

#define PWDN_GPIO_NUM 32
#define RESET_GPIO_NUM -1
#define XCLK_GPIO_NUM 0
#define SIOD_GPIO_NUM 26
#define SIOC_GPIO_NUM 27
#define Y9_GPIO_NUM 35
#define Y8_GPIO_NUM 34
#define Y7_GPIO_NUM 39
#define Y6_GPIO_NUM 36
#define Y5_GPIO_NUM 21
#define Y4_GPIO_NUM 19
#define Y3_GPIO_NUM 18
#define Y2_GPIO_NUM 5
#define VSYNC_GPIO_NUM 25
#define HREF_GPIO_NUM 23
#define PCLK_GPIO_NUM 22

constexpr uint32_t kFrameIntervalMs = 200; // At most five requests per second.
constexpr uint32_t kWifiRetryMs = 5000;
constexpr uint16_t kHttpTimeoutMs = 7000;
// Servo travel relative to the original mapping: 0 = center, 100 = original range.
constexpr int kPanTravelPercent = 50;
constexpr int kTiltTravelPercent = 50;

bool cameraReady = false;
bool cameraSettingsServerStarted = false;
uint32_t lastWifiAttemptMs = 0;
WebServer cameraSettingsServer(80);

const char kCameraSettingsPage[] PROGMEM = R"HTML(
<!doctype html>
<html lang="ru">
<head>
  <meta charset="utf-8">
  <meta name="viewport" content="width=device-width, initial-scale=1">
  <title>Настройки камеры ESP32-CAM</title>
  <style>
    body { font: 16px system-ui, sans-serif; max-width: 34rem; margin: 2rem auto; padding: 0 1rem; }
    label { display: grid; grid-template-columns: 1fr 2rem; gap: .5rem; margin: 1.5rem 0; }
    input { grid-column: 1 / 3; width: 100%; }
    output { text-align: right; }
  </style>
</head>
<body>
  <h1>Настройки камеры</h1>
  <p>Изменения действуют до перезагрузки контроллера. Изображение остаётся на странице сервера.</p>
  <label>Яркость <output id="brightness-value">—</output>
    <input type="range" name="brightness" min="-2" max="2" step="1">
  </label>
  <label>Контрастность <output id="contrast-value">—</output>
    <input type="range" name="contrast" min="-2" max="2" step="1">
  </label>
  <label>Насыщенность <output id="saturation-value">—</output>
    <input type="range" name="saturation" min="-2" max="2" step="1">
  </label>
  <label>Автоэкспозиция (ae_level) <output id="ae_level-value">—</output>
    <input type="range" name="ae_level" min="-2" max="2" step="1">
  </label>
  <p id="status">Чтение настроек…</p>
  <script>
    const status = document.getElementById('status');
    const sliders = document.querySelectorAll('input[type="range"]');
    function showValue(slider) {
      document.getElementById(slider.name + '-value').textContent = slider.value;
    }
    async function loadSettings() {
      const response = await fetch('/status', {cache: 'no-store'});
      if (!response.ok) throw new Error('HTTP ' + response.status);
      const settings = await response.json();
      for (const slider of sliders) {
        slider.value = settings[slider.name];
        showValue(slider);
      }
    }
    for (const slider of sliders) {
      slider.addEventListener('input', () => showValue(slider));
      slider.addEventListener('change', async () => {
        status.textContent = 'Применение…';
        try {
          const response = await fetch('/settings', {
            method: 'POST',
            body: new URLSearchParams({name: slider.name, value: slider.value})
          });
          if (!response.ok) throw new Error('HTTP ' + response.status);
          await loadSettings();
          status.textContent = 'Настройка применена';
        } catch (error) {
          status.textContent = 'Не удалось применить: ' + error.message;
        }
      });
    }
    loadSettings().then(() => { status.textContent = 'Готово'; })
      .catch(error => { status.textContent = 'Не удалось прочитать настройки: ' + error.message; });
  </script>
</body>
</html>
)HTML";

struct ServoTarget {
  int pan;
  int tilt;
};

void ledcAnalogWrite(uint8_t channel, uint32_t value, uint32_t valueMax = 180)
{
  if (value > valueMax) value = valueMax;
  uint32_t duty = COUNT_LOW + (((COUNT_HIGH - COUNT_LOW) / valueMax) * value);
  ledcWrite(channel, duty);
}

bool initCamera()
{
  camera_config_t config = {};
  config.ledc_channel = LEDC_CHANNEL_0;
  config.ledc_timer = LEDC_TIMER_0;
  config.pin_d0 = Y2_GPIO_NUM;
  config.pin_d1 = Y3_GPIO_NUM;
  config.pin_d2 = Y4_GPIO_NUM;
  config.pin_d3 = Y5_GPIO_NUM;
  config.pin_d4 = Y6_GPIO_NUM;
  config.pin_d5 = Y7_GPIO_NUM;
  config.pin_d6 = Y8_GPIO_NUM;
  config.pin_d7 = Y9_GPIO_NUM;
  config.pin_xclk = XCLK_GPIO_NUM;
  config.pin_pclk = PCLK_GPIO_NUM;
  config.pin_vsync = VSYNC_GPIO_NUM;
  config.pin_href = HREF_GPIO_NUM;
  config.pin_sscb_sda = SIOD_GPIO_NUM;
  config.pin_sscb_scl = SIOC_GPIO_NUM;
  config.pin_pwdn = PWDN_GPIO_NUM;
  config.pin_reset = RESET_GPIO_NUM;
  config.xclk_freq_hz = 20000000;
  config.pixel_format = PIXFORMAT_JPEG;

  if (psramFound()) {
    config.frame_size = FRAMESIZE_UXGA;
    config.jpeg_quality = 10;
    config.fb_count = 2;
  } else {
    config.frame_size = FRAMESIZE_SVGA;
    config.jpeg_quality = 12;
    config.fb_count = 1;
  }

  if (esp_camera_init(&config) != ESP_OK) return false;

  sensor_t *sensor = esp_camera_sensor_get();
  if (sensor == nullptr) return false;
  sensor->set_framesize(sensor, FRAMESIZE_QVGA);
  sensor->set_hmirror(sensor, 1);
  sensor->set_ae_level(sensor, 2);
  return true;
}

void serveCameraSettingsPage()
{
  cameraSettingsServer.sendHeader("Cache-Control", "no-store");
  cameraSettingsServer.send_P(200, "text/html; charset=utf-8", kCameraSettingsPage);
}

void serveCameraSettingsStatus()
{
  sensor_t *sensor = esp_camera_sensor_get();
  if (sensor == nullptr) {
    cameraSettingsServer.send(503, "text/plain", "Camera unavailable");
    return;
  }

  char response[128];
  snprintf(response, sizeof(response),
           "{\"brightness\":%d,\"contrast\":%d,\"saturation\":%d,\"ae_level\":%d}",
           sensor->status.brightness, sensor->status.contrast,
           sensor->status.saturation, sensor->status.ae_level);
  cameraSettingsServer.sendHeader("Cache-Control", "no-store");
  cameraSettingsServer.send(200, "application/json", response);
}

void applyCameraSetting()
{
  if (!cameraSettingsServer.hasArg("name") || !cameraSettingsServer.hasArg("value")) {
    cameraSettingsServer.send(400, "text/plain", "Missing setting name or value");
    return;
  }

  const String name = cameraSettingsServer.arg("name");
  const String requested = cameraSettingsServer.arg("value");
  const int value = requested.toInt();
  if (value < -2 || value > 2 || String(value) != requested) {
    cameraSettingsServer.send(400, "text/plain", "Value must be an integer from -2 to 2");
    return;
  }

  sensor_t *sensor = esp_camera_sensor_get();
  if (sensor == nullptr) {
    cameraSettingsServer.send(503, "text/plain", "Camera unavailable");
    return;
  }

  int result = -1;
  if (name == "brightness") result = sensor->set_brightness(sensor, value);
  else if (name == "contrast") result = sensor->set_contrast(sensor, value);
  else if (name == "saturation") result = sensor->set_saturation(sensor, value);
  else if (name == "ae_level") result = sensor->set_ae_level(sensor, value);
  else {
    cameraSettingsServer.send(400, "text/plain", "Unknown setting");
    return;
  }

  if (result != 0) {
    cameraSettingsServer.send(500, "text/plain", "Camera rejected setting");
    return;
  }
  cameraSettingsServer.send(200, "text/plain", "OK");
}

bool readTarget(Stream &response, int frameWidth, int frameHeight, ServoTarget &target)
{
  StaticJsonDocument<1024> document;
  DeserializationError error = deserializeJson(document, response);
  if (error || !document["detected"].is<bool>()) return false;

  JsonObjectConst image = document["image"].as<JsonObjectConst>();
  JsonObjectConst center = document["center"].as<JsonObjectConst>();
  if (image.isNull() || center.isNull() ||
      !image["width"].is<int>() || !image["height"].is<int>() ||
      !center["x"].is<int>() || !center["y"].is<int>()) return false;

  const int width = image["width"].as<int>();
  const int height = image["height"].as<int>();
  const int x = center["x"].as<int>();
  const int y = center["y"].as<int>();
  if (width != frameWidth || height != frameHeight ||
      width <= 0 || height <= 0 || x < 0 || x >= width || y < 0 || y >= height) return false;

  int halfWidth = 0;
  int halfHeight = 0;
  if (document["detected"].as<bool>()) {
    JsonObjectConst face = document["face"].as<JsonObjectConst>();
    if (face.isNull() || !face["width"].is<int>() || !face["height"].is<int>()) return false;
    const int faceWidth = face["width"].as<int>();
    const int faceHeight = face["height"].as<int>();
    if (faceWidth <= 0 || faceWidth > width || faceHeight <= 0 || faceHeight > height) return false;
    halfWidth = faceWidth / 2;
    halfHeight = faceHeight / 2;
  }

  // Keep the original face-size-aware mapping and inverted tilt, but reduce
  // the deviation from 90 degrees independently for each servo.
  // A no-face center uses the full frame and stays at the neutral 90 degrees.
  if (width - halfWidth <= halfWidth || height - halfHeight <= halfHeight) return false;
  const long pan = map(x, halfWidth, width - halfWidth, 0, 180);
  const long tilt = map(y, halfHeight, height - halfHeight, 180, 0);
  target.pan = constrain(90L + (pan - 90L) * kPanTravelPercent / 100L, 0L, 180L);
  target.tilt = constrain(90L + (tilt - 90L) * kTiltTravelPercent / 100L, 0L, 180L);
  return true;
}

bool detectFrame(camera_fb_t *frame, ServoTarget &target)
{
  WiFiClient client;
  HTTPClient http;
  http.useHTTP10(true); // Stream the JSON body without chunked transfer encoding.
  http.setConnectTimeout(2000);
  http.setTimeout(kHttpTimeoutMs);
  if (!http.begin(client, kServerDetectUrl)) {
    Serial.println("Cannot open server URL");
    return false;
  }

  http.addHeader("Content-Type", "image/jpeg");
  http.addHeader("X-Frame-Source", "esp32-cam");
  if (kApiKey[0] != '\0') http.addHeader("X-API-Key", kApiKey);

  const int status = http.POST(frame->buf, frame->len);
  bool hasTarget = false;
  if (status == HTTP_CODE_OK) {
    hasTarget = readTarget(http.getStream(), frame->width, frame->height, target);
    if (!hasTarget) Serial.println("No valid target in server response; holding servos");
  } else {
    Serial.printf("Detection request failed (HTTP %d); holding servos\n", status);
  }
  http.end();
  return hasTarget;
}

void setup()
{
  pinMode(LED_BUILTIN, OUTPUT);
  WRITE_PERI_REG(RTC_CNTL_BROWN_OUT_REG, 0); // Preserved from the original sketch.
  Serial.begin(115200);

  // AI Thinker wiring from the original sketch: servo pins 2 and 12.
  ledcSetup(2, 50, 16);
  ledcAttachPin(2, 2);
  ledcSetup(4, 50, 16);
  ledcAttachPin(12, 4);
  ledcAnalogWrite(2, 90);
  delay(1000);
  ledcAnalogWrite(4, 90);

  cameraReady = initCamera();
  if (!cameraReady) {
    Serial.println("Failed to initialize camera; servos remain centered");
    return;
  }

  cameraSettingsServer.on("/", HTTP_GET, serveCameraSettingsPage);
  cameraSettingsServer.on("/status", HTTP_GET, serveCameraSettingsStatus);
  cameraSettingsServer.on("/settings", HTTP_POST, applyCameraSetting);

  WiFi.mode(WIFI_STA);
  WiFi.begin(kWifiSsid, kWifiPassword);
  lastWifiAttemptMs = millis();
  Serial.println("Camera ready; connecting to Wi-Fi");
}

void loop()
{
  if (!cameraReady) {
    delay(1000);
    return;
  }

  if (WiFi.status() != WL_CONNECTED) {
    if (cameraSettingsServerStarted) {
      cameraSettingsServer.stop();
      cameraSettingsServerStarted = false;
    }
    if (millis() - lastWifiAttemptMs >= kWifiRetryMs) {
      WiFi.begin(kWifiSsid, kWifiPassword);
      lastWifiAttemptMs = millis();
      Serial.println("Retrying Wi-Fi; holding servos");
    }
    delay(kFrameIntervalMs);
    return;
  }

  if (!cameraSettingsServerStarted) {
    cameraSettingsServer.begin();
    cameraSettingsServerStarted = true;
    Serial.print("Wi-Fi connected; IP address: ");
    Serial.println(WiFi.localIP());
    Serial.print("Camera settings: http://");
    Serial.print(WiFi.localIP());
    Serial.println("/");
  }
  cameraSettingsServer.handleClient();

  camera_fb_t *frame = esp_camera_fb_get();
  if (frame == nullptr) {
    Serial.println("Cannot capture frame; holding servos");
    delay(kFrameIntervalMs);
    return;
  }

  ServoTarget target = {};
  const bool hasTarget = detectFrame(frame, target);
  esp_camera_fb_return(frame);
  if (hasTarget) {
    ledcAnalogWrite(2, target.pan);
    ledcAnalogWrite(4, target.tilt);
  }
  cameraSettingsServer.handleClient();
  delay(kFrameIntervalMs);
}
