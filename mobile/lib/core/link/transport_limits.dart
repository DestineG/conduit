// Shared with docs/transport-limits.json.
const kLanFrameLimitBytes = 16777216;
const kRelayFrameLimitBytes = 4194304;
const kWireOverheadReserveBytes = 256;
const kLanChunkLimitBytes = 262144;
const kRelayChunkLimitBytes = 65536;
const kUploadIdleTtl = Duration(minutes: 30);
const kMaxChallengeWindowMs = 60000;
const kPriorityQueueSlots = [32, 64, 16];
const kPriorityQueueWeights = [8, 4, 1];
const kDefaultWsPort = 18420;
const kDefaultDiscoveryPort = int.fromEnvironment(
  'CONDUIT_DISCOVERY_PORT',
  defaultValue: 18421,
);

// Client-side deadlines.
const kLanPongTimeout = Duration(seconds: 6);
const kRelayPongTimeout = Duration(seconds: 10);
const kLanDialTimeout = Duration(seconds: 6);
const kRelayDialTimeout = Duration(seconds: 10);
const kRelayChallengeTimeout = Duration(seconds: 10);
const kRelayReadyTimeout = Duration(seconds: 15);
