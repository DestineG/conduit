import 'dart:convert';
import 'dart:io';

import 'package:conduit_mobile/core/link/transport_limits.dart';
import 'package:flutter_test/flutter_test.dart';

void main() {
  test('mobile limits match the shared transport contract', () {
    final limits = jsonDecode(
      File('../docs/transport-limits.json').readAsStringSync(),
    ) as Map<String, dynamic>;
    expect(kLanFrameLimitBytes, limits['lan_frame_limit_bytes']);
    expect(kRelayFrameLimitBytes, limits['relay_frame_limit_bytes']);
    expect(kWireOverheadReserveBytes, limits['wire_overhead_reserve_bytes']);
    expect(kLanChunkLimitBytes, limits['lan_chunk_limit_bytes']);
    expect(kRelayChunkLimitBytes, limits['relay_chunk_limit_bytes']);
    expect(kUploadIdleTtl.inMilliseconds, limits['upload_idle_ttl_ms']);
    expect(kMaxChallengeWindowMs, limits['max_challenge_window_ms']);
    expect(kPriorityQueueSlots, limits['priority_queue_slots']);
    expect(kPriorityQueueWeights, limits['priority_queue_weights']);
    expect(kDefaultWsPort, limits['default_ws_port']);
    expect(kDefaultDiscoveryPort, limits['default_discovery_port']);
  });
  test('client deadlines allow slower relay connections', () {
    expect(kLanPongTimeout, const Duration(seconds: 6));
    expect(kRelayPongTimeout, const Duration(seconds: 10));
    expect(kLanDialTimeout, const Duration(seconds: 6));
    expect(kRelayDialTimeout, const Duration(seconds: 10));
    expect(kRelayChallengeTimeout, const Duration(seconds: 10));
    expect(kRelayReadyTimeout, const Duration(seconds: 15));
  });
}
