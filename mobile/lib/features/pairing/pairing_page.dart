import 'dart:async';

import 'package:material_ui/material_ui.dart';

import '../../core/crypto/short_code.dart';
import '../../core/conduit_scope.dart';
import '../../core/link/link_store.dart';
import '../../core/storage/device_store.dart';
import '../../theme/conduit_theme.dart';
import '../../widgets/conduit_snackbar.dart';
import 'access_mode_control.dart';
import 'qr_scanner_page.dart';
import 'pairing_dialogs.dart';

/// Minimalist computer connection & pairing screen:
/// - AppBar: `连接电脑` + single `[扫码]` icon (opens QR scanner with gallery picker)
/// - Paired hosts pinned at top (tap pill to connect/disconnect, long-press to edit/remove)
/// - Single universal input (`[ 输入配对码 ] [ 连接 ]`) accepting 10-char short codes,
///   6-digit PINs, `IP PIN`, or `conduit://pair?...` URIs
/// - `附近电脑` shown only when unpaired LAN hosts are discovered (pull-to-refresh)
class PairingPage extends StatefulWidget {
  const PairingPage({super.key, required this.scope, this.onPairedSuccess});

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
        unawaited(widget.scope.link.discoverLanHosts());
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
      MaterialPageRoute<String>(builder: (_) => const QrScannerPage()),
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
      builder: (_) => PinPairDialog(connection: widget.scope.link, host: host),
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
      shape: RoundedRectangleBorder(
        borderRadius: BorderRadius.vertical(top: Radius.circular(16)),
        side: BorderSide(color: context.palette.borderStrong),
      ),
      builder: (sheetCtx) {
        return SafeArea(
          top: false,
          child: Column(
            mainAxisSize: MainAxisSize.min,
            children: [
              ListTile(
                key: Key('host_action_edit_${host.hostId}'),
                leading: Icon(
                  Icons.edit_outlined,
                  color: sheetCtx.palette.cyan,
                ),
                title: const Text('修改地址'),
                onTap: () => Navigator.of(sheetCtx).pop('edit'),
              ),
              ListTile(
                key: Key('host_action_relay_${host.hostId}'),
                leading: Icon(
                  Icons.cloud_outlined,
                  color: sheetCtx.palette.cyan,
                ),
                title: const Text('公网中继地址'),
                onTap: () => Navigator.of(sheetCtx).pop('relay'),
              ),
              ListTile(
                key: Key('host_action_remove_${host.hostId}'),
                leading: Icon(
                  Icons.delete_outline_rounded,
                  color: sheetCtx.palette.rose,
                ),
                title: Text(
                  '移除电脑',
                  style: TextStyle(color: sheetCtx.palette.rose),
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
    if (action == 'relay') {
      return editRelayUrl(context, widget.scope.link, host);
    }
    if (action == 'remove') {
      await widget.scope.link.removeHost(host.hostId);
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
        builder: (_) => EditHostAddressDialog(
          initialUrl:
              host.preferredUrl ??
              (host.endpoints.isNotEmpty ? host.endpoints.first.url : ''),
        ),
      );
      if (!mounted || newAddr == null || newAddr.trim().isEmpty) return;
      await widget.scope.link.updateHostPreferredUrl(host.hostId, newAddr);
      await widget.scope.link.connectToHost(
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
      final ctrl = widget.scope.link;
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
          target ??= ctrl.discoveredHosts.isNotEmpty
              ? ctrl.discoveredHosts.first
              : null;
          if (target != null) {
            host = await ctrl.pairWithPin(target: target, pin: parsed.pin!);
          } else {
            final lastIp = ctrl.activeHost != null
                ? LinkStore.extractLastPrivateIp(ctrl.activeHost!)
                : (ctrl.pairedHosts.isNotEmpty
                      ? LinkStore.extractLastPrivateIp(ctrl.pairedHosts.first)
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
      listenable: widget.scope.link,
      builder: (context, _) {
        final ctrl = widget.scope.link;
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
                icon: Icon(
                  Icons.qr_code_scanner_rounded,
                  color: context.palette.cyan,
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
                AccessModeControl(ctrl),
                if (pairedHosts.isNotEmpty) ...[
                  Padding(
                    padding: EdgeInsets.only(left: 2, bottom: 8),
                    child: Text(
                      '已配对',
                      style: TextStyle(
                        fontSize: 13,
                        fontWeight: FontWeight.w600,
                        color: context.palette.textSecondary,
                      ),
                    ),
                  ),
                  ...pairedHosts.map(
                    (host) => Padding(
                      padding: const EdgeInsets.only(bottom: 10),
                      child: MinimalPairedHostCard(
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
                  Padding(
                    padding: EdgeInsets.only(left: 2, bottom: 8),
                    child: Text(
                      '添加新电脑',
                      style: TextStyle(
                        fontSize: 13,
                        fontWeight: FontWeight.w600,
                        color: context.palette.textSecondary,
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
                            ? SizedBox(
                                width: 16,
                                height: 16,
                                child: CircularProgressIndicator(
                                  strokeWidth: 2,
                                  color: context.palette.ctaForeground,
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
                    style: TextStyle(
                      color: context.palette.rose,
                      fontSize: 12.5,
                    ),
                  ),
                ] else if (ctrl.error != null &&
                    !(ctrl.accessMode == AccessMode.relayOnly &&
                        ctrl.activeHost?.relayUrl == null) &&
                    pairedHosts.isNotEmpty &&
                    !ctrl.isConnected) ...[
                  const SizedBox(height: 8),
                  Text(
                    ctrl.error!,
                    style: TextStyle(
                      color: context.palette.amber,
                      fontSize: 12,
                    ),
                  ),
                ],

                if (pairedHosts.isEmpty) ...[
                  const SizedBox(height: 10),
                  Text(
                    '电脑运行 conduit pair 获取短码，或点右上角扫码 / 选相册二维码。',
                    style: TextStyle(
                      fontSize: 12.5,
                      color: context.palette.textSecondary,
                      height: 1.45,
                    ),
                  ),
                ],

                // Nearby unpaired computers (only shown when found)
                if (nearbyUnpaired.isNotEmpty) ...[
                  const SizedBox(height: 22),
                  Padding(
                    padding: EdgeInsets.only(left: 2, bottom: 8),
                    child: Text(
                      '附近电脑',
                      style: TextStyle(
                        fontSize: 13,
                        fontWeight: FontWeight.w600,
                        color: context.palette.textSecondary,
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
                            color: context.palette.surface,
                            borderRadius: BorderRadius.circular(12),
                            border: Border.all(
                              color: host.pairingActive
                                  ? context.palette.emerald.withValues(
                                      alpha: 0.45,
                                    )
                                  : context.palette.borderStrong,
                            ),
                          ),
                          child: Row(
                            children: [
                              Container(
                                width: 8,
                                height: 8,
                                decoration: BoxDecoration(
                                  color: host.pairingActive
                                      ? context.palette.emerald
                                      : context.palette.cyan,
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
                                  color: context.palette.textSecondary,
                                ),
                              ),
                              const SizedBox(width: 4),
                              Icon(
                                Icons.chevron_right_rounded,
                                size: 18,
                                color: context.palette.textMuted,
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
