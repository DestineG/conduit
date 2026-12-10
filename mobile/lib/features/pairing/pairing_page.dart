import 'dart:async';

import 'package:material_ui/material_ui.dart';

import '../../core/crypto/short_code.dart';
import '../../core/state/conduit_scope.dart';
import '../../core/state/connection_store.dart';
import '../../core/storage/device_store.dart';
import '../../core/transport/conduit_connection.dart';
import '../../core/transport/lan_discovery.dart';
import '../../theme/conduit_theme.dart';
import '../../widgets/conduit_snackbar.dart';
import 'qr_scanner_page.dart';

/// Minimalist computer connection & pairing screen:
/// - AppBar: `连接电脑` + single `[扫码]` icon (opens QR scanner with gallery picker)
/// - Paired hosts pinned at top (tap pill to connect/disconnect, long-press to edit/remove)
/// - Single universal input (`[ 输入配对码 ] [ 连接 ]`) accepting 10-char short codes,
///   6-digit PINs, `IP PIN`, or `conduit://pair?...` URIs
/// - `附近电脑` shown only when unpaired LAN hosts are discovered (pull-to-refresh)
class PairingPage extends StatefulWidget {
  const PairingPage({
    super.key,
    required this.scope,
    this.onPairedSuccess,
  });

  final ConduitAppScope scope;
  final VoidCallback? onPairedSuccess;

  @override
  State<PairingPage> createState() => _PairingPageState();
}

class _PairingPageState extends State<PairingPage> {
  final TextEditingController _inputController = TextEditingController();
  bool _isPairing = false;
  String? _localError;

  @override
  void initState() {
    super.initState();
    _consumeDeepLinkIfAny();
    widget.scope.pendingPairUri.addListener(_onDeepLinkChanged);
    WidgetsBinding.instance.addPostFrameCallback((_) {
      if (mounted) {
        unawaited(widget.scope.connection.discoverLanHosts());
      }
    });
  }

  @override
  void dispose() {
    widget.scope.pendingPairUri.removeListener(_onDeepLinkChanged);
    _inputController.dispose();
    super.dispose();
  }

  void _onDeepLinkChanged() {
    _consumeDeepLinkIfAny();
  }

  void _consumeDeepLinkIfAny() {
    final link = widget.scope.pendingPairUri.value;
    if (link != null && link.isNotEmpty) {
      _inputController.text = link;
      widget.scope.pendingPairUri.value = null;
      if (mounted) {
        showConduitSnackBar(
          ScaffoldMessenger.of(context),
          '已填入配对链接，点击「连接」完成配对',
        );
      }
    }
  }

  Future<void> _openQrScanner() async {
    final scanned = await Navigator.of(context).push<String>(
      MaterialPageRoute<String>(
        builder: (_) => const QrScannerPage(),
      ),
    );
    if (!mounted || scanned == null || scanned.trim().isEmpty) return;
    setState(() {
      _inputController.text = scanned.trim();
      _localError = null;
    });
    await _submitUniversalInput();
  }

  Future<void> _openPinDialog(DiscoveredHost host) async {
    final paired = await showDialog<PairedHost>(
      context: context,
      builder: (_) => _PinPairDialog(
        connection: widget.scope.connection,
        host: host,
      ),
    );
    if (!mounted || paired == null) return;
    showConduitSnackBar(
      ScaffoldMessenger.of(context),
      '已连接到 ${paired.displayName}（指纹 ${formatShortFingerprint(paired.hostId)}）',
    );
    widget.onPairedSuccess?.call();
  }

  Future<void> _showHostLongPressActions(PairedHost host) async {
    final action = await showModalBottomSheet<String>(
      context: context,
      backgroundColor: ConduitColors.surface,
      shape: const RoundedRectangleBorder(
        borderRadius: BorderRadius.vertical(top: Radius.circular(16)),
        side: BorderSide(color: ConduitColors.borderStrong),
      ),
      builder: (sheetCtx) {
        return SafeArea(
          top: false,
          child: Column(
            mainAxisSize: MainAxisSize.min,
            children: [
              ListTile(
                key: Key('host_action_edit_${host.hostId}'),
                leading: const Icon(
                  Icons.edit_outlined,
                  color: ConduitColors.cyan,
                ),
                title: const Text('修改地址'),
                onTap: () => Navigator.of(sheetCtx).pop('edit'),
              ),
              ListTile(
                key: Key('host_action_remove_${host.hostId}'),
                leading: const Icon(
                  Icons.delete_outline_rounded,
                  color: ConduitColors.rose,
                ),
                title: const Text(
                  '移除电脑',
                  style: TextStyle(color: ConduitColors.rose),
                ),
                onTap: () => Navigator.of(sheetCtx).pop('remove'),
              ),
              const SizedBox(height: 6),
            ],
          ),
        );
      },
    );

    if (!mounted || action == null) return;
    if (action == 'remove') {
      await widget.scope.connection.removeHost(host.hostId);
      if (mounted) {
        showConduitSnackBar(
          ScaffoldMessenger.of(context),
          '已移除 ${host.displayName}',
        );
      }
      return;
    }
    if (action == 'edit') {
      final newAddr = await showDialog<String>(
        context: context,
        builder: (_) => _EditHostAddressDialog(
          initialUrl: host.preferredUrl ??
              (host.endpoints.isNotEmpty ? host.endpoints.first.url : ''),
        ),
      );
      if (!mounted || newAddr == null || newAddr.trim().isEmpty) return;
      await widget.scope.connection.updateHostPreferredUrl(host.hostId, newAddr);
      await widget.scope.connection.connectToHost(
        host.copyWith(preferredUrl: PairedHost.normalizeWsUrl(newAddr)),
      );
    }
  }

  Future<void> _submitUniversalInput() async {
    final raw = _inputController.text.trim();
    if (raw.isEmpty) {
      setState(() => _localError = '请输入配对码');
      return;
    }

    UniversalPairInput parsed;
    try {
      parsed = UniversalPairInput.parse(raw);
    } on ShortCodeException catch (e) {
      setState(() => _localError = e.message);
      return;
    }

    setState(() {
      _isPairing = true;
      _localError = null;
    });

    try {
      final ctrl = widget.scope.connection;
      PairedHost host;
      switch (parsed.kind) {
        case UniversalPairKind.pairingUri:
          host = await ctrl.pairWithUri(parsed.uri!);
        case UniversalPairKind.shortCode:
        case UniversalPairKind.ipAndPin:
          host = await ctrl.pairWithManualIpAndPin(
            ip: parsed.ip!,
            port: parsed.port,
            pin: parsed.pin!,
          );
        case UniversalPairKind.pinOnly:
          final pairedIds = ctrl.pairedHosts.map((h) => h.hostId).toSet();
          DiscoveredHost? target;
          for (final d in ctrl.discoveredHosts) {
            if (!pairedIds.contains(d.hostId)) {
              target = d;
              break;
            }
          }
          target ??=
              ctrl.discoveredHosts.isNotEmpty ? ctrl.discoveredHosts.first : null;
          if (target != null) {
            host = await ctrl.pairWithPin(target: target, pin: parsed.pin!);
          } else {
            final lastIp = ctrl.activeHost != null
                ? ConnectionStore.extractLastPrivateIp(ctrl.activeHost!)
                : (ctrl.pairedHosts.isNotEmpty
                    ? ConnectionStore.extractLastPrivateIp(
                        ctrl.pairedHosts.first,
                      )
                    : null);
            if (lastIp == null) {
              throw StateError('未发现附近电脑，请输入 10 位连接短码或 IP + 6 位码');
            }
            host = await ctrl.pairWithManualIpAndPin(
              ip: lastIp,
              pin: parsed.pin!,
            );
          }
      }

      if (!mounted) return;
      _inputController.clear();
      showConduitSnackBar(
        ScaffoldMessenger.of(context),
        '已连接到 ${host.displayName}（指纹 ${formatShortFingerprint(host.hostId)}）',
      );
      widget.onPairedSuccess?.call();
    } catch (e) {
      if (!mounted) return;
      setState(() {
        _localError = e
            .toString()
            .replaceFirst('PairingUriException: ', '')
            .replaceFirst('Bad state: ', '');
      });
    } finally {
      if (mounted) {
        setState(() => _isPairing = false);
      }
    }
  }

  @override
  Widget build(BuildContext context) {
    return ListenableBuilder(
      listenable: widget.scope.connection,
      builder: (context, _) {
        final ctrl = widget.scope.connection;
        final pairedHosts = ctrl.pairedHosts;
        final pairedIds = pairedHosts.map((h) => h.hostId).toSet();
        final nearbyUnpaired = ctrl.discoveredHosts
            .where((d) => !pairedIds.contains(d.hostId))
            .toList();

        return Scaffold(
          appBar: AppBar(
            title: const Text('连接电脑'),
            actions: [
              IconButton(
                key: const Key('qr_scan_button'),
                tooltip: '扫码配对',
                onPressed: _isPairing ? null : _openQrScanner,
                icon: const Icon(
                  Icons.qr_code_scanner_rounded,
                  color: ConduitColors.cyan,
                ),
              ),
            ],
          ),
          body: RefreshIndicator(
            onRefresh: () => ctrl.discoverLanHosts(),
            child: ListView(
              physics: const AlwaysScrollableScrollPhysics(),
              padding: const EdgeInsets.fromLTRB(16, 12, 16, 28),
              children: [
                if (pairedHosts.isNotEmpty) ...[
                  const Padding(
                    padding: EdgeInsets.only(left: 2, bottom: 8),
                    child: Text(
                      '已配对',
                      style: TextStyle(
                        fontSize: 13,
                        fontWeight: FontWeight.w600,
                        color: ConduitColors.textSecondary,
                      ),
                    ),
                  ),
                  ...pairedHosts.map(
                    (host) => Padding(
                      padding: const EdgeInsets.only(bottom: 10),
                      child: _MinimalPairedHostCard(
                        host: host,
                        isActive: ctrl.activeHost?.hostId == host.hostId,
                        status: ctrl.activeHost?.hostId == host.hostId
                            ? ctrl.status
                            : ConnectionStatus.disconnected,
                        connectedUrl: ctrl.activeHost?.hostId == host.hostId
                            ? ctrl.connectedUrl
                            : null,
                        onConnect: () => ctrl.connectToHost(host),
                        onDisconnect: () => ctrl.disconnect(),
                        onLongPress: () => _showHostLongPressActions(host),
                      ),
                    ),
                  ),
                  const SizedBox(height: 12),
                  const Padding(
                    padding: EdgeInsets.only(left: 2, bottom: 8),
                    child: Text(
                      '添加新电脑',
                      style: TextStyle(
                        fontSize: 13,
                        fontWeight: FontWeight.w600,
                        color: ConduitColors.textSecondary,
                      ),
                    ),
                  ),
                ],

                // Single universal input row
                Row(
                  crossAxisAlignment: CrossAxisAlignment.start,
                  children: [
                    Expanded(
                      child: TextField(
                        key: const Key('universal_pair_input'),
                        controller: _inputController,
                        textInputAction: TextInputAction.go,
                        style: ConduitTheme.monoStyle.copyWith(fontSize: 14),
                        decoration: const InputDecoration(
                          hintText: '输入配对码',
                          isDense: true,
                          contentPadding: EdgeInsets.symmetric(
                            horizontal: 14,
                            vertical: 13,
                          ),
                        ),
                        onChanged: (_) {
                          if (_localError != null) {
                            setState(() => _localError = null);
                          }
                        },
                        onSubmitted: (_) =>
                            _isPairing ? null : _submitUniversalInput(),
                      ),
                    ),
                    const SizedBox(width: 10),
                    SizedBox(
                      height: 46,
                      child: FilledButton(
                        key: const Key('pair_submit_button'),
                        onPressed: _isPairing ? null : _submitUniversalInput,
                        style: FilledButton.styleFrom(
                          padding: const EdgeInsets.symmetric(horizontal: 20),
                        ),
                        child: _isPairing
                            ? const SizedBox(
                                width: 16,
                                height: 16,
                                child: CircularProgressIndicator(
                                  strokeWidth: 2,
                                  color: Colors.white,
                                ),
                              )
                            : const Text('连接'),
                      ),
                    ),
                  ],
                ),

                if (_localError != null) ...[
                  const SizedBox(height: 8),
                  Text(
                    _localError!,
                    key: const Key('pair_error_text'),
                    style: const TextStyle(
                      color: ConduitColors.rose,
                      fontSize: 12.5,
                    ),
                  ),
                ] else if (ctrl.error != null &&
                    pairedHosts.isNotEmpty &&
                    !ctrl.isConnected) ...[
                  const SizedBox(height: 8),
                  Text(
                    ctrl.error!,
                    style: const TextStyle(
                      color: ConduitColors.amber,
                      fontSize: 12,
                    ),
                  ),
                ],

                if (pairedHosts.isEmpty) ...[
                  const SizedBox(height: 10),
                  const Text(
                    '电脑运行 conduit pair 获取短码，或点右上角扫码 / 选相册二维码。',
                    style: TextStyle(
                      fontSize: 12.5,
                      color: ConduitColors.textSecondary,
                      height: 1.45,
                    ),
                  ),
                ],

                // Nearby unpaired computers (only shown when found)
                if (nearbyUnpaired.isNotEmpty) ...[
                  const SizedBox(height: 22),
                  const Padding(
                    padding: EdgeInsets.only(left: 2, bottom: 8),
                    child: Text(
                      '附近电脑',
                      style: TextStyle(
                        fontSize: 13,
                        fontWeight: FontWeight.w600,
                        color: ConduitColors.textSecondary,
                      ),
                    ),
                  ),
                  ...nearbyUnpaired.map(
                    (host) => Padding(
                      padding: const EdgeInsets.only(bottom: 8),
                      child: InkWell(
                        key: Key('discovered_host_${host.hostId}'),
                        borderRadius: BorderRadius.circular(12),
                        onTap: () => _openPinDialog(host),
                        child: Container(
                          padding: const EdgeInsets.symmetric(
                            horizontal: 14,
                            vertical: 12,
                          ),
                          decoration: BoxDecoration(
                            color: ConduitColors.surface,
                            borderRadius: BorderRadius.circular(12),
                            border: Border.all(
                              color: host.pairingActive
                                  ? ConduitColors.emerald.withValues(alpha: 0.45)
                                  : ConduitColors.borderStrong,
                            ),
                          ),
                          child: Row(
                            children: [
                              Container(
                                width: 8,
                                height: 8,
                                decoration: BoxDecoration(
                                  color: host.pairingActive
                                      ? ConduitColors.emerald
                                      : ConduitColors.cyan,
                                  shape: BoxShape.circle,
                                ),
                              ),
                              const SizedBox(width: 10),
                              Expanded(
                                child: Text(
                                  host.displayName,
                                  style: const TextStyle(
                                    fontSize: 14,
                                    fontWeight: FontWeight.w600,
                                  ),
                                  overflow: TextOverflow.ellipsis,
                                ),
                              ),
                              const SizedBox(width: 8),
                              Text(
                                host.lanIp,
                                style: ConduitTheme.monoStyle.copyWith(
                                  fontSize: 12,
                                  color: ConduitColors.textSecondary,
                                ),
                              ),
                              const SizedBox(width: 4),
                              const Icon(
                                Icons.chevron_right_rounded,
                                size: 18,
                                color: ConduitColors.textMuted,
                              ),
                            ],
                          ),
                        ),
                      ),
                    ),
                  ),
                ],
              ],
            ),
          ),
        );
      },
    );
  }
}

class _MinimalPairedHostCard extends StatelessWidget {
  const _MinimalPairedHostCard({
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
    final raw = connectedUrl ??
        (host.preferredUrl?.isNotEmpty == true
            ? host.preferredUrl!
            : (host.endpoints.isNotEmpty ? host.endpoints.first.url : ''));
    final uri = Uri.tryParse(raw);
    if (uri != null && uri.host.isNotEmpty) {
      return uri.hasPort && uri.port != 18420
          ? '${uri.host}:${uri.port}'
          : uri.host;
    }
    return raw;
  }

  @override
  Widget build(BuildContext context) {
    final meta = connectionStatusMeta(status);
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
            color: ConduitColors.surface,
            borderRadius: BorderRadius.circular(12),
            border: Border.all(
              color: isConnected
                  ? ConduitColors.emerald.withValues(alpha: 0.45)
                  : ConduitColors.borderStrong,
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
                        color: ConduitColors.textSecondary,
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
                    foregroundColor: ConduitColors.emerald,
                    side: BorderSide(
                      color: ConduitColors.emerald.withValues(alpha: 0.5),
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

class _PinPairDialog extends StatefulWidget {
  const _PinPairDialog({
    required this.connection,
    required this.host,
  });

  final ConnectionStore connection;
  final DiscoveredHost host;

  @override
  State<_PinPairDialog> createState() => _PinPairDialogState();
}

class _PinPairDialogState extends State<_PinPairDialog> {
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
      backgroundColor: ConduitColors.surface,
      shape: RoundedRectangleBorder(
        borderRadius: BorderRadius.circular(14),
        side: const BorderSide(color: ConduitColors.borderStrong),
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
            shortFp.isNotEmpty
                ? '${host.lanIp} · 指纹 $shortFp'
                : host.lanIp,
            style: ConduitTheme.monoStyle.copyWith(
              fontSize: 12,
              color: ConduitColors.textSecondary,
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
              style: const TextStyle(fontSize: 12, color: ConduitColors.rose),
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
              ? const SizedBox(
                  width: 15,
                  height: 15,
                  child: CircularProgressIndicator(
                    strokeWidth: 2,
                    color: Colors.white,
                  ),
                )
              : const Text('连接'),
        ),
      ],
    );
  }
}

class _EditHostAddressDialog extends StatefulWidget {
  const _EditHostAddressDialog({required this.initialUrl});

  final String initialUrl;

  @override
  State<_EditHostAddressDialog> createState() => _EditHostAddressDialogState();
}

class _EditHostAddressDialogState extends State<_EditHostAddressDialog> {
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
      backgroundColor: ConduitColors.surface,
      shape: RoundedRectangleBorder(
        borderRadius: BorderRadius.circular(14),
        side: const BorderSide(color: ConduitColors.borderStrong),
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
          hintText: '例如 172.27.0.80:18420',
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
