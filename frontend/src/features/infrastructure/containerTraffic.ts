export interface ContainerTrafficPoint {
  sampledAt: number
  receivedBytes: number
  sentBytes: number
  receivedBytesPerSecond: number
  sentBytesPerSecond: number
  receivedPacketsPerSecond?: number
  sentPacketsPerSecond?: number
  receivedErrorsPerSecond?: number
  sentErrorsPerSecond?: number
  receivedDroppedPerSecond?: number
  sentDroppedPerSecond?: number
}
