<template>
  <div class="chart-container">
    <!-- <div :style="{ width: tapeData.length * 2 + 'px', height: '500px' }"> -->
      <canvas id="tape-chart" ref="tape-chart"></canvas>
    <!-- </div> -->
  </div>
</template>

<script lang="ts" setup>
import { onMounted, PropType, useTemplateRef } from "vue";
import { TapePoint } from "../types/common.types";
import { Chart } from "chart.js/auto";

const props = defineProps({
  tapeData: {
    type: Array as PropType<TapePoint[]>,
    required: true,
  },
});

const tapeChart = useTemplateRef<HTMLCanvasElement>("tape-chart");

onMounted(() => {
  setupChart();
});

function setupChart() {
  if (!tapeChart.value) return;

  const filteredData = props.tapeData;

  new Chart(tapeChart.value, {
    type: "line",
    data: {
      labels: filteredData.map((d) => parseInt(d.time.toString())),
      datasets: [
        {
          label: "Prędkość",
          data: filteredData.map((d) => d.speed),
        },
      ],
    },
    options: {
      scales: {
        x: {
          title: {
            display: true,
            text: "Czas",
          },
        },
      },
    },
  });
}
</script>

<style>
.chart-container {
  width: 100%;
  overflow-x: auto;
  overflow-y: hidden;
}
</style>
