// This is a generated file - do not edit.
//
// Generated from conduit/v1/event.proto.

// @dart = 3.3

// ignore_for_file: annotate_overrides, camel_case_types, comment_references
// ignore_for_file: constant_identifier_names
// ignore_for_file: curly_braces_in_flow_control_structures
// ignore_for_file: deprecated_member_use_from_same_package, library_prefixes
// ignore_for_file: non_constant_identifier_names, prefer_relative_imports

import 'dart:core' as $core;

import 'package:fixnum/fixnum.dart' as $fixnum;
import 'package:protobuf/protobuf.dart' as $pb;

import 'approval.pb.dart' as $1;
import 'control.pb.dart' as $2;
import 'event.pbenum.dart';
import 'session.pb.dart' as $0;

export 'package:protobuf/protobuf.dart' show GeneratedMessageGenericExtensions;

export 'event.pbenum.dart';

/// ToolCallData holds structured tool invocation metadata and bounded result previews.
class ToolCallData extends $pb.GeneratedMessage {
  factory ToolCallData({
    $core.String? toolCallId,
    $core.String? toolName,
    $core.String? argsJson,
    $core.String? resultPreview,
    $core.String? resultBlobId,
    $core.bool? truncated,
    $core.String? errorMessage,
    $fixnum.Int64? durationMs,
  }) {
    final result = ToolCallData._();
    if (toolCallId != null) result.toolCallId = toolCallId;
    if (toolName != null) result.toolName = toolName;
    if (argsJson != null) result.argsJson = argsJson;
    if (resultPreview != null) result.resultPreview = resultPreview;
    if (resultBlobId != null) result.resultBlobId = resultBlobId;
    if (truncated != null) result.truncated = truncated;
    if (errorMessage != null) result.errorMessage = errorMessage;
    if (durationMs != null) result.durationMs = durationMs;
    return result;
  }

  ToolCallData._();

  factory ToolCallData.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ToolCallData()..mergeFromBuffer(data, registry);
  factory ToolCallData.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ToolCallData()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'ToolCallData',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'conduit.v1'),
      createEmptyInstance: ToolCallData.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'toolCallId')
    ..aOS(2, _omitFieldNames ? '' : 'toolName')
    ..aOS(3, _omitFieldNames ? '' : 'argsJson')
    ..aOS(4, _omitFieldNames ? '' : 'resultPreview')
    ..aOS(5, _omitFieldNames ? '' : 'resultBlobId')
    ..aOB(6, _omitFieldNames ? '' : 'truncated')
    ..aOS(7, _omitFieldNames ? '' : 'errorMessage')
    ..aInt64(8, _omitFieldNames ? '' : 'durationMs')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ToolCallData clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ToolCallData copyWith(void Function(ToolCallData) updates) =>
      super.copyWith((message) => updates(message as ToolCallData))
          as ToolCallData;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated('Use ToolCallData() / ToolCallData.new instead')
  static ToolCallData create() => ToolCallData._();
  static $pb.GeneratedMessage $_createMessage() => ToolCallData._();
  @$core.override
  ToolCallData createEmptyInstance() => ToolCallData._();
  @$core.pragma('dart2js:noInline')
  static ToolCallData getDefault() =>
      _defaultInstance ??= $pb.GeneratedMessage.$_defaultFor<ToolCallData>(
          ToolCallData.$_createMessage);
  static ToolCallData? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get toolCallId => $_getSZ(0);
  @$pb.TagNumber(1)
  set toolCallId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasToolCallId() => $_has(0);
  @$pb.TagNumber(1)
  void clearToolCallId() => $_clearField(1);

  @$pb.TagNumber(2)
  $core.String get toolName => $_getSZ(1);
  @$pb.TagNumber(2)
  set toolName($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasToolName() => $_has(1);
  @$pb.TagNumber(2)
  void clearToolName() => $_clearField(2);

  @$pb.TagNumber(3)
  $core.String get argsJson => $_getSZ(2);
  @$pb.TagNumber(3)
  set argsJson($core.String value) => $_setString(2, value);
  @$pb.TagNumber(3)
  $core.bool hasArgsJson() => $_has(2);
  @$pb.TagNumber(3)
  void clearArgsJson() => $_clearField(3);

  @$pb.TagNumber(4)
  $core.String get resultPreview => $_getSZ(3);
  @$pb.TagNumber(4)
  set resultPreview($core.String value) => $_setString(3, value);
  @$pb.TagNumber(4)
  $core.bool hasResultPreview() => $_has(3);
  @$pb.TagNumber(4)
  void clearResultPreview() => $_clearField(4);

  @$pb.TagNumber(5)
  $core.String get resultBlobId => $_getSZ(4);
  @$pb.TagNumber(5)
  set resultBlobId($core.String value) => $_setString(4, value);
  @$pb.TagNumber(5)
  $core.bool hasResultBlobId() => $_has(4);
  @$pb.TagNumber(5)
  void clearResultBlobId() => $_clearField(5);

  @$pb.TagNumber(6)
  $core.bool get truncated => $_getBF(5);
  @$pb.TagNumber(6)
  set truncated($core.bool value) => $_setBool(5, value);
  @$pb.TagNumber(6)
  $core.bool hasTruncated() => $_has(5);
  @$pb.TagNumber(6)
  void clearTruncated() => $_clearField(6);

  @$pb.TagNumber(7)
  $core.String get errorMessage => $_getSZ(6);
  @$pb.TagNumber(7)
  set errorMessage($core.String value) => $_setString(6, value);
  @$pb.TagNumber(7)
  $core.bool hasErrorMessage() => $_has(6);
  @$pb.TagNumber(7)
  void clearErrorMessage() => $_clearField(7);

  @$pb.TagNumber(8)
  $fixnum.Int64 get durationMs => $_getI64(7);
  @$pb.TagNumber(8)
  set durationMs($fixnum.Int64 value) => $_setInt64(7, value);
  @$pb.TagNumber(8)
  $core.bool hasDurationMs() => $_has(7);
  @$pb.TagNumber(8)
  void clearDurationMs() => $_clearField(8);
}

/// FileDiffData carries a structured unified diff suitable for native mobile Diff UI.
class FileDiffData extends $pb.GeneratedMessage {
  factory FileDiffData({
    $core.String? filePath,
    FileChangeType? changeType,
    $core.String? oldPath,
    $core.String? unifiedDiff,
    $core.int? additions,
    $core.int? deletions,
    $core.bool? truncated,
    $core.String? fullBlobId,
  }) {
    final result = FileDiffData._();
    if (filePath != null) result.filePath = filePath;
    if (changeType != null) result.changeType = changeType;
    if (oldPath != null) result.oldPath = oldPath;
    if (unifiedDiff != null) result.unifiedDiff = unifiedDiff;
    if (additions != null) result.additions = additions;
    if (deletions != null) result.deletions = deletions;
    if (truncated != null) result.truncated = truncated;
    if (fullBlobId != null) result.fullBlobId = fullBlobId;
    return result;
  }

  FileDiffData._();

  factory FileDiffData.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      FileDiffData()..mergeFromBuffer(data, registry);
  factory FileDiffData.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      FileDiffData()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'FileDiffData',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'conduit.v1'),
      createEmptyInstance: FileDiffData.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'filePath')
    ..aE<FileChangeType>(2, _omitFieldNames ? '' : 'changeType',
        enumValues: FileChangeType.values)
    ..aOS(3, _omitFieldNames ? '' : 'oldPath')
    ..aOS(4, _omitFieldNames ? '' : 'unifiedDiff')
    ..aI(5, _omitFieldNames ? '' : 'additions')
    ..aI(6, _omitFieldNames ? '' : 'deletions')
    ..aOB(7, _omitFieldNames ? '' : 'truncated')
    ..aOS(8, _omitFieldNames ? '' : 'fullBlobId')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  FileDiffData clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  FileDiffData copyWith(void Function(FileDiffData) updates) =>
      super.copyWith((message) => updates(message as FileDiffData))
          as FileDiffData;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated('Use FileDiffData() / FileDiffData.new instead')
  static FileDiffData create() => FileDiffData._();
  static $pb.GeneratedMessage $_createMessage() => FileDiffData._();
  @$core.override
  FileDiffData createEmptyInstance() => FileDiffData._();
  @$core.pragma('dart2js:noInline')
  static FileDiffData getDefault() =>
      _defaultInstance ??= $pb.GeneratedMessage.$_defaultFor<FileDiffData>(
          FileDiffData.$_createMessage);
  static FileDiffData? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get filePath => $_getSZ(0);
  @$pb.TagNumber(1)
  set filePath($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasFilePath() => $_has(0);
  @$pb.TagNumber(1)
  void clearFilePath() => $_clearField(1);

  @$pb.TagNumber(2)
  FileChangeType get changeType => $_getN(1);
  @$pb.TagNumber(2)
  set changeType(FileChangeType value) => $_setField(2, value);
  @$pb.TagNumber(2)
  $core.bool hasChangeType() => $_has(1);
  @$pb.TagNumber(2)
  void clearChangeType() => $_clearField(2);

  @$pb.TagNumber(3)
  $core.String get oldPath => $_getSZ(2);
  @$pb.TagNumber(3)
  set oldPath($core.String value) => $_setString(2, value);
  @$pb.TagNumber(3)
  $core.bool hasOldPath() => $_has(2);
  @$pb.TagNumber(3)
  void clearOldPath() => $_clearField(3);

  @$pb.TagNumber(4)
  $core.String get unifiedDiff => $_getSZ(3);
  @$pb.TagNumber(4)
  set unifiedDiff($core.String value) => $_setString(3, value);
  @$pb.TagNumber(4)
  $core.bool hasUnifiedDiff() => $_has(3);
  @$pb.TagNumber(4)
  void clearUnifiedDiff() => $_clearField(4);

  @$pb.TagNumber(5)
  $core.int get additions => $_getIZ(4);
  @$pb.TagNumber(5)
  set additions($core.int value) => $_setSignedInt32(4, value);
  @$pb.TagNumber(5)
  $core.bool hasAdditions() => $_has(4);
  @$pb.TagNumber(5)
  void clearAdditions() => $_clearField(5);

  @$pb.TagNumber(6)
  $core.int get deletions => $_getIZ(5);
  @$pb.TagNumber(6)
  set deletions($core.int value) => $_setSignedInt32(5, value);
  @$pb.TagNumber(6)
  $core.bool hasDeletions() => $_has(5);
  @$pb.TagNumber(6)
  void clearDeletions() => $_clearField(6);

  @$pb.TagNumber(7)
  $core.bool get truncated => $_getBF(6);
  @$pb.TagNumber(7)
  set truncated($core.bool value) => $_setBool(6, value);
  @$pb.TagNumber(7)
  $core.bool hasTruncated() => $_has(6);
  @$pb.TagNumber(7)
  void clearTruncated() => $_clearField(7);

  @$pb.TagNumber(8)
  $core.String get fullBlobId => $_getSZ(7);
  @$pb.TagNumber(8)
  set fullBlobId($core.String value) => $_setString(7, value);
  @$pb.TagNumber(8)
  $core.bool hasFullBlobId() => $_has(7);
  @$pb.TagNumber(8)
  void clearFullBlobId() => $_clearField(8);
}

/// TerminalOutputData captures bounded command output chunks and exit status.
class TerminalOutputData extends $pb.GeneratedMessage {
  factory TerminalOutputData({
    $core.String? commandLine,
    $core.String? cwd,
    $core.int? exitCode,
    $core.bool? hasExitCode_4,
    $core.String? chunkText,
    $core.bool? isAnsi,
    $core.bool? truncated,
    $core.String? fullBlobId,
  }) {
    final result = TerminalOutputData._();
    if (commandLine != null) result.commandLine = commandLine;
    if (cwd != null) result.cwd = cwd;
    if (exitCode != null) result.exitCode = exitCode;
    if (hasExitCode_4 != null) result.hasExitCode_4 = hasExitCode_4;
    if (chunkText != null) result.chunkText = chunkText;
    if (isAnsi != null) result.isAnsi = isAnsi;
    if (truncated != null) result.truncated = truncated;
    if (fullBlobId != null) result.fullBlobId = fullBlobId;
    return result;
  }

  TerminalOutputData._();

  factory TerminalOutputData.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      TerminalOutputData()..mergeFromBuffer(data, registry);
  factory TerminalOutputData.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      TerminalOutputData()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'TerminalOutputData',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'conduit.v1'),
      createEmptyInstance: TerminalOutputData.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'commandLine')
    ..aOS(2, _omitFieldNames ? '' : 'cwd')
    ..aI(3, _omitFieldNames ? '' : 'exitCode')
    ..aOB(4, _omitFieldNames ? '' : 'hasExitCode')
    ..aOS(5, _omitFieldNames ? '' : 'chunkText')
    ..aOB(6, _omitFieldNames ? '' : 'isAnsi')
    ..aOB(7, _omitFieldNames ? '' : 'truncated')
    ..aOS(8, _omitFieldNames ? '' : 'fullBlobId')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  TerminalOutputData clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  TerminalOutputData copyWith(void Function(TerminalOutputData) updates) =>
      super.copyWith((message) => updates(message as TerminalOutputData))
          as TerminalOutputData;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated('Use TerminalOutputData() / TerminalOutputData.new instead')
  static TerminalOutputData create() => TerminalOutputData._();
  static $pb.GeneratedMessage $_createMessage() => TerminalOutputData._();
  @$core.override
  TerminalOutputData createEmptyInstance() => TerminalOutputData._();
  @$core.pragma('dart2js:noInline')
  static TerminalOutputData getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<TerminalOutputData>(
          TerminalOutputData.$_createMessage);
  static TerminalOutputData? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get commandLine => $_getSZ(0);
  @$pb.TagNumber(1)
  set commandLine($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasCommandLine() => $_has(0);
  @$pb.TagNumber(1)
  void clearCommandLine() => $_clearField(1);

  @$pb.TagNumber(2)
  $core.String get cwd => $_getSZ(1);
  @$pb.TagNumber(2)
  set cwd($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasCwd() => $_has(1);
  @$pb.TagNumber(2)
  void clearCwd() => $_clearField(2);

  @$pb.TagNumber(3)
  $core.int get exitCode => $_getIZ(2);
  @$pb.TagNumber(3)
  set exitCode($core.int value) => $_setSignedInt32(2, value);
  @$pb.TagNumber(3)
  $core.bool hasExitCode() => $_has(2);
  @$pb.TagNumber(3)
  void clearExitCode() => $_clearField(3);

  @$pb.TagNumber(4)
  $core.bool get hasExitCode_4 => $_getBF(3);
  @$pb.TagNumber(4)
  set hasExitCode_4($core.bool value) => $_setBool(3, value);
  @$pb.TagNumber(4)
  $core.bool hasHasExitCode_4() => $_has(3);
  @$pb.TagNumber(4)
  void clearHasExitCode_4() => $_clearField(4);

  @$pb.TagNumber(5)
  $core.String get chunkText => $_getSZ(4);
  @$pb.TagNumber(5)
  set chunkText($core.String value) => $_setString(4, value);
  @$pb.TagNumber(5)
  $core.bool hasChunkText() => $_has(4);
  @$pb.TagNumber(5)
  void clearChunkText() => $_clearField(5);

  @$pb.TagNumber(6)
  $core.bool get isAnsi => $_getBF(5);
  @$pb.TagNumber(6)
  set isAnsi($core.bool value) => $_setBool(5, value);
  @$pb.TagNumber(6)
  $core.bool hasIsAnsi() => $_has(5);
  @$pb.TagNumber(6)
  void clearIsAnsi() => $_clearField(6);

  @$pb.TagNumber(7)
  $core.bool get truncated => $_getBF(6);
  @$pb.TagNumber(7)
  set truncated($core.bool value) => $_setBool(6, value);
  @$pb.TagNumber(7)
  $core.bool hasTruncated() => $_has(6);
  @$pb.TagNumber(7)
  void clearTruncated() => $_clearField(7);

  @$pb.TagNumber(8)
  $core.String get fullBlobId => $_getSZ(7);
  @$pb.TagNumber(8)
  set fullBlobId($core.String value) => $_setString(7, value);
  @$pb.TagNumber(8)
  $core.bool hasFullBlobId() => $_has(7);
  @$pb.TagNumber(8)
  void clearFullBlobId() => $_clearField(8);
}

/// ArtifactData references a rich agent artifact (plan, report, image, pre-rendered Mermaid SVG).
class ArtifactData extends $pb.GeneratedMessage {
  factory ArtifactData({
    $core.String? artifactId,
    $core.String? title,
    $core.String? mimeType,
    $core.String? relativePath,
    $core.String? previewText,
    $core.String? blobId,
    $fixnum.Int64? sizeBytes,
    $core.String? renderedSvgBlobId,
  }) {
    final result = ArtifactData._();
    if (artifactId != null) result.artifactId = artifactId;
    if (title != null) result.title = title;
    if (mimeType != null) result.mimeType = mimeType;
    if (relativePath != null) result.relativePath = relativePath;
    if (previewText != null) result.previewText = previewText;
    if (blobId != null) result.blobId = blobId;
    if (sizeBytes != null) result.sizeBytes = sizeBytes;
    if (renderedSvgBlobId != null) result.renderedSvgBlobId = renderedSvgBlobId;
    return result;
  }

  ArtifactData._();

  factory ArtifactData.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ArtifactData()..mergeFromBuffer(data, registry);
  factory ArtifactData.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ArtifactData()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'ArtifactData',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'conduit.v1'),
      createEmptyInstance: ArtifactData.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'artifactId')
    ..aOS(2, _omitFieldNames ? '' : 'title')
    ..aOS(3, _omitFieldNames ? '' : 'mimeType')
    ..aOS(4, _omitFieldNames ? '' : 'relativePath')
    ..aOS(5, _omitFieldNames ? '' : 'previewText')
    ..aOS(6, _omitFieldNames ? '' : 'blobId')
    ..a<$fixnum.Int64>(
        7, _omitFieldNames ? '' : 'sizeBytes', $pb.PbFieldType.OU6,
        defaultOrMaker: $fixnum.Int64.ZERO)
    ..aOS(8, _omitFieldNames ? '' : 'renderedSvgBlobId')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ArtifactData clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ArtifactData copyWith(void Function(ArtifactData) updates) =>
      super.copyWith((message) => updates(message as ArtifactData))
          as ArtifactData;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated('Use ArtifactData() / ArtifactData.new instead')
  static ArtifactData create() => ArtifactData._();
  static $pb.GeneratedMessage $_createMessage() => ArtifactData._();
  @$core.override
  ArtifactData createEmptyInstance() => ArtifactData._();
  @$core.pragma('dart2js:noInline')
  static ArtifactData getDefault() =>
      _defaultInstance ??= $pb.GeneratedMessage.$_defaultFor<ArtifactData>(
          ArtifactData.$_createMessage);
  static ArtifactData? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get artifactId => $_getSZ(0);
  @$pb.TagNumber(1)
  set artifactId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasArtifactId() => $_has(0);
  @$pb.TagNumber(1)
  void clearArtifactId() => $_clearField(1);

  @$pb.TagNumber(2)
  $core.String get title => $_getSZ(1);
  @$pb.TagNumber(2)
  set title($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasTitle() => $_has(1);
  @$pb.TagNumber(2)
  void clearTitle() => $_clearField(2);

  @$pb.TagNumber(3)
  $core.String get mimeType => $_getSZ(2);
  @$pb.TagNumber(3)
  set mimeType($core.String value) => $_setString(2, value);
  @$pb.TagNumber(3)
  $core.bool hasMimeType() => $_has(2);
  @$pb.TagNumber(3)
  void clearMimeType() => $_clearField(3);

  @$pb.TagNumber(4)
  $core.String get relativePath => $_getSZ(3);
  @$pb.TagNumber(4)
  set relativePath($core.String value) => $_setString(3, value);
  @$pb.TagNumber(4)
  $core.bool hasRelativePath() => $_has(3);
  @$pb.TagNumber(4)
  void clearRelativePath() => $_clearField(4);

  @$pb.TagNumber(5)
  $core.String get previewText => $_getSZ(4);
  @$pb.TagNumber(5)
  set previewText($core.String value) => $_setString(4, value);
  @$pb.TagNumber(5)
  $core.bool hasPreviewText() => $_has(4);
  @$pb.TagNumber(5)
  void clearPreviewText() => $_clearField(5);

  @$pb.TagNumber(6)
  $core.String get blobId => $_getSZ(5);
  @$pb.TagNumber(6)
  set blobId($core.String value) => $_setString(5, value);
  @$pb.TagNumber(6)
  $core.bool hasBlobId() => $_has(5);
  @$pb.TagNumber(6)
  void clearBlobId() => $_clearField(6);

  @$pb.TagNumber(7)
  $fixnum.Int64 get sizeBytes => $_getI64(6);
  @$pb.TagNumber(7)
  set sizeBytes($fixnum.Int64 value) => $_setInt64(6, value);
  @$pb.TagNumber(7)
  $core.bool hasSizeBytes() => $_has(6);
  @$pb.TagNumber(7)
  void clearSizeBytes() => $_clearField(7);

  @$pb.TagNumber(8)
  $core.String get renderedSvgBlobId => $_getSZ(7);
  @$pb.TagNumber(8)
  set renderedSvgBlobId($core.String value) => $_setString(7, value);
  @$pb.TagNumber(8)
  $core.bool hasRenderedSvgBlobId() => $_has(7);
  @$pb.TagNumber(8)
  void clearRenderedSvgBlobId() => $_clearField(8);
}

/// SubagentSpawnData links a child session so mobile clients can build a live topology tree.
class SubagentSpawnData extends $pb.GeneratedMessage {
  factory SubagentSpawnData({
    $core.String? childSessionId,
    $core.String? childAgentId,
    $core.String? roleName,
    $core.String? taskSummary,
    $0.SessionStatus? childStatus,
  }) {
    final result = SubagentSpawnData._();
    if (childSessionId != null) result.childSessionId = childSessionId;
    if (childAgentId != null) result.childAgentId = childAgentId;
    if (roleName != null) result.roleName = roleName;
    if (taskSummary != null) result.taskSummary = taskSummary;
    if (childStatus != null) result.childStatus = childStatus;
    return result;
  }

  SubagentSpawnData._();

  factory SubagentSpawnData.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      SubagentSpawnData()..mergeFromBuffer(data, registry);
  factory SubagentSpawnData.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      SubagentSpawnData()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'SubagentSpawnData',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'conduit.v1'),
      createEmptyInstance: SubagentSpawnData.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'childSessionId')
    ..aOS(2, _omitFieldNames ? '' : 'childAgentId')
    ..aOS(3, _omitFieldNames ? '' : 'roleName')
    ..aOS(4, _omitFieldNames ? '' : 'taskSummary')
    ..aE<$0.SessionStatus>(5, _omitFieldNames ? '' : 'childStatus',
        enumValues: $0.SessionStatus.values)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  SubagentSpawnData clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  SubagentSpawnData copyWith(void Function(SubagentSpawnData) updates) =>
      super.copyWith((message) => updates(message as SubagentSpawnData))
          as SubagentSpawnData;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated('Use SubagentSpawnData() / SubagentSpawnData.new instead')
  static SubagentSpawnData create() => SubagentSpawnData._();
  static $pb.GeneratedMessage $_createMessage() => SubagentSpawnData._();
  @$core.override
  SubagentSpawnData createEmptyInstance() => SubagentSpawnData._();
  @$core.pragma('dart2js:noInline')
  static SubagentSpawnData getDefault() =>
      _defaultInstance ??= $pb.GeneratedMessage.$_defaultFor<SubagentSpawnData>(
          SubagentSpawnData.$_createMessage);
  static SubagentSpawnData? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get childSessionId => $_getSZ(0);
  @$pb.TagNumber(1)
  set childSessionId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasChildSessionId() => $_has(0);
  @$pb.TagNumber(1)
  void clearChildSessionId() => $_clearField(1);

  @$pb.TagNumber(2)
  $core.String get childAgentId => $_getSZ(1);
  @$pb.TagNumber(2)
  set childAgentId($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasChildAgentId() => $_has(1);
  @$pb.TagNumber(2)
  void clearChildAgentId() => $_clearField(2);

  @$pb.TagNumber(3)
  $core.String get roleName => $_getSZ(2);
  @$pb.TagNumber(3)
  set roleName($core.String value) => $_setString(2, value);
  @$pb.TagNumber(3)
  $core.bool hasRoleName() => $_has(2);
  @$pb.TagNumber(3)
  void clearRoleName() => $_clearField(3);

  @$pb.TagNumber(4)
  $core.String get taskSummary => $_getSZ(3);
  @$pb.TagNumber(4)
  set taskSummary($core.String value) => $_setString(3, value);
  @$pb.TagNumber(4)
  $core.bool hasTaskSummary() => $_has(3);
  @$pb.TagNumber(4)
  void clearTaskSummary() => $_clearField(4);

  @$pb.TagNumber(5)
  $0.SessionStatus get childStatus => $_getN(4);
  @$pb.TagNumber(5)
  set childStatus($0.SessionStatus value) => $_setField(5, value);
  @$pb.TagNumber(5)
  $core.bool hasChildStatus() => $_has(4);
  @$pb.TagNumber(5)
  void clearChildStatus() => $_clearField(5);
}

/// Item is a logical timeline block used both during live updates and in compacted snapshots.
class Item extends $pb.GeneratedMessage {
  factory Item({
    $core.String? itemId,
    $core.String? turnId,
    ItemKind? kind,
    ItemStatus? status,
    $core.String? text,
    ToolCallData? toolCall,
    FileDiffData? fileDiff,
    TerminalOutputData? terminal,
    ArtifactData? artifact,
    SubagentSpawnData? subagent,
    $fixnum.Int64? startedAtMs,
    $fixnum.Int64? updatedAtMs,
    $fixnum.Int64? lastSeq,
  }) {
    final result = Item._();
    if (itemId != null) result.itemId = itemId;
    if (turnId != null) result.turnId = turnId;
    if (kind != null) result.kind = kind;
    if (status != null) result.status = status;
    if (text != null) result.text = text;
    if (toolCall != null) result.toolCall = toolCall;
    if (fileDiff != null) result.fileDiff = fileDiff;
    if (terminal != null) result.terminal = terminal;
    if (artifact != null) result.artifact = artifact;
    if (subagent != null) result.subagent = subagent;
    if (startedAtMs != null) result.startedAtMs = startedAtMs;
    if (updatedAtMs != null) result.updatedAtMs = updatedAtMs;
    if (lastSeq != null) result.lastSeq = lastSeq;
    return result;
  }

  Item._();

  factory Item.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      Item()..mergeFromBuffer(data, registry);
  factory Item.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      Item()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'Item',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'conduit.v1'),
      createEmptyInstance: Item.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'itemId')
    ..aOS(2, _omitFieldNames ? '' : 'turnId')
    ..aE<ItemKind>(3, _omitFieldNames ? '' : 'kind',
        enumValues: ItemKind.values)
    ..aE<ItemStatus>(4, _omitFieldNames ? '' : 'status',
        enumValues: ItemStatus.values)
    ..aOS(5, _omitFieldNames ? '' : 'text')
    ..aOM<ToolCallData>(6, _omitFieldNames ? '' : 'toolCall',
        subBuilder: ToolCallData.$_createMessage)
    ..aOM<FileDiffData>(7, _omitFieldNames ? '' : 'fileDiff',
        subBuilder: FileDiffData.$_createMessage)
    ..aOM<TerminalOutputData>(8, _omitFieldNames ? '' : 'terminal',
        subBuilder: TerminalOutputData.$_createMessage)
    ..aOM<ArtifactData>(9, _omitFieldNames ? '' : 'artifact',
        subBuilder: ArtifactData.$_createMessage)
    ..aOM<SubagentSpawnData>(10, _omitFieldNames ? '' : 'subagent',
        subBuilder: SubagentSpawnData.$_createMessage)
    ..aInt64(11, _omitFieldNames ? '' : 'startedAtMs')
    ..aInt64(12, _omitFieldNames ? '' : 'updatedAtMs')
    ..a<$fixnum.Int64>(
        13, _omitFieldNames ? '' : 'lastSeq', $pb.PbFieldType.OU6,
        defaultOrMaker: $fixnum.Int64.ZERO)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  Item clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  Item copyWith(void Function(Item) updates) =>
      super.copyWith((message) => updates(message as Item)) as Item;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated('Use Item() / Item.new instead')
  static Item create() => Item._();
  static $pb.GeneratedMessage $_createMessage() => Item._();
  @$core.override
  Item createEmptyInstance() => Item._();
  @$core.pragma('dart2js:noInline')
  static Item getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<Item>(Item.$_createMessage);
  static Item? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get itemId => $_getSZ(0);
  @$pb.TagNumber(1)
  set itemId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasItemId() => $_has(0);
  @$pb.TagNumber(1)
  void clearItemId() => $_clearField(1);

  @$pb.TagNumber(2)
  $core.String get turnId => $_getSZ(1);
  @$pb.TagNumber(2)
  set turnId($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasTurnId() => $_has(1);
  @$pb.TagNumber(2)
  void clearTurnId() => $_clearField(2);

  @$pb.TagNumber(3)
  ItemKind get kind => $_getN(2);
  @$pb.TagNumber(3)
  set kind(ItemKind value) => $_setField(3, value);
  @$pb.TagNumber(3)
  $core.bool hasKind() => $_has(2);
  @$pb.TagNumber(3)
  void clearKind() => $_clearField(3);

  @$pb.TagNumber(4)
  ItemStatus get status => $_getN(3);
  @$pb.TagNumber(4)
  set status(ItemStatus value) => $_setField(4, value);
  @$pb.TagNumber(4)
  $core.bool hasStatus() => $_has(3);
  @$pb.TagNumber(4)
  void clearStatus() => $_clearField(4);

  @$pb.TagNumber(5)
  $core.String get text => $_getSZ(4);
  @$pb.TagNumber(5)
  set text($core.String value) => $_setString(4, value);
  @$pb.TagNumber(5)
  $core.bool hasText() => $_has(4);
  @$pb.TagNumber(5)
  void clearText() => $_clearField(5);

  @$pb.TagNumber(6)
  ToolCallData get toolCall => $_getN(5);
  @$pb.TagNumber(6)
  set toolCall(ToolCallData value) => $_setField(6, value);
  @$pb.TagNumber(6)
  $core.bool hasToolCall() => $_has(5);
  @$pb.TagNumber(6)
  void clearToolCall() => $_clearField(6);
  @$pb.TagNumber(6)
  ToolCallData ensureToolCall() => $_ensure(5);

  @$pb.TagNumber(7)
  FileDiffData get fileDiff => $_getN(6);
  @$pb.TagNumber(7)
  set fileDiff(FileDiffData value) => $_setField(7, value);
  @$pb.TagNumber(7)
  $core.bool hasFileDiff() => $_has(6);
  @$pb.TagNumber(7)
  void clearFileDiff() => $_clearField(7);
  @$pb.TagNumber(7)
  FileDiffData ensureFileDiff() => $_ensure(6);

  @$pb.TagNumber(8)
  TerminalOutputData get terminal => $_getN(7);
  @$pb.TagNumber(8)
  set terminal(TerminalOutputData value) => $_setField(8, value);
  @$pb.TagNumber(8)
  $core.bool hasTerminal() => $_has(7);
  @$pb.TagNumber(8)
  void clearTerminal() => $_clearField(8);
  @$pb.TagNumber(8)
  TerminalOutputData ensureTerminal() => $_ensure(7);

  @$pb.TagNumber(9)
  ArtifactData get artifact => $_getN(8);
  @$pb.TagNumber(9)
  set artifact(ArtifactData value) => $_setField(9, value);
  @$pb.TagNumber(9)
  $core.bool hasArtifact() => $_has(8);
  @$pb.TagNumber(9)
  void clearArtifact() => $_clearField(9);
  @$pb.TagNumber(9)
  ArtifactData ensureArtifact() => $_ensure(8);

  @$pb.TagNumber(10)
  SubagentSpawnData get subagent => $_getN(9);
  @$pb.TagNumber(10)
  set subagent(SubagentSpawnData value) => $_setField(10, value);
  @$pb.TagNumber(10)
  $core.bool hasSubagent() => $_has(9);
  @$pb.TagNumber(10)
  void clearSubagent() => $_clearField(10);
  @$pb.TagNumber(10)
  SubagentSpawnData ensureSubagent() => $_ensure(9);

  @$pb.TagNumber(11)
  $fixnum.Int64 get startedAtMs => $_getI64(10);
  @$pb.TagNumber(11)
  set startedAtMs($fixnum.Int64 value) => $_setInt64(10, value);
  @$pb.TagNumber(11)
  $core.bool hasStartedAtMs() => $_has(10);
  @$pb.TagNumber(11)
  void clearStartedAtMs() => $_clearField(11);

  @$pb.TagNumber(12)
  $fixnum.Int64 get updatedAtMs => $_getI64(11);
  @$pb.TagNumber(12)
  set updatedAtMs($fixnum.Int64 value) => $_setInt64(11, value);
  @$pb.TagNumber(12)
  $core.bool hasUpdatedAtMs() => $_has(11);
  @$pb.TagNumber(12)
  void clearUpdatedAtMs() => $_clearField(12);

  @$pb.TagNumber(13)
  $fixnum.Int64 get lastSeq => $_getI64(12);
  @$pb.TagNumber(13)
  set lastSeq($fixnum.Int64 value) => $_setInt64(12, value);
  @$pb.TagNumber(13)
  $core.bool hasLastSeq() => $_has(12);
  @$pb.TagNumber(13)
  void clearLastSeq() => $_clearField(13);
}

/// SessionStateChangedEvent signals a lifecycle status change on a session.
class SessionStateChangedEvent extends $pb.GeneratedMessage {
  factory SessionStateChangedEvent({
    $0.SessionStatus? previousStatus,
    $0.SessionStatus? currentStatus,
    $core.String? reason,
    $0.Session? session,
  }) {
    final result = SessionStateChangedEvent._();
    if (previousStatus != null) result.previousStatus = previousStatus;
    if (currentStatus != null) result.currentStatus = currentStatus;
    if (reason != null) result.reason = reason;
    if (session != null) result.session = session;
    return result;
  }

  SessionStateChangedEvent._();

  factory SessionStateChangedEvent.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      SessionStateChangedEvent()..mergeFromBuffer(data, registry);
  factory SessionStateChangedEvent.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      SessionStateChangedEvent()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'SessionStateChangedEvent',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'conduit.v1'),
      createEmptyInstance: SessionStateChangedEvent.$_createMessage)
    ..aE<$0.SessionStatus>(1, _omitFieldNames ? '' : 'previousStatus',
        enumValues: $0.SessionStatus.values)
    ..aE<$0.SessionStatus>(2, _omitFieldNames ? '' : 'currentStatus',
        enumValues: $0.SessionStatus.values)
    ..aOS(3, _omitFieldNames ? '' : 'reason')
    ..aOM<$0.Session>(4, _omitFieldNames ? '' : 'session',
        subBuilder: $0.Session.$_createMessage)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  SessionStateChangedEvent clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  SessionStateChangedEvent copyWith(
          void Function(SessionStateChangedEvent) updates) =>
      super.copyWith((message) => updates(message as SessionStateChangedEvent))
          as SessionStateChangedEvent;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use SessionStateChangedEvent() / SessionStateChangedEvent.new instead')
  static SessionStateChangedEvent create() => SessionStateChangedEvent._();
  static $pb.GeneratedMessage $_createMessage() => SessionStateChangedEvent._();
  @$core.override
  SessionStateChangedEvent createEmptyInstance() =>
      SessionStateChangedEvent._();
  @$core.pragma('dart2js:noInline')
  static SessionStateChangedEvent getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<SessionStateChangedEvent>(
          SessionStateChangedEvent.$_createMessage);
  static SessionStateChangedEvent? _defaultInstance;

  @$pb.TagNumber(1)
  $0.SessionStatus get previousStatus => $_getN(0);
  @$pb.TagNumber(1)
  set previousStatus($0.SessionStatus value) => $_setField(1, value);
  @$pb.TagNumber(1)
  $core.bool hasPreviousStatus() => $_has(0);
  @$pb.TagNumber(1)
  void clearPreviousStatus() => $_clearField(1);

  @$pb.TagNumber(2)
  $0.SessionStatus get currentStatus => $_getN(1);
  @$pb.TagNumber(2)
  set currentStatus($0.SessionStatus value) => $_setField(2, value);
  @$pb.TagNumber(2)
  $core.bool hasCurrentStatus() => $_has(1);
  @$pb.TagNumber(2)
  void clearCurrentStatus() => $_clearField(2);

  @$pb.TagNumber(3)
  $core.String get reason => $_getSZ(2);
  @$pb.TagNumber(3)
  set reason($core.String value) => $_setString(2, value);
  @$pb.TagNumber(3)
  $core.bool hasReason() => $_has(2);
  @$pb.TagNumber(3)
  void clearReason() => $_clearField(3);

  @$pb.TagNumber(4)
  $0.Session get session => $_getN(3);
  @$pb.TagNumber(4)
  set session($0.Session value) => $_setField(4, value);
  @$pb.TagNumber(4)
  $core.bool hasSession() => $_has(3);
  @$pb.TagNumber(4)
  void clearSession() => $_clearField(4);
  @$pb.TagNumber(4)
  $0.Session ensureSession() => $_ensure(3);
}

/// TurnStartedEvent marks the start of a new user/agent execution turn.
class TurnStartedEvent extends $pb.GeneratedMessage {
  factory TurnStartedEvent({
    $core.String? turnId,
    $core.String? promptPreview,
  }) {
    final result = TurnStartedEvent._();
    if (turnId != null) result.turnId = turnId;
    if (promptPreview != null) result.promptPreview = promptPreview;
    return result;
  }

  TurnStartedEvent._();

  factory TurnStartedEvent.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      TurnStartedEvent()..mergeFromBuffer(data, registry);
  factory TurnStartedEvent.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      TurnStartedEvent()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'TurnStartedEvent',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'conduit.v1'),
      createEmptyInstance: TurnStartedEvent.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'turnId')
    ..aOS(2, _omitFieldNames ? '' : 'promptPreview')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  TurnStartedEvent clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  TurnStartedEvent copyWith(void Function(TurnStartedEvent) updates) =>
      super.copyWith((message) => updates(message as TurnStartedEvent))
          as TurnStartedEvent;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated('Use TurnStartedEvent() / TurnStartedEvent.new instead')
  static TurnStartedEvent create() => TurnStartedEvent._();
  static $pb.GeneratedMessage $_createMessage() => TurnStartedEvent._();
  @$core.override
  TurnStartedEvent createEmptyInstance() => TurnStartedEvent._();
  @$core.pragma('dart2js:noInline')
  static TurnStartedEvent getDefault() =>
      _defaultInstance ??= $pb.GeneratedMessage.$_defaultFor<TurnStartedEvent>(
          TurnStartedEvent.$_createMessage);
  static TurnStartedEvent? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get turnId => $_getSZ(0);
  @$pb.TagNumber(1)
  set turnId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasTurnId() => $_has(0);
  @$pb.TagNumber(1)
  void clearTurnId() => $_clearField(1);

  @$pb.TagNumber(2)
  $core.String get promptPreview => $_getSZ(1);
  @$pb.TagNumber(2)
  set promptPreview($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasPromptPreview() => $_has(1);
  @$pb.TagNumber(2)
  void clearPromptPreview() => $_clearField(2);
}

/// TurnCompletedEvent marks the end of a turn along with termination reason and usage.
class TurnCompletedEvent extends $pb.GeneratedMessage {
  factory TurnCompletedEvent({
    $core.String? turnId,
    $core.String? terminationReason,
    $0.UsageMetrics? usage,
    $core.String? errorMessage,
  }) {
    final result = TurnCompletedEvent._();
    if (turnId != null) result.turnId = turnId;
    if (terminationReason != null) result.terminationReason = terminationReason;
    if (usage != null) result.usage = usage;
    if (errorMessage != null) result.errorMessage = errorMessage;
    return result;
  }

  TurnCompletedEvent._();

  factory TurnCompletedEvent.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      TurnCompletedEvent()..mergeFromBuffer(data, registry);
  factory TurnCompletedEvent.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      TurnCompletedEvent()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'TurnCompletedEvent',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'conduit.v1'),
      createEmptyInstance: TurnCompletedEvent.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'turnId')
    ..aOS(2, _omitFieldNames ? '' : 'terminationReason')
    ..aOM<$0.UsageMetrics>(3, _omitFieldNames ? '' : 'usage',
        subBuilder: $0.UsageMetrics.$_createMessage)
    ..aOS(4, _omitFieldNames ? '' : 'errorMessage')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  TurnCompletedEvent clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  TurnCompletedEvent copyWith(void Function(TurnCompletedEvent) updates) =>
      super.copyWith((message) => updates(message as TurnCompletedEvent))
          as TurnCompletedEvent;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated('Use TurnCompletedEvent() / TurnCompletedEvent.new instead')
  static TurnCompletedEvent create() => TurnCompletedEvent._();
  static $pb.GeneratedMessage $_createMessage() => TurnCompletedEvent._();
  @$core.override
  TurnCompletedEvent createEmptyInstance() => TurnCompletedEvent._();
  @$core.pragma('dart2js:noInline')
  static TurnCompletedEvent getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<TurnCompletedEvent>(
          TurnCompletedEvent.$_createMessage);
  static TurnCompletedEvent? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get turnId => $_getSZ(0);
  @$pb.TagNumber(1)
  set turnId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasTurnId() => $_has(0);
  @$pb.TagNumber(1)
  void clearTurnId() => $_clearField(1);

  @$pb.TagNumber(2)
  $core.String get terminationReason => $_getSZ(1);
  @$pb.TagNumber(2)
  set terminationReason($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasTerminationReason() => $_has(1);
  @$pb.TagNumber(2)
  void clearTerminationReason() => $_clearField(2);

  @$pb.TagNumber(3)
  $0.UsageMetrics get usage => $_getN(2);
  @$pb.TagNumber(3)
  set usage($0.UsageMetrics value) => $_setField(3, value);
  @$pb.TagNumber(3)
  $core.bool hasUsage() => $_has(2);
  @$pb.TagNumber(3)
  void clearUsage() => $_clearField(3);
  @$pb.TagNumber(3)
  $0.UsageMetrics ensureUsage() => $_ensure(2);

  @$pb.TagNumber(4)
  $core.String get errorMessage => $_getSZ(3);
  @$pb.TagNumber(4)
  set errorMessage($core.String value) => $_setString(3, value);
  @$pb.TagNumber(4)
  $core.bool hasErrorMessage() => $_has(3);
  @$pb.TagNumber(4)
  void clearErrorMessage() => $_clearField(4);
}

/// ItemStartedEvent announces creation of a new logical content block.
class ItemStartedEvent extends $pb.GeneratedMessage {
  factory ItemStartedEvent({
    Item? item,
  }) {
    final result = ItemStartedEvent._();
    if (item != null) result.item = item;
    return result;
  }

  ItemStartedEvent._();

  factory ItemStartedEvent.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ItemStartedEvent()..mergeFromBuffer(data, registry);
  factory ItemStartedEvent.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ItemStartedEvent()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'ItemStartedEvent',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'conduit.v1'),
      createEmptyInstance: ItemStartedEvent.$_createMessage)
    ..aOM<Item>(1, _omitFieldNames ? '' : 'item',
        subBuilder: Item.$_createMessage)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ItemStartedEvent clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ItemStartedEvent copyWith(void Function(ItemStartedEvent) updates) =>
      super.copyWith((message) => updates(message as ItemStartedEvent))
          as ItemStartedEvent;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated('Use ItemStartedEvent() / ItemStartedEvent.new instead')
  static ItemStartedEvent create() => ItemStartedEvent._();
  static $pb.GeneratedMessage $_createMessage() => ItemStartedEvent._();
  @$core.override
  ItemStartedEvent createEmptyInstance() => ItemStartedEvent._();
  @$core.pragma('dart2js:noInline')
  static ItemStartedEvent getDefault() =>
      _defaultInstance ??= $pb.GeneratedMessage.$_defaultFor<ItemStartedEvent>(
          ItemStartedEvent.$_createMessage);
  static ItemStartedEvent? _defaultInstance;

  @$pb.TagNumber(1)
  Item get item => $_getN(0);
  @$pb.TagNumber(1)
  set item(Item value) => $_setField(1, value);
  @$pb.TagNumber(1)
  $core.bool hasItem() => $_has(0);
  @$pb.TagNumber(1)
  void clearItem() => $_clearField(1);
  @$pb.TagNumber(1)
  Item ensureItem() => $_ensure(0);
}

/// ItemDeltaEvent carries an incremental (often micro-batched) update to an active item.
class ItemDeltaEvent extends $pb.GeneratedMessage {
  factory ItemDeltaEvent({
    $core.String? itemId,
    ItemKind? kind,
    $core.String? textDelta,
    $core.String? terminalChunk,
    $core.int? chunkIndex,
    $core.bool? isBatched,
  }) {
    final result = ItemDeltaEvent._();
    if (itemId != null) result.itemId = itemId;
    if (kind != null) result.kind = kind;
    if (textDelta != null) result.textDelta = textDelta;
    if (terminalChunk != null) result.terminalChunk = terminalChunk;
    if (chunkIndex != null) result.chunkIndex = chunkIndex;
    if (isBatched != null) result.isBatched = isBatched;
    return result;
  }

  ItemDeltaEvent._();

  factory ItemDeltaEvent.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ItemDeltaEvent()..mergeFromBuffer(data, registry);
  factory ItemDeltaEvent.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ItemDeltaEvent()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'ItemDeltaEvent',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'conduit.v1'),
      createEmptyInstance: ItemDeltaEvent.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'itemId')
    ..aE<ItemKind>(2, _omitFieldNames ? '' : 'kind',
        enumValues: ItemKind.values)
    ..aOS(3, _omitFieldNames ? '' : 'textDelta')
    ..aOS(4, _omitFieldNames ? '' : 'terminalChunk')
    ..aI(5, _omitFieldNames ? '' : 'chunkIndex', fieldType: $pb.PbFieldType.OU3)
    ..aOB(6, _omitFieldNames ? '' : 'isBatched')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ItemDeltaEvent clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ItemDeltaEvent copyWith(void Function(ItemDeltaEvent) updates) =>
      super.copyWith((message) => updates(message as ItemDeltaEvent))
          as ItemDeltaEvent;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated('Use ItemDeltaEvent() / ItemDeltaEvent.new instead')
  static ItemDeltaEvent create() => ItemDeltaEvent._();
  static $pb.GeneratedMessage $_createMessage() => ItemDeltaEvent._();
  @$core.override
  ItemDeltaEvent createEmptyInstance() => ItemDeltaEvent._();
  @$core.pragma('dart2js:noInline')
  static ItemDeltaEvent getDefault() =>
      _defaultInstance ??= $pb.GeneratedMessage.$_defaultFor<ItemDeltaEvent>(
          ItemDeltaEvent.$_createMessage);
  static ItemDeltaEvent? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get itemId => $_getSZ(0);
  @$pb.TagNumber(1)
  set itemId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasItemId() => $_has(0);
  @$pb.TagNumber(1)
  void clearItemId() => $_clearField(1);

  @$pb.TagNumber(2)
  ItemKind get kind => $_getN(1);
  @$pb.TagNumber(2)
  set kind(ItemKind value) => $_setField(2, value);
  @$pb.TagNumber(2)
  $core.bool hasKind() => $_has(1);
  @$pb.TagNumber(2)
  void clearKind() => $_clearField(2);

  @$pb.TagNumber(3)
  $core.String get textDelta => $_getSZ(2);
  @$pb.TagNumber(3)
  set textDelta($core.String value) => $_setString(2, value);
  @$pb.TagNumber(3)
  $core.bool hasTextDelta() => $_has(2);
  @$pb.TagNumber(3)
  void clearTextDelta() => $_clearField(3);

  @$pb.TagNumber(4)
  $core.String get terminalChunk => $_getSZ(3);
  @$pb.TagNumber(4)
  set terminalChunk($core.String value) => $_setString(3, value);
  @$pb.TagNumber(4)
  $core.bool hasTerminalChunk() => $_has(3);
  @$pb.TagNumber(4)
  void clearTerminalChunk() => $_clearField(4);

  @$pb.TagNumber(5)
  $core.int get chunkIndex => $_getIZ(4);
  @$pb.TagNumber(5)
  set chunkIndex($core.int value) => $_setUnsignedInt32(4, value);
  @$pb.TagNumber(5)
  $core.bool hasChunkIndex() => $_has(4);
  @$pb.TagNumber(5)
  void clearChunkIndex() => $_clearField(5);

  @$pb.TagNumber(6)
  $core.bool get isBatched => $_getBF(5);
  @$pb.TagNumber(6)
  set isBatched($core.bool value) => $_setBool(5, value);
  @$pb.TagNumber(6)
  $core.bool hasIsBatched() => $_has(5);
  @$pb.TagNumber(6)
  void clearIsBatched() => $_clearField(6);
}

/// ItemCompletedEvent finalizes an active item with its authoritative completed state.
class ItemCompletedEvent extends $pb.GeneratedMessage {
  factory ItemCompletedEvent({
    Item? item,
  }) {
    final result = ItemCompletedEvent._();
    if (item != null) result.item = item;
    return result;
  }

  ItemCompletedEvent._();

  factory ItemCompletedEvent.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ItemCompletedEvent()..mergeFromBuffer(data, registry);
  factory ItemCompletedEvent.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ItemCompletedEvent()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'ItemCompletedEvent',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'conduit.v1'),
      createEmptyInstance: ItemCompletedEvent.$_createMessage)
    ..aOM<Item>(1, _omitFieldNames ? '' : 'item',
        subBuilder: Item.$_createMessage)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ItemCompletedEvent clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ItemCompletedEvent copyWith(void Function(ItemCompletedEvent) updates) =>
      super.copyWith((message) => updates(message as ItemCompletedEvent))
          as ItemCompletedEvent;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated('Use ItemCompletedEvent() / ItemCompletedEvent.new instead')
  static ItemCompletedEvent create() => ItemCompletedEvent._();
  static $pb.GeneratedMessage $_createMessage() => ItemCompletedEvent._();
  @$core.override
  ItemCompletedEvent createEmptyInstance() => ItemCompletedEvent._();
  @$core.pragma('dart2js:noInline')
  static ItemCompletedEvent getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<ItemCompletedEvent>(
          ItemCompletedEvent.$_createMessage);
  static ItemCompletedEvent? _defaultInstance;

  @$pb.TagNumber(1)
  Item get item => $_getN(0);
  @$pb.TagNumber(1)
  set item(Item value) => $_setField(1, value);
  @$pb.TagNumber(1)
  $core.bool hasItem() => $_has(0);
  @$pb.TagNumber(1)
  void clearItem() => $_clearField(1);
  @$pb.TagNumber(1)
  Item ensureItem() => $_ensure(0);
}

/// ApprovalRequestedEvent notifies clients that human confirmation is needed.
class ApprovalRequestedEvent extends $pb.GeneratedMessage {
  factory ApprovalRequestedEvent({
    $1.Approval? approval,
  }) {
    final result = ApprovalRequestedEvent._();
    if (approval != null) result.approval = approval;
    return result;
  }

  ApprovalRequestedEvent._();

  factory ApprovalRequestedEvent.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ApprovalRequestedEvent()..mergeFromBuffer(data, registry);
  factory ApprovalRequestedEvent.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ApprovalRequestedEvent()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'ApprovalRequestedEvent',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'conduit.v1'),
      createEmptyInstance: ApprovalRequestedEvent.$_createMessage)
    ..aOM<$1.Approval>(1, _omitFieldNames ? '' : 'approval',
        subBuilder: $1.Approval.$_createMessage)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ApprovalRequestedEvent clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ApprovalRequestedEvent copyWith(
          void Function(ApprovalRequestedEvent) updates) =>
      super.copyWith((message) => updates(message as ApprovalRequestedEvent))
          as ApprovalRequestedEvent;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use ApprovalRequestedEvent() / ApprovalRequestedEvent.new instead')
  static ApprovalRequestedEvent create() => ApprovalRequestedEvent._();
  static $pb.GeneratedMessage $_createMessage() => ApprovalRequestedEvent._();
  @$core.override
  ApprovalRequestedEvent createEmptyInstance() => ApprovalRequestedEvent._();
  @$core.pragma('dart2js:noInline')
  static ApprovalRequestedEvent getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<ApprovalRequestedEvent>(
          ApprovalRequestedEvent.$_createMessage);
  static ApprovalRequestedEvent? _defaultInstance;

  @$pb.TagNumber(1)
  $1.Approval get approval => $_getN(0);
  @$pb.TagNumber(1)
  set approval($1.Approval value) => $_setField(1, value);
  @$pb.TagNumber(1)
  $core.bool hasApproval() => $_has(0);
  @$pb.TagNumber(1)
  void clearApproval() => $_clearField(1);
  @$pb.TagNumber(1)
  $1.Approval ensureApproval() => $_ensure(0);
}

/// ApprovalResolvedEvent broadcasts the authoritative resolution of an approval to all clients.
class ApprovalResolvedEvent extends $pb.GeneratedMessage {
  factory ApprovalResolvedEvent({
    $1.Approval? approval,
  }) {
    final result = ApprovalResolvedEvent._();
    if (approval != null) result.approval = approval;
    return result;
  }

  ApprovalResolvedEvent._();

  factory ApprovalResolvedEvent.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ApprovalResolvedEvent()..mergeFromBuffer(data, registry);
  factory ApprovalResolvedEvent.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ApprovalResolvedEvent()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'ApprovalResolvedEvent',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'conduit.v1'),
      createEmptyInstance: ApprovalResolvedEvent.$_createMessage)
    ..aOM<$1.Approval>(1, _omitFieldNames ? '' : 'approval',
        subBuilder: $1.Approval.$_createMessage)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ApprovalResolvedEvent clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ApprovalResolvedEvent copyWith(
          void Function(ApprovalResolvedEvent) updates) =>
      super.copyWith((message) => updates(message as ApprovalResolvedEvent))
          as ApprovalResolvedEvent;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use ApprovalResolvedEvent() / ApprovalResolvedEvent.new instead')
  static ApprovalResolvedEvent create() => ApprovalResolvedEvent._();
  static $pb.GeneratedMessage $_createMessage() => ApprovalResolvedEvent._();
  @$core.override
  ApprovalResolvedEvent createEmptyInstance() => ApprovalResolvedEvent._();
  @$core.pragma('dart2js:noInline')
  static ApprovalResolvedEvent getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<ApprovalResolvedEvent>(
          ApprovalResolvedEvent.$_createMessage);
  static ApprovalResolvedEvent? _defaultInstance;

  @$pb.TagNumber(1)
  $1.Approval get approval => $_getN(0);
  @$pb.TagNumber(1)
  set approval($1.Approval value) => $_setField(1, value);
  @$pb.TagNumber(1)
  $core.bool hasApproval() => $_has(0);
  @$pb.TagNumber(1)
  void clearApproval() => $_clearField(1);
  @$pb.TagNumber(1)
  $1.Approval ensureApproval() => $_ensure(0);
}

/// ExtensionEvent preserves rich vendor-specific semantics without breaking generic clients.
class ExtensionEvent extends $pb.GeneratedMessage {
  factory ExtensionEvent({
    $core.String? namespace,
    $core.String? eventName,
    $core.String? payloadJson,
    $core.String? fallbackMarkdown,
  }) {
    final result = ExtensionEvent._();
    if (namespace != null) result.namespace = namespace;
    if (eventName != null) result.eventName = eventName;
    if (payloadJson != null) result.payloadJson = payloadJson;
    if (fallbackMarkdown != null) result.fallbackMarkdown = fallbackMarkdown;
    return result;
  }

  ExtensionEvent._();

  factory ExtensionEvent.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ExtensionEvent()..mergeFromBuffer(data, registry);
  factory ExtensionEvent.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ExtensionEvent()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'ExtensionEvent',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'conduit.v1'),
      createEmptyInstance: ExtensionEvent.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'namespace')
    ..aOS(2, _omitFieldNames ? '' : 'eventName')
    ..aOS(3, _omitFieldNames ? '' : 'payloadJson')
    ..aOS(4, _omitFieldNames ? '' : 'fallbackMarkdown')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ExtensionEvent clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ExtensionEvent copyWith(void Function(ExtensionEvent) updates) =>
      super.copyWith((message) => updates(message as ExtensionEvent))
          as ExtensionEvent;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated('Use ExtensionEvent() / ExtensionEvent.new instead')
  static ExtensionEvent create() => ExtensionEvent._();
  static $pb.GeneratedMessage $_createMessage() => ExtensionEvent._();
  @$core.override
  ExtensionEvent createEmptyInstance() => ExtensionEvent._();
  @$core.pragma('dart2js:noInline')
  static ExtensionEvent getDefault() =>
      _defaultInstance ??= $pb.GeneratedMessage.$_defaultFor<ExtensionEvent>(
          ExtensionEvent.$_createMessage);
  static ExtensionEvent? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get namespace => $_getSZ(0);
  @$pb.TagNumber(1)
  set namespace($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasNamespace() => $_has(0);
  @$pb.TagNumber(1)
  void clearNamespace() => $_clearField(1);

  @$pb.TagNumber(2)
  $core.String get eventName => $_getSZ(1);
  @$pb.TagNumber(2)
  set eventName($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasEventName() => $_has(1);
  @$pb.TagNumber(2)
  void clearEventName() => $_clearField(2);

  @$pb.TagNumber(3)
  $core.String get payloadJson => $_getSZ(2);
  @$pb.TagNumber(3)
  set payloadJson($core.String value) => $_setString(2, value);
  @$pb.TagNumber(3)
  $core.bool hasPayloadJson() => $_has(2);
  @$pb.TagNumber(3)
  void clearPayloadJson() => $_clearField(3);

  @$pb.TagNumber(4)
  $core.String get fallbackMarkdown => $_getSZ(3);
  @$pb.TagNumber(4)
  set fallbackMarkdown($core.String value) => $_setString(3, value);
  @$pb.TagNumber(4)
  $core.bool hasFallbackMarkdown() => $_has(3);
  @$pb.TagNumber(4)
  void clearFallbackMarkdown() => $_clearField(4);
}

/// SessionControlsChangedEvent broadcasts authoritative model, setting, or control-catalog
/// revision changes on a session across connected clients.
class SessionControlsChangedEvent extends $pb.GeneratedMessage {
  factory SessionControlsChangedEvent({
    $0.Session? session,
    $2.ModelSelection? activeModel,
    $core.Iterable<$2.SettingValue>? activeSettings,
    $core.String? controlRevision,
  }) {
    final result = SessionControlsChangedEvent._();
    if (session != null) result.session = session;
    if (activeModel != null) result.activeModel = activeModel;
    if (activeSettings != null) result.activeSettings.addAll(activeSettings);
    if (controlRevision != null) result.controlRevision = controlRevision;
    return result;
  }

  SessionControlsChangedEvent._();

  factory SessionControlsChangedEvent.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      SessionControlsChangedEvent()..mergeFromBuffer(data, registry);
  factory SessionControlsChangedEvent.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      SessionControlsChangedEvent()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'SessionControlsChangedEvent',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'conduit.v1'),
      createEmptyInstance: SessionControlsChangedEvent.$_createMessage)
    ..aOM<$0.Session>(1, _omitFieldNames ? '' : 'session',
        subBuilder: $0.Session.$_createMessage)
    ..aOM<$2.ModelSelection>(2, _omitFieldNames ? '' : 'activeModel',
        subBuilder: $2.ModelSelection.$_createMessage)
    ..pPM<$2.SettingValue>(3, _omitFieldNames ? '' : 'activeSettings',
        subBuilder: $2.SettingValue.$_createMessage)
    ..aOS(4, _omitFieldNames ? '' : 'controlRevision')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  SessionControlsChangedEvent clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  SessionControlsChangedEvent copyWith(
          void Function(SessionControlsChangedEvent) updates) =>
      super.copyWith(
              (message) => updates(message as SessionControlsChangedEvent))
          as SessionControlsChangedEvent;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use SessionControlsChangedEvent() / SessionControlsChangedEvent.new instead')
  static SessionControlsChangedEvent create() =>
      SessionControlsChangedEvent._();
  static $pb.GeneratedMessage $_createMessage() =>
      SessionControlsChangedEvent._();
  @$core.override
  SessionControlsChangedEvent createEmptyInstance() =>
      SessionControlsChangedEvent._();
  @$core.pragma('dart2js:noInline')
  static SessionControlsChangedEvent getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<SessionControlsChangedEvent>(
          SessionControlsChangedEvent.$_createMessage);
  static SessionControlsChangedEvent? _defaultInstance;

  @$pb.TagNumber(1)
  $0.Session get session => $_getN(0);
  @$pb.TagNumber(1)
  set session($0.Session value) => $_setField(1, value);
  @$pb.TagNumber(1)
  $core.bool hasSession() => $_has(0);
  @$pb.TagNumber(1)
  void clearSession() => $_clearField(1);
  @$pb.TagNumber(1)
  $0.Session ensureSession() => $_ensure(0);

  @$pb.TagNumber(2)
  $2.ModelSelection get activeModel => $_getN(1);
  @$pb.TagNumber(2)
  set activeModel($2.ModelSelection value) => $_setField(2, value);
  @$pb.TagNumber(2)
  $core.bool hasActiveModel() => $_has(1);
  @$pb.TagNumber(2)
  void clearActiveModel() => $_clearField(2);
  @$pb.TagNumber(2)
  $2.ModelSelection ensureActiveModel() => $_ensure(1);

  @$pb.TagNumber(3)
  $pb.PbList<$2.SettingValue> get activeSettings => $_getList(2);

  @$pb.TagNumber(4)
  $core.String get controlRevision => $_getSZ(3);
  @$pb.TagNumber(4)
  set controlRevision($core.String value) => $_setString(3, value);
  @$pb.TagNumber(4)
  $core.bool hasControlRevision() => $_has(3);
  @$pb.TagNumber(4)
  void clearControlRevision() => $_clearField(4);
}

enum SessionEvent_Payload {
  sessionStateChanged,
  turnStarted,
  turnCompleted,
  itemStarted,
  itemDelta,
  itemCompleted,
  approvalRequested,
  approvalResolved,
  extension_18,
  sessionControlsChanged,
  notSet
}

/// SessionEvent is an immutable, strictly ordered append-only log record per session.
class SessionEvent extends $pb.GeneratedMessage {
  factory SessionEvent({
    $core.int? schemaVersion,
    $core.String? sessionId,
    $fixnum.Int64? seq,
    $fixnum.Int64? tsMs,
    $core.String? turnId,
    $core.String? itemId,
    SessionStateChangedEvent? sessionStateChanged,
    TurnStartedEvent? turnStarted,
    TurnCompletedEvent? turnCompleted,
    ItemStartedEvent? itemStarted,
    ItemDeltaEvent? itemDelta,
    ItemCompletedEvent? itemCompleted,
    ApprovalRequestedEvent? approvalRequested,
    ApprovalResolvedEvent? approvalResolved,
    ExtensionEvent? extension_18,
    SessionControlsChangedEvent? sessionControlsChanged,
  }) {
    final result = SessionEvent._();
    if (schemaVersion != null) result.schemaVersion = schemaVersion;
    if (sessionId != null) result.sessionId = sessionId;
    if (seq != null) result.seq = seq;
    if (tsMs != null) result.tsMs = tsMs;
    if (turnId != null) result.turnId = turnId;
    if (itemId != null) result.itemId = itemId;
    if (sessionStateChanged != null)
      result.sessionStateChanged = sessionStateChanged;
    if (turnStarted != null) result.turnStarted = turnStarted;
    if (turnCompleted != null) result.turnCompleted = turnCompleted;
    if (itemStarted != null) result.itemStarted = itemStarted;
    if (itemDelta != null) result.itemDelta = itemDelta;
    if (itemCompleted != null) result.itemCompleted = itemCompleted;
    if (approvalRequested != null) result.approvalRequested = approvalRequested;
    if (approvalResolved != null) result.approvalResolved = approvalResolved;
    if (extension_18 != null) result.extension_18 = extension_18;
    if (sessionControlsChanged != null)
      result.sessionControlsChanged = sessionControlsChanged;
    return result;
  }

  SessionEvent._();

  factory SessionEvent.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      SessionEvent()..mergeFromBuffer(data, registry);
  factory SessionEvent.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      SessionEvent()..mergeFromJson(json, registry);

  static const $core.Map<$core.int, SessionEvent_Payload>
      _SessionEvent_PayloadByTag = {
    10: SessionEvent_Payload.sessionStateChanged,
    11: SessionEvent_Payload.turnStarted,
    12: SessionEvent_Payload.turnCompleted,
    13: SessionEvent_Payload.itemStarted,
    14: SessionEvent_Payload.itemDelta,
    15: SessionEvent_Payload.itemCompleted,
    16: SessionEvent_Payload.approvalRequested,
    17: SessionEvent_Payload.approvalResolved,
    18: SessionEvent_Payload.extension_18,
    19: SessionEvent_Payload.sessionControlsChanged,
    0: SessionEvent_Payload.notSet
  };
  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'SessionEvent',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'conduit.v1'),
      createEmptyInstance: SessionEvent.$_createMessage)
    ..oo(0, [10, 11, 12, 13, 14, 15, 16, 17, 18, 19])
    ..aI(1, _omitFieldNames ? '' : 'schemaVersion',
        fieldType: $pb.PbFieldType.OU3)
    ..aOS(2, _omitFieldNames ? '' : 'sessionId')
    ..a<$fixnum.Int64>(3, _omitFieldNames ? '' : 'seq', $pb.PbFieldType.OU6,
        defaultOrMaker: $fixnum.Int64.ZERO)
    ..aInt64(4, _omitFieldNames ? '' : 'tsMs')
    ..aOS(5, _omitFieldNames ? '' : 'turnId')
    ..aOS(6, _omitFieldNames ? '' : 'itemId')
    ..aOM<SessionStateChangedEvent>(
        10, _omitFieldNames ? '' : 'sessionStateChanged',
        subBuilder: SessionStateChangedEvent.$_createMessage)
    ..aOM<TurnStartedEvent>(11, _omitFieldNames ? '' : 'turnStarted',
        subBuilder: TurnStartedEvent.$_createMessage)
    ..aOM<TurnCompletedEvent>(12, _omitFieldNames ? '' : 'turnCompleted',
        subBuilder: TurnCompletedEvent.$_createMessage)
    ..aOM<ItemStartedEvent>(13, _omitFieldNames ? '' : 'itemStarted',
        subBuilder: ItemStartedEvent.$_createMessage)
    ..aOM<ItemDeltaEvent>(14, _omitFieldNames ? '' : 'itemDelta',
        subBuilder: ItemDeltaEvent.$_createMessage)
    ..aOM<ItemCompletedEvent>(15, _omitFieldNames ? '' : 'itemCompleted',
        subBuilder: ItemCompletedEvent.$_createMessage)
    ..aOM<ApprovalRequestedEvent>(
        16, _omitFieldNames ? '' : 'approvalRequested',
        subBuilder: ApprovalRequestedEvent.$_createMessage)
    ..aOM<ApprovalResolvedEvent>(17, _omitFieldNames ? '' : 'approvalResolved',
        subBuilder: ApprovalResolvedEvent.$_createMessage)
    ..aOM<ExtensionEvent>(18, _omitFieldNames ? '' : 'extension',
        subBuilder: ExtensionEvent.$_createMessage)
    ..aOM<SessionControlsChangedEvent>(
        19, _omitFieldNames ? '' : 'sessionControlsChanged',
        subBuilder: SessionControlsChangedEvent.$_createMessage)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  SessionEvent clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  SessionEvent copyWith(void Function(SessionEvent) updates) =>
      super.copyWith((message) => updates(message as SessionEvent))
          as SessionEvent;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated('Use SessionEvent() / SessionEvent.new instead')
  static SessionEvent create() => SessionEvent._();
  static $pb.GeneratedMessage $_createMessage() => SessionEvent._();
  @$core.override
  SessionEvent createEmptyInstance() => SessionEvent._();
  @$core.pragma('dart2js:noInline')
  static SessionEvent getDefault() =>
      _defaultInstance ??= $pb.GeneratedMessage.$_defaultFor<SessionEvent>(
          SessionEvent.$_createMessage);
  static SessionEvent? _defaultInstance;

  @$pb.TagNumber(10)
  @$pb.TagNumber(11)
  @$pb.TagNumber(12)
  @$pb.TagNumber(13)
  @$pb.TagNumber(14)
  @$pb.TagNumber(15)
  @$pb.TagNumber(16)
  @$pb.TagNumber(17)
  @$pb.TagNumber(18)
  @$pb.TagNumber(19)
  SessionEvent_Payload whichPayload() =>
      _SessionEvent_PayloadByTag[$_whichOneof(0)]!;
  @$pb.TagNumber(10)
  @$pb.TagNumber(11)
  @$pb.TagNumber(12)
  @$pb.TagNumber(13)
  @$pb.TagNumber(14)
  @$pb.TagNumber(15)
  @$pb.TagNumber(16)
  @$pb.TagNumber(17)
  @$pb.TagNumber(18)
  @$pb.TagNumber(19)
  void clearPayload() => $_clearField($_whichOneof(0));

  @$pb.TagNumber(1)
  $core.int get schemaVersion => $_getIZ(0);
  @$pb.TagNumber(1)
  set schemaVersion($core.int value) => $_setUnsignedInt32(0, value);
  @$pb.TagNumber(1)
  $core.bool hasSchemaVersion() => $_has(0);
  @$pb.TagNumber(1)
  void clearSchemaVersion() => $_clearField(1);

  @$pb.TagNumber(2)
  $core.String get sessionId => $_getSZ(1);
  @$pb.TagNumber(2)
  set sessionId($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasSessionId() => $_has(1);
  @$pb.TagNumber(2)
  void clearSessionId() => $_clearField(2);

  @$pb.TagNumber(3)
  $fixnum.Int64 get seq => $_getI64(2);
  @$pb.TagNumber(3)
  set seq($fixnum.Int64 value) => $_setInt64(2, value);
  @$pb.TagNumber(3)
  $core.bool hasSeq() => $_has(2);
  @$pb.TagNumber(3)
  void clearSeq() => $_clearField(3);

  @$pb.TagNumber(4)
  $fixnum.Int64 get tsMs => $_getI64(3);
  @$pb.TagNumber(4)
  set tsMs($fixnum.Int64 value) => $_setInt64(3, value);
  @$pb.TagNumber(4)
  $core.bool hasTsMs() => $_has(3);
  @$pb.TagNumber(4)
  void clearTsMs() => $_clearField(4);

  @$pb.TagNumber(5)
  $core.String get turnId => $_getSZ(4);
  @$pb.TagNumber(5)
  set turnId($core.String value) => $_setString(4, value);
  @$pb.TagNumber(5)
  $core.bool hasTurnId() => $_has(4);
  @$pb.TagNumber(5)
  void clearTurnId() => $_clearField(5);

  @$pb.TagNumber(6)
  $core.String get itemId => $_getSZ(5);
  @$pb.TagNumber(6)
  set itemId($core.String value) => $_setString(5, value);
  @$pb.TagNumber(6)
  $core.bool hasItemId() => $_has(5);
  @$pb.TagNumber(6)
  void clearItemId() => $_clearField(6);

  @$pb.TagNumber(10)
  SessionStateChangedEvent get sessionStateChanged => $_getN(6);
  @$pb.TagNumber(10)
  set sessionStateChanged(SessionStateChangedEvent value) =>
      $_setField(10, value);
  @$pb.TagNumber(10)
  $core.bool hasSessionStateChanged() => $_has(6);
  @$pb.TagNumber(10)
  void clearSessionStateChanged() => $_clearField(10);
  @$pb.TagNumber(10)
  SessionStateChangedEvent ensureSessionStateChanged() => $_ensure(6);

  @$pb.TagNumber(11)
  TurnStartedEvent get turnStarted => $_getN(7);
  @$pb.TagNumber(11)
  set turnStarted(TurnStartedEvent value) => $_setField(11, value);
  @$pb.TagNumber(11)
  $core.bool hasTurnStarted() => $_has(7);
  @$pb.TagNumber(11)
  void clearTurnStarted() => $_clearField(11);
  @$pb.TagNumber(11)
  TurnStartedEvent ensureTurnStarted() => $_ensure(7);

  @$pb.TagNumber(12)
  TurnCompletedEvent get turnCompleted => $_getN(8);
  @$pb.TagNumber(12)
  set turnCompleted(TurnCompletedEvent value) => $_setField(12, value);
  @$pb.TagNumber(12)
  $core.bool hasTurnCompleted() => $_has(8);
  @$pb.TagNumber(12)
  void clearTurnCompleted() => $_clearField(12);
  @$pb.TagNumber(12)
  TurnCompletedEvent ensureTurnCompleted() => $_ensure(8);

  @$pb.TagNumber(13)
  ItemStartedEvent get itemStarted => $_getN(9);
  @$pb.TagNumber(13)
  set itemStarted(ItemStartedEvent value) => $_setField(13, value);
  @$pb.TagNumber(13)
  $core.bool hasItemStarted() => $_has(9);
  @$pb.TagNumber(13)
  void clearItemStarted() => $_clearField(13);
  @$pb.TagNumber(13)
  ItemStartedEvent ensureItemStarted() => $_ensure(9);

  @$pb.TagNumber(14)
  ItemDeltaEvent get itemDelta => $_getN(10);
  @$pb.TagNumber(14)
  set itemDelta(ItemDeltaEvent value) => $_setField(14, value);
  @$pb.TagNumber(14)
  $core.bool hasItemDelta() => $_has(10);
  @$pb.TagNumber(14)
  void clearItemDelta() => $_clearField(14);
  @$pb.TagNumber(14)
  ItemDeltaEvent ensureItemDelta() => $_ensure(10);

  @$pb.TagNumber(15)
  ItemCompletedEvent get itemCompleted => $_getN(11);
  @$pb.TagNumber(15)
  set itemCompleted(ItemCompletedEvent value) => $_setField(15, value);
  @$pb.TagNumber(15)
  $core.bool hasItemCompleted() => $_has(11);
  @$pb.TagNumber(15)
  void clearItemCompleted() => $_clearField(15);
  @$pb.TagNumber(15)
  ItemCompletedEvent ensureItemCompleted() => $_ensure(11);

  @$pb.TagNumber(16)
  ApprovalRequestedEvent get approvalRequested => $_getN(12);
  @$pb.TagNumber(16)
  set approvalRequested(ApprovalRequestedEvent value) => $_setField(16, value);
  @$pb.TagNumber(16)
  $core.bool hasApprovalRequested() => $_has(12);
  @$pb.TagNumber(16)
  void clearApprovalRequested() => $_clearField(16);
  @$pb.TagNumber(16)
  ApprovalRequestedEvent ensureApprovalRequested() => $_ensure(12);

  @$pb.TagNumber(17)
  ApprovalResolvedEvent get approvalResolved => $_getN(13);
  @$pb.TagNumber(17)
  set approvalResolved(ApprovalResolvedEvent value) => $_setField(17, value);
  @$pb.TagNumber(17)
  $core.bool hasApprovalResolved() => $_has(13);
  @$pb.TagNumber(17)
  void clearApprovalResolved() => $_clearField(17);
  @$pb.TagNumber(17)
  ApprovalResolvedEvent ensureApprovalResolved() => $_ensure(13);

  @$pb.TagNumber(18)
  ExtensionEvent get extension_18 => $_getN(14);
  @$pb.TagNumber(18)
  set extension_18(ExtensionEvent value) => $_setField(18, value);
  @$pb.TagNumber(18)
  $core.bool hasExtension_18() => $_has(14);
  @$pb.TagNumber(18)
  void clearExtension_18() => $_clearField(18);
  @$pb.TagNumber(18)
  ExtensionEvent ensureExtension_18() => $_ensure(14);

  @$pb.TagNumber(19)
  SessionControlsChangedEvent get sessionControlsChanged => $_getN(15);
  @$pb.TagNumber(19)
  set sessionControlsChanged(SessionControlsChangedEvent value) =>
      $_setField(19, value);
  @$pb.TagNumber(19)
  $core.bool hasSessionControlsChanged() => $_has(15);
  @$pb.TagNumber(19)
  void clearSessionControlsChanged() => $_clearField(19);
  @$pb.TagNumber(19)
  SessionControlsChangedEvent ensureSessionControlsChanged() => $_ensure(15);
}

/// SessionSnapshot folds historical deltas up to snapshot_seq into compacted items for fast resume.
class SessionSnapshot extends $pb.GeneratedMessage {
  factory SessionSnapshot({
    $0.Session? session,
    $fixnum.Int64? snapshotSeq,
    $core.Iterable<Item>? items,
    $core.Iterable<$1.Approval>? pendingApprovals,
    $fixnum.Int64? generatedAtMs,
  }) {
    final result = SessionSnapshot._();
    if (session != null) result.session = session;
    if (snapshotSeq != null) result.snapshotSeq = snapshotSeq;
    if (items != null) result.items.addAll(items);
    if (pendingApprovals != null)
      result.pendingApprovals.addAll(pendingApprovals);
    if (generatedAtMs != null) result.generatedAtMs = generatedAtMs;
    return result;
  }

  SessionSnapshot._();

  factory SessionSnapshot.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      SessionSnapshot()..mergeFromBuffer(data, registry);
  factory SessionSnapshot.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      SessionSnapshot()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'SessionSnapshot',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'conduit.v1'),
      createEmptyInstance: SessionSnapshot.$_createMessage)
    ..aOM<$0.Session>(1, _omitFieldNames ? '' : 'session',
        subBuilder: $0.Session.$_createMessage)
    ..a<$fixnum.Int64>(
        2, _omitFieldNames ? '' : 'snapshotSeq', $pb.PbFieldType.OU6,
        defaultOrMaker: $fixnum.Int64.ZERO)
    ..pPM<Item>(3, _omitFieldNames ? '' : 'items',
        subBuilder: Item.$_createMessage)
    ..pPM<$1.Approval>(4, _omitFieldNames ? '' : 'pendingApprovals',
        subBuilder: $1.Approval.$_createMessage)
    ..aInt64(5, _omitFieldNames ? '' : 'generatedAtMs')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  SessionSnapshot clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  SessionSnapshot copyWith(void Function(SessionSnapshot) updates) =>
      super.copyWith((message) => updates(message as SessionSnapshot))
          as SessionSnapshot;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated('Use SessionSnapshot() / SessionSnapshot.new instead')
  static SessionSnapshot create() => SessionSnapshot._();
  static $pb.GeneratedMessage $_createMessage() => SessionSnapshot._();
  @$core.override
  SessionSnapshot createEmptyInstance() => SessionSnapshot._();
  @$core.pragma('dart2js:noInline')
  static SessionSnapshot getDefault() =>
      _defaultInstance ??= $pb.GeneratedMessage.$_defaultFor<SessionSnapshot>(
          SessionSnapshot.$_createMessage);
  static SessionSnapshot? _defaultInstance;

  @$pb.TagNumber(1)
  $0.Session get session => $_getN(0);
  @$pb.TagNumber(1)
  set session($0.Session value) => $_setField(1, value);
  @$pb.TagNumber(1)
  $core.bool hasSession() => $_has(0);
  @$pb.TagNumber(1)
  void clearSession() => $_clearField(1);
  @$pb.TagNumber(1)
  $0.Session ensureSession() => $_ensure(0);

  @$pb.TagNumber(2)
  $fixnum.Int64 get snapshotSeq => $_getI64(1);
  @$pb.TagNumber(2)
  set snapshotSeq($fixnum.Int64 value) => $_setInt64(1, value);
  @$pb.TagNumber(2)
  $core.bool hasSnapshotSeq() => $_has(1);
  @$pb.TagNumber(2)
  void clearSnapshotSeq() => $_clearField(2);

  @$pb.TagNumber(3)
  $pb.PbList<Item> get items => $_getList(2);

  @$pb.TagNumber(4)
  $pb.PbList<$1.Approval> get pendingApprovals => $_getList(3);

  @$pb.TagNumber(5)
  $fixnum.Int64 get generatedAtMs => $_getI64(4);
  @$pb.TagNumber(5)
  set generatedAtMs($fixnum.Int64 value) => $_setInt64(4, value);
  @$pb.TagNumber(5)
  $core.bool hasGeneratedAtMs() => $_has(4);
  @$pb.TagNumber(5)
  void clearGeneratedAtMs() => $_clearField(5);
}

const $core.bool _omitFieldNames =
    $core.bool.fromEnvironment('protobuf.omit_field_names');
const $core.bool _omitMessageNames =
    $core.bool.fromEnvironment('protobuf.omit_message_names');
