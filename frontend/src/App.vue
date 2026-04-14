<template>
  <div id="app">
    <button @click="handleSelectFile">WYBIERZ PLIK</button>
    <button @click="handleSelectFile">ZRESETUJ PLIK</button>

    <hr />

    <div v-if="chosenFileName">
      Wybrany plik:
      <b>{{ chosenFileName.split("Documents")[1] || chosenFileName }}</b>
    </div>

    <div v-if="tapeDataState == 'LOADING'">Ładowanie pliku...</div>

    <div v-else-if="tapeDataState == 'ERROR'">
      Ups! Coś poszło nie tak: {{ tapeDataError }}
    </div>

    <div v-else-if="tapeData.length > 0">
      <!-- <div v-for="line in tapeData">
        {{ line.time.toFixed(2) }}s &bull; {{ line.speed.toFixed(2) }}km/h
        &bull; {{ line.acceleration.toFixed(2) }} m/s&sup2;
      </div> -->
      <LineChart :tapeData="tapeData" />
    </div>

    <div v-else>Wybierz plik</div>
  </div>
</template>

<script lang="ts" setup>
import { onMounted, ref } from "vue";
import {
  ReadIntialTapeValues,
  SelectFile,
  StartWatching,
} from "../wailsjs/go/main/App";
import { EventsOn } from "../wailsjs/runtime/runtime";

import { main } from "../wailsjs/go/models";
import { LoadingState } from "./types/common.types";
import LineChart from "./components/LineChart.vue";

const tapeData = ref<main.TapePoint[]>([]);
const tapeDataState = ref<LoadingState>("INIT");
const tapeDataError = ref("");

const chosenFileName = ref("");

onMounted(() => {
  EventsOn("speed_update", (newPoints: main.TapePoint[]) => {
    tapeData.value.push(...newPoints);
  });
});

async function handleSelectFile() {
  tapeDataState.value = "LOADING";
  tapeDataError.value = "";
  chosenFileName.value = "";

  const file = await SelectFile();
  if (!file) return;
  chosenFileName.value = file;

  try {
    const initialTapeData = await ReadIntialTapeValues();
    StartWatching();

    tapeData.value.length = 0;
    tapeData.value.push(...initialTapeData);
    tapeDataState.value = "LOADED";
  } catch (error) {
    tapeDataState.value = "ERROR";
    tapeDataError.value = `${error}`;
  }
}
</script>

<style></style>
