export type LoadingState = "INIT" | "LOADING" | "LOADED" | "ERROR";

export interface TapeLineData {
  time: number;
  speed: number;
  acceleration: number;
  brakePressure: number;
  mainPressure: number;
  tractionAmp: number;
  mainBrakeState: number;
  controllerState: number;
}
