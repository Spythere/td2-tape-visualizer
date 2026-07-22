<template>
  <div class="tape-content">
    <Speedometer :speed="currentTapeData.speed" />

    <div class="tiles">
      <div class="info-tile">
        <div class="tile-value">
          {{ currentTapeData.acceleration.toFixed(2) }}
          <span class="value-unit">m/s<sup>2</sup></span>
        </div>
        <div class="tile-title">Przyspieszenie</div>
      </div>

      <div class="info-tile">
        <div class="tile-value">
          {{ currentTapeData.brakePressure.toFixed(2) }}
          <span class="value-unit">MPa<sup></sup></span>
        </div>
        <div class="tile-title">Cylinder hamulca</div>
      </div>

      <div class="info-tile">
        <div class="tile-value">
          {{ currentTapeData.mainPressure.toFixed(2) }}
          <span class="value-unit">MPa<sup></sup></span>
        </div>
        <div class="tile-title">Zbiornik główny</div>
      </div>

      <div class="info-tile">
        <div class="tile-value">
          {{ currentTapeData.tractionAmp.toFixed(2) }}
          <span class="value-unit">A<sup></sup></span>
        </div>
        <div class="tile-title">Prąd silników</div>
      </div>
    </div>

    <!-- <div>
      <b>Wykryte linijki taśmy: {{ tapeLines.length }}</b>
    </div>

    <div>
      <b>Ostatni czas: {{ currentTapeData.time }}</b>
    </div> -->

    <!-- <div><b>Prędkość:</b> {{ currentTapeData.speed.toFixed(2) }} km/h</div>

    <div>
      <b>Przysp.:</b> {{ currentTapeData.acceleration.toFixed(2) }} m/s<sup
        >2</sup
      >
    </div> -->

    <!-- <div>
      <b>Cylinder ham.:</b>
      {{ currentTapeData.brakePressure.toFixed(2) }} MPa
    </div> -->

    <!-- <div>
      <b>Zbiornik gł.:</b> {{ currentTapeData.mainPressure.toFixed(2) }} MPa
    </div> -->

    <!-- <div>
      <b>Silniki trakcyjne:</b>
      {{ currentTapeData.tractionAmp.toFixed(2) }} A
    </div>

    <div><b>Hamulec:</b> {{ currentTapeData.reverserDirection }}</div>

    <div><b>Nastawnik jazdy:</b> {{ currentTapeData.controllerState }}</div> -->
  </div>
</template>

<script setup lang="ts">
import { computed, PropType } from "vue";
import { TapeLineData } from "../types/common.types";
import Speedometer from "./Speedometer.vue";

const props = defineProps({
  tapeLines: {
    type: Array as PropType<TapeLineData[]>,
    required: true,
  },
});

const currentTapeData = computed(
  () => props.tapeLines[props.tapeLines.length - 1],
);
</script>

<style scoped>
.tiles {
  display: grid;
  grid-template-columns: repeat(4, 1fr);
  justify-content: center;
  align-items: center;
  gap: 0.5em;
}

.info-tile {
  line-height: 1.5em;
  background-color: var(--clr-bg2);
  padding: 0.5em;
}

.tile-value {
  font-size: 1.2em;
  font-weight: bold;
}

.value-unit {
  color: #ddd;
}

.tile-title {
  color: #ccc;
}

</style>
