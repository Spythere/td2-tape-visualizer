<template>
  <div class="line-chart">
    <div class="chart-container">
      <canvas id="tape-chart" ref="tape-chart"></canvas>
    </div>
  </div>
</template>

<script lang="ts" setup>
import { onMounted, PropType, useTemplateRef } from "vue";
import { Chart } from "chart.js/auto";
import { EventsOn } from "../../wailsjs/runtime/runtime";
import { TapeLineData } from "../types/common.types";

const props = defineProps({
  tapeData: {
    type: Array as PropType<TapeLineData[]>,
    required: true,
  },
});

const emits = defineEmits(["tapeUpdate"]);
const tapeChart = useTemplateRef<HTMLCanvasElement>("tape-chart");

let chart: Chart | null = null;

onMounted(() => {
  setupChart();

  // EventsOn("tape_update", (newPoints: string[]) => {
  //   emits("tapeUpdate", newPoints);

  //   if (chart) {
  //     chart.data.labels!.push(
  //       ...newPoints.map((d) => parseInt(d.time.toString())),
  //     );

  //     chart.data.datasets[0].data.push(...newPoints.map((d) => d.speed));

  //     chart.update();
  //   }
  // });
});

function setupChart() {
  if (!tapeChart.value) return;

  const filteredData = props.tapeData;

  chart = new Chart(tapeChart.value, {
    type: "line",
    data: {
      labels: filteredData.map((d) => parseInt(d.time.toString())),
      datasets: [
        {
          label: "Prędkość",
          data: filteredData.map((d) => d.speed),
          backgroundColor: "rgba(255,99,132,0.2)",
          borderColor: "rgba(255,99,132,1)",
          pointBorderWidth: 0,
        },
      ],
    },

    options: {
      maintainAspectRatio: false,

      scales: {
        x: {
          title: {
            display: true,
            text: "Czas",
          },
          grid: {
            display: true,
            color: "rgba(255,99,132,0.2)",
          },
          ticks: {
            stepSize: 200,
          },
        },

        y: {
          grid: {
            display: true,
            color: "rgba(255,99,132,0.2)",
          },
          suggestedMax: 200,
        },
      },

      transitions: {
        zoom: {
          animation: {
            duration: 0,
          },
        },
      },

      plugins: {
        zoom: {
          pan: {
            enabled: true,
            mode: "x",
          },

          zoom: {
            wheel: {
              enabled: true,
            },
            pinch: {
              enabled: true,
            },
            drag: {
              enabled: true,
              modifierKey: "shift",
              drawTime: "afterDraw",
            },
            mode: "x",
            scaleMode: "y",
          },
        },
      },
    },
  });

  chart.canvas.width = 1000;
  chart.canvas.height = 350;
}
</script>

<style>
.line-chart {
  width: 100%;
  overflow: auto;
}

.chart-container {
  /* position: relative; */
  height: 350px;
  min-width: 1000px;
}
</style>
