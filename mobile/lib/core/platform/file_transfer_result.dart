class FileSaveResult {
  const FileSaveResult({
    required this.ok,
    this.cancelled = false,
    this.alreadySaved = false,
    this.appSpecific = false,
    this.displayPath = '',
    this.uri = '',
    this.errorCode = '',
    this.errorMessage = '',
  });
  final bool ok, cancelled, alreadySaved, appSpecific;
  final String displayPath, uri, errorCode, errorMessage;
}

class FileShareResult {
  const FileShareResult({
    required this.ok,
    this.chooserLaunched = false,
    this.errorCode = '',
    this.errorMessage = '',
  });
  final bool ok, chooserLaunched;
  final String errorCode, errorMessage;
}
