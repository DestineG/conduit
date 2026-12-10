// This is a generated file - do not edit.
//
// Generated from conduit/v2/event.proto.

// @dart = 3.3

// ignore_for_file: annotate_overrides, camel_case_types, comment_references
// ignore_for_file: constant_identifier_names
// ignore_for_file: curly_braces_in_flow_control_structures
// ignore_for_file: deprecated_member_use_from_same_package, library_prefixes
// ignore_for_file: non_constant_identifier_names, prefer_relative_imports

import 'dart:core' as $core;

import 'package:protobuf/protobuf.dart' as $pb;

/// QueuedTurnState tracks the lifecycle of a gateway-persisted queued user turn.
class QueuedTurnState extends $pb.ProtobufEnum {
  static const QueuedTurnState QUEUED_TURN_STATE_UNSPECIFIED =
      QueuedTurnState._(
          0, _omitEnumNames ? '' : 'QUEUED_TURN_STATE_UNSPECIFIED');
  static const QueuedTurnState QUEUED_TURN_STATE_QUEUED =
      QueuedTurnState._(1, _omitEnumNames ? '' : 'QUEUED_TURN_STATE_QUEUED');
  static const QueuedTurnState QUEUED_TURN_STATE_DISPATCHING =
      QueuedTurnState._(
          2, _omitEnumNames ? '' : 'QUEUED_TURN_STATE_DISPATCHING');
  static const QueuedTurnState QUEUED_TURN_STATE_PAUSED =
      QueuedTurnState._(3, _omitEnumNames ? '' : 'QUEUED_TURN_STATE_PAUSED');
  static const QueuedTurnState QUEUED_TURN_STATE_FAILED =
      QueuedTurnState._(4, _omitEnumNames ? '' : 'QUEUED_TURN_STATE_FAILED');

  static const $core.List<QueuedTurnState> values = <QueuedTurnState>[
    QUEUED_TURN_STATE_UNSPECIFIED,
    QUEUED_TURN_STATE_QUEUED,
    QUEUED_TURN_STATE_DISPATCHING,
    QUEUED_TURN_STATE_PAUSED,
    QUEUED_TURN_STATE_FAILED,
  ];

  static final $core.List<QueuedTurnState?> _byValue =
      $pb.ProtobufEnum.$_initByValueList(values, 4);
  static QueuedTurnState? valueOf($core.int value) =>
      value < 0 || value >= _byValue.length ? null : _byValue[value];

  const QueuedTurnState._(super.value, super.name);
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
  ];

  static final $core.List<ItemKind?> _byValue =
      $pb.ProtobufEnum.$_initByValueList(values, 9);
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

const $core.bool _omitEnumNames =
    $core.bool.fromEnvironment('protobuf.omit_enum_names');
