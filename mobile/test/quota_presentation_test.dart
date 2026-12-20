import 'package:conduit_mobile/features/compute/quota_presentation.dart';
import 'package:flutter_test/flutter_test.dart';

import 'package:conduit_mobile/core/mirror/notification_inbox.dart';
import 'package:conduit_mobile/core/link/rpc_exception.dart';

void main() {
  test('known GPT models never default to the complementary quota group', () {
    for (final combined in ['Claude & GPT', '第三方模型（Claude）']) {
      expect(
        quotaGroupForModel(['Gemini', combined], 'gpt-5', knownModel: true),
        isNull,
      );
    }
  });
  test('lock screen hides mail and diagnostics', () {
    expect(lockScreenText('Hi a+b@relay.example.org', 'safe'), 'Hi [邮箱已隐藏]');
    for (final value in [
      'StateError: secret',
      'Exception: a@b.com',
      'oops\n#0 foo.dart:12',
      r'HTTP 401 at C:\Users\example\secret\token.json',
      r'C:\Users\example\secret\token.json',
      'failed at /home/example/secret',
      'https://relay.example.org/private',
      '503 Service Unavailable',
    ]) {
      expect(lockScreenText(value, 'safe'), 'safe');
    }
  });
  test('older gateways require an upgrade and dev builds require a probe', () {
    expect(compatibleGateway('3.6.9'), isFalse);
    expect(compatibleGateway('v3.7.0'), isTrue);
    expect(compatibleGateway('3.10.0'), isTrue);
    expect(compatibleGateway('dev'), isNull);
  });
}
