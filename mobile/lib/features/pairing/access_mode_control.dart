import 'package:material_ui/material_ui.dart';

import '../../core/link/endpoint_racer.dart';
import '../../core/link/link_store.dart';
import '../../core/link/relay_connector.dart';
import '../../core/storage/paired_host.dart';
import '../../theme/conduit_theme.dart';
import '../../widgets/conduit_segmented.dart';

/// Parent pages already listen to the link's host and mode changes.
class AccessModeControl extends StatelessWidget {
  const AccessModeControl(this.link, {super.key});
  final LinkStore link;

  @override
  Widget build(BuildContext context) {
    final host = link.activeHost;
    final palette = context.palette;
    final direct =
        host != null && candidatesFor(host, AccessMode.lanOnly).isNotEmpty;
    final relay = host?.relayOverride != null
        ? '手动设置'
        : host?.relayUrl != null
        ? '已同步'
        : '未同步';
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        Text(
          '访问模式',
          style: TextStyle(
            fontSize: 13,
            fontWeight: FontWeight.w600,
            color: palette.textSecondary,
          ),
        ),
        const SizedBox(height: 8),
        ConduitSegmentedControl<AccessMode>(
          value: link.accessMode,
          options: const {
            AccessMode.auto: '自动',
            AccessMode.lanOnly: '仅局域网',
            AccessMode.relayOnly: '仅公网',
          },
          segmentKey: (mode) => Key('access_mode_${mode.name}'),
          onChanged: link.setAccessMode,
        ),
        if (host != null) ...[
          const SizedBox(height: 7),
          Text(
            link.accessMode == AccessMode.relayOnly && host.relayUrl == null
                ? missingRelay
                : '局域网 · ${direct ? "已同步" : "未同步"}    公网中继 · $relay',
            style: TextStyle(color: palette.textSecondary, fontSize: 12),
          ),
        ],
        const SizedBox(height: 16),
      ],
    );
  }
}

Future<void> editRelayUrl(
  BuildContext context,
  LinkStore link,
  PairedHost host,
) async {
  final form = GlobalKey<FormState>();
  var value = host.relayUrl ?? '';
  final result = await showDialog<String>(
    context: context,
    builder: (context) => AlertDialog(
      title: const Text('公网中继地址'),
      scrollable: true,
      content: Form(
        key: form,
        child: TextFormField(
          key: const Key('relay_url'),
          initialValue: value,
          autofocus: true,
          autocorrect: false,
          keyboardType: TextInputType.url,
          decoration: const InputDecoration(
            hintText: 'wss://域名/relay/client',
            helperText: '留空恢复桌面端同步的地址',
          ),
          onChanged: (v) => value = v.trim(),
          validator: (_) {
            if (value.isEmpty) return null;
            try {
              RelayConnector.validateUrl(value);
            } on FormatException catch (e) {
              return e.message;
            }
            return null;
          },
        ),
      ),
      actions: [
        TextButton(
          onPressed: () => Navigator.pop(context),
          child: const Text('取消'),
        ),
        FilledButton(
          onPressed: () {
            if (form.currentState!.validate()) Navigator.pop(context, value);
          },
          child: const Text('保存'),
        ),
      ],
    ),
  );
  if (result != null) await link.updateRelayUrl(host.hostId, result);
}
