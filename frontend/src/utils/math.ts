export function calculateNewAverage(
  avgOld: number,
  newValue: number,
  newSize: number,
) {
  return avgOld + (newValue - avgOld) / newSize;
}
