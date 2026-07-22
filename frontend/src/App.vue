<template>
  <div id="app">
    <div class="app-container">
      <div class="actions">
        <button class="btn btn-action" @click="handleSelectFile">
          WYBIERZ PLIK
        </button>
        <button class="btn btn-action" @click="handleReset">ZRESETUJ</button>
      </div>

      <hr />

      <div v-if="chosenFileName">
        Wybrany plik:
        <b>{{ chosenFileName.split("Documents")[1] || chosenFileName }}</b>
      </div>

      <div v-if="tapeDataState == 'INIT'">
        Wybierz taśmę z folderu <i>Dokumenty/TTSK/TrainDriver2/Tapes</i>!
      </div>

      <div v-else-if="tapeDataState == 'LOADING'">Przetwarzanie taśmy...</div>

      <div v-else-if="tapeDataState == 'ERROR'">
        Ups! Coś poszło nie tak: {{ tapeDataError }}
      </div>

      <TapeContent :tapeLines="tapeLines" v-else-if="tapeLines.length > 0" />

      <div v-else>Brak danych w wybranej taśmie!</div>
    </div>
  </div>
</template>

<script lang="ts" setup>
import { computed, ref } from "vue";
import { SelectFile, SetupReader, StopWatching } from "../wailsjs/go/main/App";

import { LoadingState, TapeLineData } from "./types/common.types";
import { EventsOn } from "../wailsjs/runtime/runtime";
import TapeContent from "./components/TapeContent.vue";
import Speedometer from "./components/Speedometer.vue";

const tapeLines = ref<TapeLineData[]>([]);
const tapeDataState = ref<LoadingState>("INIT");
const tapeDataError = ref("");

const chosenFileName = ref("");

EventsOn("tape_update", (newLines: string[]) => {
  tapeLines.value.push(...parseTapeLines(newLines));
});

function parseTapeLines(lines: string[]): TapeLineData[] {
  const newTapeData: TapeLineData[] = lines.map((line) => {
    const lineData = line.split("\t");

    return {
      time: Number(lineData[0]),
      speed: Number(lineData[1]),
      acceleration: Number(lineData[2]),
      brakePressure: Number(lineData[8]),
      mainPressure: Number(lineData[9]),
      tractionAmp: Number(lineData[10]),
      controllerState: Number(lineData[11]),
      reverserDirection: Number(lineData[13]),
    };
  });

  return newTapeData;
}

async function handleSelectFile() {
  tapeDataState.value = "INIT";
  tapeDataError.value = "";
  chosenFileName.value = "";

  const file = await SelectFile();
  if (!file) return;
  chosenFileName.value = file;

  try {
    tapeDataState.value = "LOADING";

    const initTapeData = await SetupReader();

    tapeLines.value.length = 0;
    tapeLines.value.push(...parseTapeLines(initTapeData.initLines));

    tapeDataState.value = "LOADED";
  } catch (error) {
    tapeDataState.value = "ERROR";
    tapeDataError.value = `${error}`;
  }
}

async function handleReset() {
  tapeDataState.value = "INIT";
  tapeDataError.value = "";
  tapeLines.value.length = 0;
  chosenFileName.value = "";

  StopWatching();
}
</script>

<style>
#app {
  min-height: 100vh;
  text-align: center;
}

.app-container {
  padding: 0.5em;
}

.actions {
  display: flex;
  justify-content: center;
  gap: 0.5em;
}
</style>
