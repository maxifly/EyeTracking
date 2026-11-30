
//#include "esp_http_server.h"
//#include <WiFi.h>
//#include "camera_index.h"
#include "esp_camera.h"
#include "fb_gfx.h"
#include "fd_forward.h"
#include "soc/rtc_cntl_reg.h"  //禁止掉电检测
#include "soc/soc.h"           //禁止掉电检测

//const char* ssid = "Crazy24G";
//const char* password = "gongxifacai668";

// Arduino like analogWrite
// value has to be between 0 and valueMax
#define COUNT_LOW 1638
#define COUNT_HIGH 7864

void ledcAnalogWrite(uint8_t channel, uint32_t value, uint32_t valueMax = 180)
{
  // calculate duty, 8191 from 2 ^ 13 - 1
  if(value > valueMax)value = valueMax;
  uint32_t duty = COUNT_LOW + (((COUNT_HIGH - COUNT_LOW ) / valueMax) * value);
  ledcWrite(channel, duty);
}

int pan_center = 90; // center the pan servo
int tilt_center = 90; // center the tilt servo

// ===== CAMERA_MODEL_AI_THINKER =========
#define LED_BUILTIN       4

#define PWDN_GPIO_NUM     32
#define RESET_GPIO_NUM    -1
#define XCLK_GPIO_NUM      0
#define SIOD_GPIO_NUM     26
#define SIOC_GPIO_NUM     27

#define Y9_GPIO_NUM       35
#define Y8_GPIO_NUM       34
#define Y7_GPIO_NUM       39
#define Y6_GPIO_NUM       36
#define Y5_GPIO_NUM       21
#define Y4_GPIO_NUM       19
#define Y3_GPIO_NUM       18
#define Y2_GPIO_NUM        5
#define VSYNC_GPIO_NUM    25
#define HREF_GPIO_NUM     23
#define PCLK_GPIO_NUM     22

bool initCamera() {
  camera_config_t config;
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
                /*
      XGA(1024x768)
      SVGA(800x600)
      VGA(640x480)
      CIF(400x296)
      QVGA(320x240)
      HQVGA(240x176)
      QQVGA(160x120)
     */
  
  //init with high specs to pre-allocate larger buffers
  if (psramFound()) {
    config.frame_size = FRAMESIZE_UXGA;
    config.jpeg_quality = 10;
    config.fb_count = 2;
  } else {
    config.frame_size = FRAMESIZE_SVGA;
    config.jpeg_quality = 12;
    config.fb_count = 1;
  }
  
  // camera init
  esp_err_t err = esp_camera_init(&config);
  if (err != ESP_OK) {
    return false;
  }
  
  return true;  
}

static inline mtmn_config_t app_mtmn_config()
{
  mtmn_config_t mtmn_config = {0};
  mtmn_config.type = FAST;
  mtmn_config.min_face = 80;
  mtmn_config.pyramid = 0.707;
  mtmn_config.pyramid_times = 4;
  mtmn_config.p_threshold.score = 0.6;
  mtmn_config.p_threshold.nms = 0.7;
  mtmn_config.p_threshold.candidate_number = 20;
  mtmn_config.r_threshold.score = 0.7;
  mtmn_config.r_threshold.nms = 0.7;
  mtmn_config.r_threshold.candidate_number = 10;
  mtmn_config.o_threshold.score = 0.7;
  mtmn_config.o_threshold.nms = 0.7;
  mtmn_config.o_threshold.candidate_number = 1;
  return mtmn_config;
}
mtmn_config_t mtmn_config = app_mtmn_config();

//httpd_handle_t camera_httpd = NULL;

void setup()
{
  pinMode(LED_BUILTIN, OUTPUT);

  WRITE_PERI_REG(RTC_CNTL_BROWN_OUT_REG, 0); //disable brownout detector
  Serial.begin(115200);
  
  Serial.println();

  // Ai-Thinker: pins 2 and 12
  ledcSetup(2, 50, 16); //channel, freq, resolution
  ledcAttachPin(2, 2); // pin, channel

  ledcSetup(4, 50, 16);
  ledcAttachPin(12, 4);

  ledcAnalogWrite(2, 90); // channel, 0-180
  delay(1000);
  ledcAnalogWrite(4, 90);
  
  
  if (!initCamera()) {
    Serial.printf("Failed to initialize camera...");
    return;
  }

  // camera init
  //esp_err_t err = esp_camera_init(&config);
  //if (err != ESP_OK) {
  //  Serial.printf("Camera init failed with error 0x%x", err);
  //  return;
  //}

  sensor_t * s = esp_camera_sensor_get();
  s->set_framesize(s, FRAMESIZE_QVGA);
  s->set_hmirror(s, 1);               //横向镜像
  //s->set_vflip(s, 1);               //横向镜像
  
  //WiFi.begin(ssid, password);
	/*
  while (WiFi.status() != WL_CONNECTED) {
    delay(500);
    Serial.print(".");
  }
  Serial.println("");
  Serial.println("WiFi connected");

  app_httpserver_init();
  socket_server.listen(82);

  Serial.print("Camera Ready! Use 'http://");
  Serial.print(WiFi.localIP());
  Serial.println("' to connect");
  */
  
  mtmn_config = mtmn_init_config();
  Serial.println("Setup complete");

  //digitalWrite(LED_BUILTIN, HIGH); 
}

/*
static esp_err_t index_handler(httpd_req_t *req)
{
  httpd_resp_set_type(req, "text/html");
  httpd_resp_set_hdr(req, "Content-Encoding", "gzip");
  return httpd_resp_send(req, (const char *)index_ov2640_html_gz, index_ov2640_html_gz_len);
}

httpd_uri_t index_uri = {
  .uri       = "/",
  .method    = HTTP_GET,
  .handler   = index_handler,
  .user_ctx  = NULL
};

void app_httpserver_init ()
{
  httpd_config_t config = HTTPD_DEFAULT_CONFIG();
  if (httpd_start(&camera_httpd, &config) == ESP_OK)
    Serial.println("httpd_start");
  {
    httpd_register_uri_handler(camera_httpd, &index_uri);
  }
}
*/

static void draw_face_boxes(dl_matrix3du_t *image_matrix, box_array_t *boxes)
{
  int x, y, w, h, i, half_width, half_height;
  fb_data_t fb;
  fb.width = image_matrix->w;
  fb.height = image_matrix->h;
  fb.data = image_matrix->item;
  fb.bytes_per_pixel = 3;
  fb.format = FB_BGR888;
  for (i = 0; i < boxes->len; i++) {

    // Convoluted way of finding face centre...
    x = ((int)boxes->box[i].box_p[0]);
    w = (int)boxes->box[i].box_p[2] - x + 1;
    half_width = w / 2;
    int face_center_pan = x + half_width; // image frame face centre x co-ordinate

    y = (int)boxes->box[i].box_p[1];
    h = (int)boxes->box[i].box_p[3] - y + 1;
    half_height = h / 2;
    int face_center_tilt = y + half_height;  // image frame face centre y co-ordinate

    //    assume QVGA 320x240
    //    int sensor_width = 320;
    //    int sensor_height = 240;
    //    int lens_fov = 45
    //    float diagonal = sqrt(sq(sensor_width) + sq(sensor_height)); // pixels along the diagonal
    //    float pixels_per_degree = diagonal / lens_fov;
    //    400/45 = 8.89


    int My_centerx = map(face_center_pan, half_width, (320-(half_width)), 0, 180);
    int My_centery = map(face_center_tilt, half_height, (240-(half_height)), 180, 0);


    //Serial.print("X:");
    //Serial.print(w);
    //Serial.print(",");
    //Serial.print(face_center_pan);
    //Serial.print(",");
    //Serial.println(My_centerx);
    
    ledcAnalogWrite(2, My_centerx);
    //ledcAnalogWrite(2, pan_center); // channel, 0-180
    //ledcAnalogWrite(2, face_center_pan);


    //Serial.print("Y:");
    //Serial.print(h);
    //Serial.print(",");
    //Serial.print(face_center_tilt);
    //Serial.print(",");
    //Serial.println(My_centery);

    ledcAnalogWrite(4, My_centery);
    //int reversed_tilt_center = map(tilt_center, 0, 180, 180, 0);
    //ledcAnalogWrite(4, reversed_tilt_center); // channel, 0-180
    //ledcAnalogWrite(4, face_center_tilt);
  }
}

void loop()
{
  //auto client = socket_server.accept();
  
  camera_fb_t * frame;
  frame = esp_camera_fb_get();
  
  //dl_matrix3du_t *image_matrix = NULL;

  dl_matrix3du_t *image_matrix = dl_matrix3du_alloc(1, frame->width, frame->height, 3);
  fmt2rgb888(frame->buf, frame->len, frame->format, image_matrix->item);
 
  esp_camera_fb_return(frame);
 
  box_array_t *boxes = face_detect(image_matrix, &mtmn_config);

  if (boxes != NULL) {
    Serial.println("Faces detected");
    //digitalWrite(LED_BUILTIN, LOW); 
    draw_face_boxes(image_matrix, boxes);  // draw boxes and move servos
  }
  //else digitalWrite(LED_BUILTIN, HIGH);

  dl_matrix3du_free(image_matrix);
}