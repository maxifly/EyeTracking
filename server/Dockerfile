ARG GO_VERSION=1.21.3
ARG OPENCV_VERSION=4.13.0

# Native build on the Docker host. On the Raspberry Pi this stage is arm64.
FROM debian:bookworm AS opencv-builder

ARG OPENCV_VERSION
ARG OPENCV_SHA256=431cb489d275da26526581c6735d7d7c0b00f190fe940b3217d386b77aef52c7
ARG OPENCV_BUILD_JOBS=1

RUN apt-get update \
    && apt-get install --yes --no-install-recommends \
        build-essential ca-certificates cmake curl libjpeg-dev libpng-dev \
        ninja-build pkg-config unzip zlib1g-dev \
    && rm -rf /var/lib/apt/lists/*

WORKDIR /work

RUN curl --fail --location --retry 3 \
        "https://codeload.github.com/opencv/opencv/zip/refs/tags/${OPENCV_VERSION}" \
        --output opencv.zip \
    && echo "${OPENCV_SHA256}  opencv.zip" | sha256sum --check - \
    && unzip -q opencv.zip \
    && rm opencv.zip \
    && cmake -S "opencv-${OPENCV_VERSION}" -B build -G Ninja \
        -DCMAKE_BUILD_TYPE=Release \
        -DCMAKE_INSTALL_PREFIX=/opt/opencv \
        -DBUILD_SHARED_LIBS=ON \
        -DBUILD_LIST=core,imgproc,imgcodecs,dnn,objdetect \
        -DBUILD_TESTS=OFF -DBUILD_PERF_TESTS=OFF -DBUILD_EXAMPLES=OFF \
        -DBUILD_JAVA=OFF -DBUILD_opencv_python2=OFF -DBUILD_opencv_python3=OFF \
        -DBUILD_opencv_apps=OFF -DOPENCV_GENERATE_PKGCONFIG=ON \
        -DBUILD_PROTOBUF=ON -DWITH_PROTOBUF=ON -DOPENCV_DNN_OPENCL=OFF \
        -DWITH_FFMPEG=OFF -DWITH_GSTREAMER=OFF -DWITH_V4L=OFF \
        -DWITH_GTK=OFF -DWITH_QT=OFF -DWITH_OPENCL=OFF \
        -DWITH_IPP=OFF -DWITH_TBB=OFF -DWITH_OPENMP=OFF -DWITH_LAPACK=OFF \
        -DWITH_TIFF=OFF -DWITH_WEBP=OFF -DWITH_OPENEXR=OFF \
        -DWITH_JPEG=ON -DWITH_PNG=ON \
    && cmake --build build --parallel "${OPENCV_BUILD_JOBS}" \
    && cmake --install build \
    && install -Dm644 "opencv-${OPENCV_VERSION}/LICENSE" /opt/opencv/share/licenses/opencv/LICENSE \
    && rm -rf build "opencv-${OPENCV_VERSION}"

FROM golang:${GO_VERSION}-bookworm AS go-builder

RUN apt-get update \
    && apt-get install --yes --no-install-recommends \
        g++ libjpeg-dev libpng-dev pkg-config zlib1g-dev \
    && rm -rf /var/lib/apt/lists/*

COPY --from=opencv-builder /opt/opencv /opt/opencv

ENV PKG_CONFIG_PATH=/opt/opencv/lib/pkgconfig \
    LD_LIBRARY_PATH=/opt/opencv/lib

WORKDIR /app

COPY src/go.mod src/go.sum ./
RUN go mod download

COPY src/ ./
RUN CGO_ENABLED=1 GOOS=linux go build \
        -tags=gocv_specific_modules,gocv_objdetect \
        -trimpath -ldflags="-s -w" -o eyetracking .

FROM debian:bookworm-slim

RUN apt-get update \
    && apt-get install --yes --no-install-recommends \
        ca-certificates libatomic1 libgcc-s1 libjpeg62-turbo libpng16-16 libstdc++6 tzdata zlib1g \
    && rm -rf /var/lib/apt/lists/*

WORKDIR /app

COPY --from=go-builder /app/eyetracking ./eyetracking
COPY --from=opencv-builder /opt/opencv/lib /opt/opencv/lib
COPY --from=opencv-builder /opt/opencv/share/licenses/opencv/LICENSE /licenses/opencv/LICENSE
COPY --from=go-builder /go/pkg/mod/gocv.io/x/gocv@v0.43.0/LICENSE.txt /licenses/gocv/LICENSE.txt
COPY src/internal/pkg/rest/ui ./src/internal/pkg/rest/ui
RUN mkdir -p /config /log

ENV LD_LIBRARY_PATH=/opt/opencv/lib \
    EYETRACKING_CONFIG=/config/options.yml \
    EYETRACKING_LOG_FILE=/log/eyetracking.log

EXPOSE 8100

ENTRYPOINT ["./eyetracking"]
