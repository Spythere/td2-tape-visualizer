export type LoadingState = 'INIT' | 'LOADING' | 'LOADED' | 'ERROR';

export interface TapePoint {
  time: number;
  speed: number;
  acceleration: number;
}