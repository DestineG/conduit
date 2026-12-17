import 'dart:async';

import 'package:material_ui/material_ui.dart';

import '../../../theme/conduit_theme.dart';

/// Slim 24dp borderless live activity strip rendered flush above the composer
/// whenever a session is actively running or stopping. Computes elapsed duration
/// from the gateway's authoritative `startedAtMs` against server-skew-corrected
/// wall clock (`nowMsProvider`), so re-entering or scrolling never resets to 0s.
class LiveActivityBar extends StatefulWidget {
  const LiveActivityBar({
    super.key,
    required this.activityLabel,
    this.phaseReason = '',
    this.startedAtMs = 0,
    this.nowMsProvider,
    this.onTap,
    this.actionHint,
    this.accentColor,
    this.isSubagentOnly = false,
  });

  final String activityLabel;
  final String phaseReason;
  final int startedAtMs;
  final int Function()? nowMsProvider;
  final VoidCallback? onTap;
  final String? actionHint;
  final Color? accentColor;
  final bool isSubagentOnly;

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
    final baseLabel = widget.activityLabel.trim().isNotEmpty
        ? widget.activityLabel.trim()
        : '正在回复';
    final reason = widget.phaseReason.trim();
    final displayText = (reason.isNotEmpty && !baseLabel.contains(reason))
        ? '$baseLabel · $reason'
        : baseLabel;

    final strip = SizedBox(
      height: 24,
      child: Row(
        children: [
          FadeTransition(
            opacity: Tween<double>(
              begin: 0.35,
              end: 1.0,
            ).animate(_pulseController),
            child: widget.isSubagentOnly
                ? Icon(
                    Icons.contrast_rounded,
                    size: 13,
                    color: widget.accentColor ?? context.palette.emerald,
                  )
                : Container(
                    width: 7,
                    height: 7,
                    decoration: BoxDecoration(
                      color: widget.accentColor ?? context.palette.emerald,
                      shape: BoxShape.circle,
                    ),
                  ),
          ),
          const SizedBox(width: 7),
          Expanded(
            child: Text(
              displayText,
              style: TextStyle(
                fontSize: 12,
                fontWeight: FontWeight.w500,
                color: context.palette.textSecondary,
              ),
              maxLines: 1,
              overflow: TextOverflow.ellipsis,
            ),
          ),
          if (widget.actionHint != null) ...[
            const SizedBox(width: 8),
            Text(
              widget.actionHint!,
              style: TextStyle(
                fontSize: 11.5,
                fontWeight: FontWeight.w600,
                color: context.palette.cyan,
              ),
            ),
          ],
          const SizedBox(width: 8),
          Text(
            LiveActivityBar.formatElapsed(_elapsedSeconds),
            style: ConduitTheme.tabularMonoStyle.copyWith(
              fontSize: 11,
              color: widget.accentColor ?? context.palette.emerald,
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
          borderRadius: BorderRadius.circular(8),
          child: strip,
        ),
      );
    }
    return strip;
  }
}
