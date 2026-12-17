String formatCompactTokens(int n) {
  if (n < 1000) return '$n';
  // Round in integer units so halfway values carry across suffixes exactly.
  if (n < 999950) return '${((n + 50) ~/ 100 / 10).toStringAsFixed(1)}K';
  if (n < 999950000) {
    return '${((n + 50000) ~/ 100000 / 10).toStringAsFixed(1)}M';
  }
  return '${((n + 5000000) ~/ 10000000 / 100).toStringAsFixed(2)}B';
}
