import { createApp } from "vue";
import App from "./App.vue";
import "./style.css";

import { Chart } from "chart.js";
import zoomPlugin from "chartjs-plugin-zoom";

Chart.register(zoomPlugin);

createApp(App).mount("#app");
