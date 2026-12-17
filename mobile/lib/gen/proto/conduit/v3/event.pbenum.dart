// This is a generated file - do not edit.
//
// Generated from conduit/v3/event.proto.

// @dart = 3.3

// ignore_for_file: annotate_overrides, camel_case_types, comment_references
// ignore_for_file: constant_identifier_names
// ignore_for_file: curly_braces_in_flow_control_structures
// ignore_for_file: deprecated_member_use_from_same_package, library_prefixes
// ignore_for_file: non_constant_identifier_names, prefer_relative_imports

import 'dart:core' as $core;

import 'package:protobuf/protobuf.dart' as $pb;

/// QueueConfigMode determines whether a queued item inherits the session's sticky config at
/// dispatch time or keeps a pinned one-shot config snapshot.
class QueueConfigMode extends $pb.ProtobufEnum {
  static const QueueConfigMode QUEUE_CONFIG_MODE_UNSPECIFIED =
      QueueConfigMode._(
          0, _omitEnumNames ? '' : 'QUEUE_CONFIG_MODE_UNSPECIFIED');
  static const QueueConfigMode QUEUE_CONFIG_MODE_INHERIT =
      QueueConfigMode._(1, _omitEnumNames ? '' : 'QUEUE_CONFIG_MODE_INHERIT');
  static const QueueConfigMode QUEUE_CONFIG_MODE_PINNED =
      QueueConfigMode._(2, _omitEnumNames ? '' : 'QUEUE_CONFIG_MODE_PINNED');

  static const $core.List<QueueConfigMode> values = <QueueConfigMode>[
    QUEUE_CONFIG_MODE_UNSPECIFIED,
    QUEUE_CONFIG_MODE_INHERIT,
    QUEUE_CONFIG_MODE_PINNED,
  ];

  static final $core.List<QueueConfigMode?> _byValue =
      $pb.ProtobufEnum.$_initByValueList(values, 2);
  static QueueConfigMode? valueOf($core.int value) =>
      value < 0 || value >= _byValue.length ? null : _byValue[value];

  const QueueConfigMode._(super.value, super.name);
}

/// QueueItemState tracks the durable dispatch state machine of a queued user turn.
class QueueItemState extends $pb.ProtobufEnum {
  static const QueueItemState QUEUE_ITEM_STATE_UNSPECIFIED =
      QueueItemState._(0, _omitEnumNames ? '' : 'QUEUE_ITEM_STATE_UNSPECIFIED');
  static const QueueItemState QUEUE_ITEM_STATE_QUEUED =
      QueueItemState._(1, _omitEnumNames ? '' : 'QUEUE_ITEM_STATE_QUEUED');
  static const QueueItemState QUEUE_ITEM_STATE_DISPATCHING =
      QueueItemState._(2, _omitEnumNames ? '' : 'QUEUE_ITEM_STATE_DISPATCHING');

  /// Set on crash recovery when a driver without client_turn_token left an item DISPATCHING.
  static const QueueItemState QUEUE_ITEM_STATE_NEEDS_CONFIRM = QueueItemState._(
      3, _omitEnumNames ? '' : 'QUEUE_ITEM_STATE_NEEDS_CONFIRM');

  static const $core.List<QueueItemState> values = <QueueItemState>[
    QUEUE_ITEM_STATE_UNSPECIFIED,
    QUEUE_ITEM_STATE_QUEUED,
    QUEUE_ITEM_STATE_DISPATCHING,
    QUEUE_ITEM_STATE_NEEDS_CONFIRM,
  ];

  static final $core.List<QueueItemState?> _byValue =
      $pb.ProtobufEnum.$_initByValueList(values, 3);
  static QueueItemState? valueOf($core.int value) =>
      value < 0 || value >= _byValue.length ? null : _byValue[value];

  const QueueItemState._(super.value, super.name);
}

/// ItemKind classifies logical content blocks inside a session timeline.
class ItemKind extends $pb.ProtobufEnum {
  static const ItemKind ITEM_KIND_UNSPECIFIED =
      ItemKind._(0, _omitEnumNames ? '' : 'ITEM_KIND_UNSPECIFIED');
  static const ItemKind ITEM_KIND_USER_MESSAGE =
      ItemKind._(1, _omitEnumNames ? '' : 'ITEM_KIND_USER_MESSAGE');
  static const ItemKind ITEM_KIND_MARKDOWN =
      ItemKind._(2, _omitEnumNames ? '' : 'ITEM_KIND_MARKDOWN');
  static const ItemKind ITEM_KIND_THINKING =
      ItemKind._(3, _omitEnumNames ? '' : 'ITEM_KIND_THINKING');
  static const ItemKind ITEM_KIND_TOOL_CALL =
      ItemKind._(4, _omitEnumNames ? '' : 'ITEM_KIND_TOOL_CALL');
  static const ItemKind ITEM_KIND_FILE_DIFF =
      ItemKind._(5, _omitEnumNames ? '' : 'ITEM_KIND_FILE_DIFF');
  static const ItemKind ITEM_KIND_TERMINAL_OUTPUT =
      ItemKind._(6, _omitEnumNames ? '' : 'ITEM_KIND_TERMINAL_OUTPUT');
  static const ItemKind ITEM_KIND_ARTIFACT =
      ItemKind._(7, _omitEnumNames ? '' : 'ITEM_KIND_ARTIFACT');
  static const ItemKind ITEM_KIND_SUBAGENT_SPAWN =
      ItemKind._(8, _omitEnumNames ? '' : 'ITEM_KIND_SUBAGENT_SPAWN');
  static const ItemKind ITEM_KIND_SYSTEM_NOTICE =
      ItemKind._(9, _omitEnumNames ? '' : 'ITEM_KIND_SYSTEM_NOTICE');
  static const ItemKind ITEM_KIND_ACCOUNT_SWITCHED =
      ItemKind._(10, _omitEnumNames ? '' : 'ITEM_KIND_ACCOUNT_SWITCHED');
  static const ItemKind ITEM_KIND_RETRY_NOTICE =
      ItemKind._(11, _omitEnumNames ? '' : 'ITEM_KIND_RETRY_NOTICE');

  static const $core.List<ItemKind> values = <ItemKind>[
    ITEM_KIND_UNSPECIFIED,
    ITEM_KIND_USER_MESSAGE,
    ITEM_KIND_MARKDOWN,
    ITEM_KIND_THINKING,
    ITEM_KIND_TOOL_CALL,
    ITEM_KIND_FILE_DIFF,
    ITEM_KIND_TERMINAL_OUTPUT,
    ITEM_KIND_ARTIFACT,
    ITEM_KIND_SUBAGENT_SPAWN,
    ITEM_KIND_SYSTEM_NOTICE,
    ITEM_KIND_ACCOUNT_SWITCHED,
    ITEM_KIND_RETRY_NOTICE,
  ];

  static final $core.List<ItemKind?> _byValue =
      $pb.ProtobufEnum.$_initByValueList(values, 11);
  static ItemKind? valueOf($core.int value) =>
      value < 0 || value >= _byValue.length ? null : _byValue[value];

  const ItemKind._(super.value, super.name);
}

/// ItemStatus tracks whether a logical block is still streaming or finalized.
class ItemStatus extends $pb.ProtobufEnum {
  static const ItemStatus ITEM_STATUS_UNSPECIFIED =
      ItemStatus._(0, _omitEnumNames ? '' : 'ITEM_STATUS_UNSPECIFIED');
  static const ItemStatus ITEM_STATUS_IN_PROGRESS =
      ItemStatus._(1, _omitEnumNames ? '' : 'ITEM_STATUS_IN_PROGRESS');
  static const ItemStatus ITEM_STATUS_COMPLETED =
      ItemStatus._(2, _omitEnumNames ? '' : 'ITEM_STATUS_COMPLETED');
  static const ItemStatus ITEM_STATUS_FAILED =
      ItemStatus._(3, _omitEnumNames ? '' : 'ITEM_STATUS_FAILED');
  static const ItemStatus ITEM_STATUS_CANCELLED =
      ItemStatus._(4, _omitEnumNames ? '' : 'ITEM_STATUS_CANCELLED');

  static const $core.List<ItemStatus> values = <ItemStatus>[
    ITEM_STATUS_UNSPECIFIED,
    ITEM_STATUS_IN_PROGRESS,
    ITEM_STATUS_COMPLETED,
    ITEM_STATUS_FAILED,
    ITEM_STATUS_CANCELLED,
  ];

  static final $core.List<ItemStatus?> _byValue =
      $pb.ProtobufEnum.$_initByValueList(values, 4);
  static ItemStatus? valueOf($core.int value) =>
      value < 0 || value >= _byValue.length ? null : _byValue[value];

  const ItemStatus._(super.value, super.name);
}

/// FileChangeType indicates how a workspace file was modified in a FileDiffData block.
class FileChangeType extends $pb.ProtobufEnum {
  static const FileChangeType FILE_CHANGE_TYPE_UNSPECIFIED =
      FileChangeType._(0, _omitEnumNames ? '' : 'FILE_CHANGE_TYPE_UNSPECIFIED');
  static const FileChangeType FILE_CHANGE_TYPE_CREATE =
      FileChangeType._(1, _omitEnumNames ? '' : 'FILE_CHANGE_TYPE_CREATE');
  static const FileChangeType FILE_CHANGE_TYPE_MODIFY =
      FileChangeType._(2, _omitEnumNames ? '' : 'FILE_CHANGE_TYPE_MODIFY');
  static const FileChangeType FILE_CHANGE_TYPE_DELETE =
      FileChangeType._(3, _omitEnumNames ? '' : 'FILE_CHANGE_TYPE_DELETE');
  static const FileChangeType FILE_CHANGE_TYPE_RENAME =
      FileChangeType._(4, _omitEnumNames ? '' : 'FILE_CHANGE_TYPE_RENAME');

  static const $core.List<FileChangeType> values = <FileChangeType>[
    FILE_CHANGE_TYPE_UNSPECIFIED,
    FILE_CHANGE_TYPE_CREATE,
    FILE_CHANGE_TYPE_MODIFY,
    FILE_CHANGE_TYPE_DELETE,
    FILE_CHANGE_TYPE_RENAME,
  ];

  static final $core.List<FileChangeType?> _byValue =
      $pb.ProtobufEnum.$_initByValueList(values, 4);
  static FileChangeType? valueOf($core.int value) =>
      value < 0 || value >= _byValue.length ? null : _byValue[value];

  const FileChangeType._(super.value, super.name);
}

/// NotificationKind classifies gateway-emitted user notifications generated from derived phase transitions.
class NotificationKind extends $pb.ProtobufEnum {
  static const NotificationKind NOTIFICATION_KIND_UNSPECIFIED =
      NotificationKind._(
          0, _omitEnumNames ? '' : 'NOTIFICATION_KIND_UNSPECIFIED');
  static const NotificationKind NOTIFICATION_KIND_TURN_DONE =
      NotificationKind._(
          1, _omitEnumNames ? '' : 'NOTIFICATION_KIND_TURN_DONE');
  static const NotificationKind NOTIFICATION_KIND_NEEDS_APPROVAL =
      NotificationKind._(
          2, _omitEnumNames ? '' : 'NOTIFICATION_KIND_NEEDS_APPROVAL');
  static const NotificationKind NOTIFICATION_KIND_TURN_ERROR =
      NotificationKind._(
          3, _omitEnumNames ? '' : 'NOTIFICATION_KIND_TURN_ERROR');
  static const NotificationKind NOTIFICATION_KIND_QUOTA_EXHAUSTED =
      NotificationKind._(
          4, _omitEnumNames ? '' : 'NOTIFICATION_KIND_QUOTA_EXHAUSTED');
  static const NotificationKind NOTIFICATION_KIND_QUEUE_PAUSED =
      NotificationKind._(
          5, _omitEnumNames ? '' : 'NOTIFICATION_KIND_QUEUE_PAUSED');
  static const NotificationKind NOTIFICATION_KIND_NEEDS_CONFIRM =
      NotificationKind._(
          6, _omitEnumNames ? '' : 'NOTIFICATION_KIND_NEEDS_CONFIRM');
  static const NotificationKind NOTIFICATION_KIND_ACCOUNT_AUTH_REQUIRED =
      NotificationKind._(
          7, _omitEnumNames ? '' : 'NOTIFICATION_KIND_ACCOUNT_AUTH_REQUIRED');
  static const NotificationKind NOTIFICATION_KIND_NEEDS_INPUT =
      NotificationKind._(
          8, _omitEnumNames ? '' : 'NOTIFICATION_KIND_NEEDS_INPUT');

  static const $core.List<NotificationKind> values = <NotificationKind>[
    NOTIFICATION_KIND_UNSPECIFIED,
    NOTIFICATION_KIND_TURN_DONE,
    NOTIFICATION_KIND_NEEDS_APPROVAL,
    NOTIFICATION_KIND_TURN_ERROR,
    NOTIFICATION_KIND_QUOTA_EXHAUSTED,
    NOTIFICATION_KIND_QUEUE_PAUSED,
    NOTIFICATION_KIND_NEEDS_CONFIRM,
    NOTIFICATION_KIND_ACCOUNT_AUTH_REQUIRED,
    NOTIFICATION_KIND_NEEDS_INPUT,
  ];

  static final $core.List<NotificationKind?> _byValue =
      $pb.ProtobufEnum.$_initByValueList(values, 8);
  static NotificationKind? valueOf($core.int value) =>
      value < 0 || value >= _byValue.length ? null : _byValue[value];

  const NotificationKind._(super.value, super.name);
}

const $core.bool _omitEnumNames =
    $core.bool.fromEnvironment('protobuf.omit_enum_names');
