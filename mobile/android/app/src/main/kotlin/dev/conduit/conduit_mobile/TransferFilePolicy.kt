package dev.conduit.conduit_mobile

import android.content.Context
import java.io.File
import java.io.IOException

internal class InvalidSource : IOException()

internal object TransferFilePolicy {
    val legacy = Regex("^conduit_dl_[0-9]{13}_.+$")
    private val unsafe = Regex("""[/\\:*?"<>|\u0000-\u001F\u202A-\u202E\u2066-\u2069]""")

    fun safeName(raw: String): String {
        val name = raw.substringAfterLast('/').substringAfterLast('\\')
            .replace(unsafe, "_").trim(' ', '.').ifEmpty { "conduit_file" }
        val dot = name.lastIndexOf('.')
        val suffix = if (dot > 0 && name.length - dot <= 32) name.substring(dot) else ""
        var stem = name.dropLast(suffix.length).take(120 - suffix.length)
        if (stem.lastOrNull()?.isHighSurrogate() == true) stem = stem.dropLast(1)
        while (stem.isNotEmpty() && (stem + suffix).toByteArray().size > 180) {
            stem = stem.dropLast(if (stem.last().isLowSurrogate()) 2 else 1)
        }
        return (stem + suffix).trim(' ', '.').ifEmpty { "conduit_file" }
    }

    fun root(context: Context, name: String): File {
        val dir = File(context.cacheDir.canonicalFile, name)
        if (dir.canonicalFile != dir || (!dir.mkdirs() && !dir.isDirectory)) throw IOException()
        return dir
    }

    fun source(context: Context, path: String, size: Long): File {
        val requested = File(path)
        val file = requested.canonicalFile
        if (file != requested.absoluteFile.normalize()) throw InvalidSource()
        val allowed = listOf("conduit_downloads", "conduit_shared").any {
            file.path.startsWith(root(context, it).path + "/")
        } || (file.parentFile == context.codeCacheDir.canonicalFile && legacy.matches(file.name))
        if (!allowed || !file.isFile || !file.canRead() || (size >= 0 && file.length() != size)) {
            throw InvalidSource()
        }
        return file
    }

    fun mime(name: String, raw: String, share: Boolean): String {
        val binary = "application/octet-stream"
        return when (name.substringAfterLast('.', "").lowercase()) {
            "apk" -> "application/vnd.android.package-archive"
            "pdf" -> "application/pdf"
            "png" -> "image/png"
            "jpg", "jpeg" -> "image/jpeg"
            "webp" -> "image/webp"
            "gif" -> "image/gif"
            "zip" -> "application/zip"
            "json" -> if (share) "text/plain" else "application/json"
            "txt" -> "text/plain"
            "html" -> "text/html"
            "csv" -> "text/csv"
            "md", "markdown", "dart", "go", "py", "js", "ts", "yaml", "yml", "toml",
            "sh", "log", "kt", "java", "xml" -> if (share) "text/plain" else binary
            else -> if (share) raw.substringBefore(';').trim().lowercase().ifEmpty { "*/*" } else binary
        }
    }
}
