<template>
  <canvas
    class="speedometer"
    ref="speedometer"
    width="400"
    height="300"
  ></canvas>
</template>

<script lang="ts" setup>
import { onMounted, onUnmounted, useTemplateRef } from "vue";

const props = defineProps({
  speed: {
    type: Number,
    required: true,
  },
});

onMounted(() => {
  ctx = canvas.value?.getContext("2d") || null;

  resize();
  animate();

  window.addEventListener("resize", resize);
});

onUnmounted(() => {
  isStopped = true;
  window.removeEventListener("resize", resize);
});

let canvas = useTemplateRef("speedometer");
let ctx = canvas.value?.getContext("2d") || null;

const maxSpeed = 200;
let isStopped = false;

function resize() {
  if (!ctx || !canvas.value) return;

  const ratio = window.devicePixelRatio || 1;

  const rect = canvas.value.getBoundingClientRect();
  canvas.value.width = rect.width * ratio;
  canvas.value.height = rect.height * ratio;

  ctx.setTransform(ratio, 0, 0, ratio, 0, 0);

  draw();
}

function draw() {
  if (!ctx || !canvas.value) return;

  const w = canvas.value.clientWidth;
  const h = canvas.value.clientHeight;

  ctx.clearRect(0, 0, w, h);

  const cx = w / 2;
  const cy = (h * 2) / 3;

  const radius = Math.min(w * 0.42, h * 0.85);

  const lineWidth = radius * 0.15;
  const tickLength = radius * 0.09;
  const fontSize = radius * 0.12;
  const needleWidth = radius * 0.03;

  let startAngle = (7 * Math.PI) / 8;
  let endAngle = Math.PI / 8;

  // Background
  ctx.beginPath();
  ctx.lineWidth = lineWidth;
  ctx.strokeStyle = "#ddd";
  ctx.arc(cx, cy, radius, startAngle, endAngle);
  ctx.stroke();

  const gradient = ctx.createLinearGradient(cx - radius, 0, cx + radius, 0);
  gradient.addColorStop(0, "#28a745");
  gradient.addColorStop(0.5, "#ffc107");
  gradient.addColorStop(1, "#dc3545");

  ctx.beginPath();
  ctx.strokeStyle = gradient;
  ctx.lineWidth = lineWidth;
  ctx.arc(cx, cy, radius, startAngle, endAngle);
  ctx.stroke();

  // Line ticks and text
  ctx.lineWidth = 2;
  ctx.strokeStyle = "#ccc";
  ctx.fillStyle = "#ccc";
  ctx.font = `${fontSize}px sans-serif`;
  ctx.textAlign = "center";
  ctx.textBaseline = "middle";

  for (let i = 0; i <= 10; i++) {
    const a = startAngle + Math.PI * (i / 8);

    const x1 = cx + Math.cos(a) * (radius - lineWidth / 2);
    const y1 = cy + Math.sin(a) * (radius - lineWidth / 2);

    const x2 = cx + Math.cos(a) * (radius - lineWidth / 2 - tickLength);
    const y2 = cy + Math.sin(a) * (radius - lineWidth / 2 - tickLength);

    const text = `${i * 20}`;
    const textMes = ctx.measureText(text);

    ctx.beginPath();
    ctx.moveTo(x1, y1);
    ctx.lineTo(x2, y2);
    ctx.stroke();

    const lx =
      cx +
      Math.cos(a) *
        (radius - lineWidth / 2 - tickLength - textMes.width / 2 - 3);

    const ly = cy + Math.sin(a) * (radius - lineWidth / 2 - tickLength - 12);

    ctx.fillText(text, lx, ly);
  }

  // Indication needle
  const angle = startAngle + (Math.PI * (props.speed / maxSpeed) * 10) / 8;

  ctx.save();
  ctx.translate(cx, cy);
  ctx.rotate(angle - Math.PI / 2);

  ctx.fillStyle = "#ccc";
  ctx.beginPath();
  ctx.moveTo(-needleWidth, 0);
  ctx.lineTo(0, radius * 0.6);
  ctx.lineTo(needleWidth, 0);
  ctx.closePath();
  ctx.fill();

  ctx.restore();

  // Indication circle hub
  ctx.beginPath();
  ctx.arc(cx, cy, radius * 0.06, 0, Math.PI * 2);
  ctx.fillStyle = "#111";
  ctx.fill();

  // Speed text
  ctx.fillStyle = "#aaa";
  ctx.font = `bold ${radius * 0.28}px sans-serif`;
  ctx.fillText(props.speed.toFixed(1), cx, cy + h / 8);

  //   ctx.font = `${radius * 0.12}px sans-serif`;
  //   ctx.fillStyle = "#666";
  //   ctx.fillText("km/h", cx, cy - radius * 0.22);
}

function animate() {
  if (isStopped) return;

  draw();
  requestAnimationFrame(animate);
}
</script>

<style scoped></style>
