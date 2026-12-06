(() => {
    "use strict";

    const keyInput = document.getElementById("api-key");
    const status = document.getElementById("status");
    const placeholder = document.getElementById("frame-placeholder");
    const canvas = document.getElementById("frame-canvas");
    const details = document.getElementById("details");
    const faceStatus = document.getElementById("face-status");
    const confidence = document.getElementById("confidence");
    const processingTime = document.getElementById("processing-time");
    const frameAge = document.getElementById("frame-age");
    const context = canvas.getContext("2d");
    const centerSquareRatio = Number(canvas.dataset.centerSquareRatio) || 0.25;

    let lastETag = null;
    let lastUpdatedAt = null;
    let inFlight = false;

    function clearFrame() {
        lastETag = null;
        lastUpdatedAt = null;
        canvas.width = 0;
        canvas.height = 0;
        canvas.classList.add("d-none");
        details.classList.add("d-none");
        placeholder.classList.remove("d-none");
    }

    function updateAge() {
        if (lastUpdatedAt === null) {
            return;
        }
        const ageSeconds = Math.max(0, Math.floor((Date.now() - lastUpdatedAt) / 1000));
        frameAge.textContent = `Кадру ${ageSeconds} с`;
    }

    function drawOverlay(detection) {
        const width = canvas.width;
        const height = canvas.height;
        const lineWidth = Math.max(2, Math.round(Math.min(width, height) / 120));
        context.lineWidth = lineWidth;

        if (detection.detected && detection.face) {
            const face = detection.face;
            context.strokeStyle = "#2be174";
            context.strokeRect(face.x, face.y, face.width, face.height);
            if (detection.center) {
                const center = detection.center;
                context.beginPath();
                context.moveTo(center.x - 6, center.y);
                context.lineTo(center.x + 6, center.y);
                context.moveTo(center.x, center.y - 6);
                context.lineTo(center.x, center.y + 6);
                context.stroke();
            }
        } else {
            const side = Math.min(width, height) * centerSquareRatio;
            context.strokeStyle = "#ffbd32";
            context.strokeRect((width - side) / 2, (height - side) / 2, side, side);
        }
    }

    async function showFrame(snapshot) {
        const image = new Image();
        image.src = `data:image/jpeg;base64,${snapshot.jpeg_base64}`;
        await image.decode();

        const detection = snapshot.detection;
        if (image.naturalWidth !== detection.image.width || image.naturalHeight !== detection.image.height) {
            throw new Error("Размер кадра не совпадает с результатом модели");
        }

        canvas.width = image.naturalWidth;
        canvas.height = image.naturalHeight;
        context.drawImage(image, 0, 0);
        drawOverlay(detection);

        lastUpdatedAt = Date.parse(snapshot.updated_at);
        placeholder.classList.add("d-none");
        canvas.classList.remove("d-none");
        details.classList.remove("d-none");
        faceStatus.textContent = detection.detected ? "Лицо обнаружено" : "Лицо не обнаружено";
        confidence.textContent = detection.detected ? `Уверенность: ${(detection.confidence * 100).toFixed(1)}%` : "";
        processingTime.textContent = `Обработка: ${detection.processing_ms} мс`;
        updateAge();
        status.textContent = "Показан последний кадр контроллера";
    }

    async function pollLatest() {
        if (inFlight) {
            return;
        }
        inFlight = true;
        try {
            const headers = {};
            if (keyInput.value) {
                headers["X-API-Key"] = keyInput.value;
            }
            if (lastETag !== null) {
                headers["If-None-Match"] = lastETag;
            }
            const response = await fetch("/api/v1/latest", {headers, cache: "no-store"});
            if (response.status === 401) {
                clearFrame();
                status.textContent = "Введите действующий API-ключ для просмотра";
                return;
            }
            if (response.status === 404) {
                clearFrame();
                status.textContent = "Ожидаем первый кадр от контроллера…";
                return;
            }
            if (response.status === 304) {
                updateAge();
                return;
            }
            if (!response.ok) {
                status.textContent = `Ошибка получения кадра: HTTP ${response.status}`;
                return;
            }
            const snapshot = await response.json();
            const etag = response.headers.get("ETag");
            if (etag !== lastETag) {
                await showFrame(snapshot);
                lastETag = etag;
            }
            updateAge();
        } catch (error) {
            status.textContent = `Нет связи с сервером: ${error.message}`;
            updateAge();
        } finally {
            inFlight = false;
        }
    }

    pollLatest();
    setInterval(pollLatest, 1000);
})();
