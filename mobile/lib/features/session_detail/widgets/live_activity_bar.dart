import 'dart:async';

import 'package:material_ui/material_ui.dart';

import '../../../theme/conduit_theme.dart';

/// Pulsing live activity indicator rendered at the bottom of the timeline
/// whenever a session is `RUNNING`. Computes elapsed duration from the
/// gateway's authoritative `startedAtMs` against server-skew-corrected wall
/// clock (`nowMsProvider`), so re-entering or scrolling never resets to 0s.
class LiveActivityBar extends StatefulWidget {
  const LiveActivityBar({
    super.key,
    required this.activityLabel,
    this.startedAtMs = 0,
    this.nowMsProvider,
    this.onTap,
    this.actionHint,
  });

  final String activityLabel;
  final int startedAtMs;
  final int Function()? nowMsProvider;
  final VoidCallback? onTap;
  final String? actionHint;

  static String formatElapsed(int secs) {
    if (secs < 60) return '${secs}s';
    if (secs < 3600) {
      final m = secs ~/ 60;
      final s = secs % 60;
      return '${m}m ${s.toString().padLeft(2, '0')}s';
    }
    final h = secs ~/ 3600;
    final m = (secs % 3600) ~/ 60;
    return '${h}h ${m.toString().padLeft(2, '0')}m';
  }

  @override
  State<LiveActivityBar> createState() => _LiveActivityBarState();
}

class _LiveActivityBarState extends State<LiveActivityBar>
    with SingleTickerProviderStateMixin {
  late final AnimationController _pulseController;
  Timer? _elapsedTimer;
  late int _anchorMs;
  int _elapsedSeconds = 0;

  int _nowMs() =>
      widget.nowMsProvider?.call() ?? DateTime.now().millisecondsSinceEpoch;

  int _computeElapsed() {
    final diff = (_nowMs() - _anchorMs) ~/ 1000;
    return diff > 0 ? diff : 0;
  }

  @override
  void initState() {
    super.initState();
    _anchorMs = widget.startedAtMs > 0 ? widget.startedAtMs : _nowMs();
    _elapsedSeconds = _computeElapsed();
    _pulseController = AnimationController(
      vsync: this,
      duration: const Duration(milliseconds: 900),
    )..repeat(reverse: true);
    _elapsedTimer = Timer.periodic(const Duration(seconds: 1), (_) {
      if (!mounted) return;
      final next = _computeElapsed();
      if (next != _elapsedSeconds) {
        setState(() => _elapsedSeconds = next);
      }
    });
  }

  @override
  void didUpdateWidget(covariant LiveActivityBar oldWidget) {
    super.didUpdateWidget(oldWidget);
    if (widget.startedAtMs > 0 && widget.startedAtMs != _anchorMs) {
      _anchorMs = widget.startedAtMs;
      _elapsedSeconds = _computeElapsed();
    }
  }

  @override
  void dispose() {
    _elapsedTimer?.cancel();
    _pulseController.dispose();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    final label = widget.activityLabel.trim().isNotEmpty
        ? widget.activityLabel.trim()
        : 'Agent 正在思考与执行...';

    final card = Container(
      padding: const EdgeInsets.symmetric(horizontal: 14, vertical: 11),
      decoration: BoxDecoration(
        color: ConduitColors.emerald.withValues(alpha: 0.08),
        borderRadius: BorderRadius.circular(12),
        border: Border.all(
          color: ConduitColors.emerald.withValues(alpha: 0.35),
        ),
      ),
      child: Row(
        children: [
          FadeTransition(
            opacity: Tween<double>(begin: 0.35, end: 1.0)
                .animate(_pulseController),
            child: Container(
              width: 9,
              height: 9,
              decoration: const BoxDecoration(
                color: ConduitColors.emerald,
                shape: BoxShape.circle,
              ),
            ),
          ),
          const SizedBox(width: 10),
          Expanded(
            child: Text(
              label,
              style: const TextStyle(
                fontSize: 13,
                fontWeight: FontWeight.w500,
                color: ConduitColors.textPrimary,
              ),
              overflow: TextOverflow.ellipsis,
            ),
          ),
          if (widget.actionHint != null) ...[
            const SizedBox(width: 8),
            Text(
              widget.actionHint!,
              style: const TextStyle(
                fontSize: 12,
                fontWeight: FontWeight.w600,
                color: ConduitColors.cyan,
              ),
            ),
          ],
          const SizedBox(width: 8),
          Text(
            LiveActivityBar.formatElapsed(_elapsedSeconds),
            style: ConduitTheme.monoStyle.copyWith(
              fontSize: 11.5,
              color: ConduitColors.emerald,
            ),
          ),
        ],
      ),
    );

    if (widget.onTap != null) {
      return Material(
        color: Colors.transparent,
        child: InkWell(
          key: const Key('live_activity_swarm_card'),
          onTap: widget.onTap,
          borderRadius: BorderRadius.circular(12),
          child: card,
        ),
      );
    }
    return card;
  }
}
