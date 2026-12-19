import 'dart:async';

import 'package:material_ui/material_ui.dart';

import '../../core/crypto/short_code.dart';
import '../../core/link/link_store.dart';
import '../../core/link/transport_limits.dart';
import '../../core/storage/device_store.dart';
import '../../theme/conduit_theme.dart';

class MinimalPairedHostCard extends StatelessWidget {
  const MinimalPairedHostCard({
    super.key,
    required this.host,
    required this.isActive,
    required this.status,
    required this.connectedUrl,
    required this.onConnect,
    required this.onDisconnect,
    required this.onLongPress,
  });

  final PairedHost host;
  final bool isActive;
  final ConnectionStatus status;
  final String? connectedUrl;
  final VoidCallback onConnect;
  final VoidCallback onDisconnect;
  final VoidCallback onLongPress;

  String _displayHostAddress() {
    final raw =
        connectedUrl ??
        (host.preferredUrl?.isNotEmpty == true
            ? host.preferredUrl!
            : (host.endpoints.isNotEmpty ? host.endpoints.first.url : ''));
    final uri = Uri.tryParse(raw);
    if (uri != null && uri.host.isNotEmpty) {
      return uri.hasPort && uri.port != kDefaultWsPort
          ? '${uri.host}:${uri.port}'
          : uri.host;
    }
    return raw;
  }

  @override
  Widget build(BuildContext context) {
    final meta = connectionStatusMeta(status, context.palette);
    final isConnected = isActive && status == ConnectionStatus.connected;
    final addr = _displayHostAddress();
    final fp = formatShortFingerprint(host.hostId);

    return Material(
      color: Colors.transparent,
      child: InkWell(
        key: Key('paired_host_card_${host.hostId}'),
        borderRadius: BorderRadius.circular(12),
        onLongPress: onLongPress,
        child: Container(
          padding: const EdgeInsets.symmetric(horizontal: 14, vertical: 12),
          decoration: BoxDecoration(
            color: context.palette.surface,
            borderRadius: BorderRadius.circular(12),
            border: Border.all(
              color: isConnected
                  ? context.palette.emerald.withValues(alpha: 0.45)
                  : context.palette.borderStrong,
            ),
          ),
          child: Row(
            children: [
              Container(
                width: 8,
                height: 8,
                decoration: BoxDecoration(
                  color: meta.color,
                  shape: BoxShape.circle,
                ),
              ),
              const SizedBox(width: 10),
              Expanded(
                child: Column(
                  crossAxisAlignment: CrossAxisAlignment.start,
                  children: [
                    Text(
                      host.displayName,
                      style: const TextStyle(
                        fontSize: 14.5,
                        fontWeight: FontWeight.w600,
                      ),
                      overflow: TextOverflow.ellipsis,
                    ),
                    const SizedBox(height: 3),
                    Text(
                      addr.isNotEmpty ? '$addr · $fp' : fp,
                      style: ConduitTheme.monoStyle.copyWith(
                        fontSize: 11.5,
                        color: context.palette.textSecondary,
                      ),
                      overflow: TextOverflow.ellipsis,
                    ),
                  ],
                ),
              ),
              const SizedBox(width: 10),
              if (isConnected)
                OutlinedButton(
                  onPressed: onDisconnect,
                  style: OutlinedButton.styleFrom(
                    foregroundColor: context.palette.emerald,
                    side: BorderSide(
                      color: context.palette.emerald.withValues(alpha: 0.5),
                    ),
                    padding: const EdgeInsets.symmetric(horizontal: 12),
                    visualDensity: VisualDensity.compact,
                  ),
                  child: const Text('已连接', style: TextStyle(fontSize: 12.5)),
                )
              else
                FilledButton.tonal(
                  onPressed: onConnect,
                  style: FilledButton.styleFrom(
                    padding: const EdgeInsets.symmetric(horizontal: 14),
                    visualDensity: VisualDensity.compact,
                  ),
                  child: const Text('连接', style: TextStyle(fontSize: 12.5)),
                ),
            ],
          ),
        ),
      ),
    );
  }
}

class PinPairDialog extends StatefulWidget {
  const PinPairDialog({
    super.key,
    required this.connection,
    required this.host,
  });

  final LinkStore connection;
  final DiscoveredHost host;

  @override
  State<PinPairDialog> createState() => _PinPairDialogState();
}

class _PinPairDialogState extends State<PinPairDialog> {
  final TextEditingController _pinController = TextEditingController();
  bool _submitting = false;
  String? _error;

  @override
  void dispose() {
    _pinController.dispose();
    super.dispose();
  }

  Future<void> _submit() async {
    final pin = _pinController.text.trim();
    if (pin.replaceAll(RegExp(r'[\s\-]'), '').length != 6) {
      setState(() => _error = '请输入 6 位数字配对码');
      return;
    }
    setState(() {
      _submitting = true;
      _error = null;
    });
    try {
      final paired = await widget.connection.pairWithPin(
        target: widget.host,
        pin: pin,
      );
      if (!mounted) return;
      Navigator.of(context).pop(paired);
    } catch (e) {
      if (!mounted) return;
      setState(() {
        _error = e.toString().replaceFirst('Bad state: ', '');
      });
    } finally {
      if (mounted) {
        setState(() => _submitting = false);
      }
    }
  }

  @override
  Widget build(BuildContext context) {
    final host = widget.host;
    final shortFp = host.ed25519Fingerprint.isNotEmpty
        ? formatShortFingerprint(host.ed25519Fingerprint)
        : '';

    return AlertDialog(
      backgroundColor: context.palette.surface,
      shape: RoundedRectangleBorder(
        borderRadius: BorderRadius.circular(14),
        side: BorderSide(color: context.palette.borderStrong),
      ),
      title: Text(
        host.displayName,
        style: const TextStyle(fontSize: 15.5, fontWeight: FontWeight.w700),
      ),
      content: Column(
        mainAxisSize: MainAxisSize.min,
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Text(
            shortFp.isNotEmpty ? '${host.lanIp} · 指纹 $shortFp' : host.lanIp,
            style: ConduitTheme.monoStyle.copyWith(
              fontSize: 12,
              color: context.palette.textSecondary,
            ),
          ),
          const SizedBox(height: 12),
          TextField(
            key: const Key('pin_code_input'),
            controller: _pinController,
            autofocus: true,
            keyboardType: TextInputType.number,
            textAlign: TextAlign.center,
            maxLength: 7,
            style: ConduitTheme.monoStyle.copyWith(
              fontSize: 22,
              fontWeight: FontWeight.w700,
              letterSpacing: 4,
            ),
            decoration: const InputDecoration(
              hintText: '6 位配对码',
              counterText: '',
              isDense: true,
            ),
            onSubmitted: (_) => _submitting ? null : _submit(),
          ),
          if (_error != null) ...[
            const SizedBox(height: 8),
            Text(
              _error!,
              style: TextStyle(fontSize: 12, color: context.palette.rose),
            ),
          ],
        ],
      ),
      actions: [
        TextButton(
          onPressed: _submitting ? null : () => Navigator.of(context).pop(),
          child: const Text('取消'),
        ),
        FilledButton(
          key: const Key('pin_submit_button'),
          onPressed: _submitting ? null : _submit,
          child: _submitting
              ? SizedBox(
                  width: 15,
                  height: 15,
                  child: CircularProgressIndicator(
                    strokeWidth: 2,
                    color: context.palette.ctaForeground,
                  ),
                )
              : const Text('连接'),
        ),
      ],
    );
  }
}

class EditHostAddressDialog extends StatefulWidget {
  const EditHostAddressDialog({super.key, required this.initialUrl});

  final String initialUrl;

  @override
  State<EditHostAddressDialog> createState() => _EditHostAddressDialogState();
}

class _EditHostAddressDialogState extends State<EditHostAddressDialog> {
  late final TextEditingController _controller;

  @override
  void initState() {
    super.initState();
    _controller = TextEditingController(text: widget.initialUrl);
  }

  @override
  void dispose() {
    _controller.dispose();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    return AlertDialog(
      backgroundColor: context.palette.surface,
      shape: RoundedRectangleBorder(
        borderRadius: BorderRadius.circular(14),
        side: BorderSide(color: context.palette.borderStrong),
      ),
      title: const Text(
        '修改电脑地址',
        style: TextStyle(fontSize: 15.5, fontWeight: FontWeight.w700),
      ),
      content: TextField(
        key: const Key('edit_host_address_input'),
        controller: _controller,
        autofocus: true,
        style: ConduitTheme.monoStyle.copyWith(fontSize: 13),
        decoration: const InputDecoration(
          hintText: '例如 192.168.1.10:$kDefaultWsPort',
          isDense: true,
        ),
      ),
      actions: [
        TextButton(
          onPressed: () => Navigator.of(context).pop(),
          child: const Text('取消'),
        ),
        FilledButton(
          onPressed: () => Navigator.of(context).pop(_controller.text.trim()),
          child: const Text('保存并连接'),
        ),
      ],
    );
  }
}
