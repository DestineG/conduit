package dev.conduit.conduit_mobile

import android.content.ContentUris
import android.content.ContentValues
import android.content.Context
import android.os.Build
import android.os.Environment
import android.provider.MediaStore
import android.provider.MediaStore.MediaColumns.*
import androidx.annotation.RequiresApi
import java.io.File
import java.io.IOException
import java.io.InputStream
import java.io.OutputStream

internal class DownloadPublisher(private val context: Context) {
    private val resolver = context.contentResolver
    private val relative = Environment.DIRECTORY_DOWNLOADS + "/Conduit/"

    // All instances target the same Conduit directory.
    companion object {
        private val directoryLock = Any()

        fun copy(source: File, output: OutputStream) {
            val expected = source.length()
            output.buffered().use { out ->
                source.inputStream().buffered().use {
                    if (it.copyTo(out) != expected) throw IOException()
                }
            }
        }
    }

    fun save(source: File, name: String, mime: String) = synchronized(directoryLock) {
        if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.Q) publish(source, name, mime)
        else appDownload(source, name)
    }

    private fun success(path: String, uri: String, existing: Boolean, privateDir: Boolean = false) =
        mapOf("ok" to true, "cancelled" to false, "already_saved" to existing,
            "display_path" to path, "uri" to uri, "app_specific" to privateDir)

    private fun identical(source: File, open: () -> InputStream?): Boolean {
        return try {
            val stream = open() ?: return false
            stream.buffered().use { other ->
                source.inputStream().buffered().use { input ->
                    val a = ByteArray(65536)
                    val b = ByteArray(a.size)
                    var n = input.read(a)
                    while (n != -1) {
                        var count = 0
                        while (count < n) {
                            val read = other.read(b, count, n - count)
                            if (read <= 0) return false
                            count += read
                        }
                        for (i in 0 until n) if (a[i] != b[i]) return false
                        n = input.read(a)
                    }
                    other.read() == -1
                }
            }
        } catch (_: IOException) { false } catch (_: SecurityException) { false }
    }

    private fun matches(name: String, candidate: String): Boolean {
        val stem = File(name).nameWithoutExtension
        return name == candidate || Regex(Regex.escape(stem) + """ \([0-9]+\)""" +
            Regex.escape(name.removePrefix(stem))).matches(candidate)
    }

    @RequiresApi(29)
    private fun publish(source: File, name: String, mime: String): Map<String, Any> {
        val collection = MediaStore.Downloads.getContentUri(MediaStore.VOLUME_EXTERNAL_PRIMARY)
        val stem = File(name).nameWithoutExtension
        val pattern = "$stem (%)" + name.removePrefix(stem)
        val where = "$IS_PENDING = 0 AND $RELATIVE_PATH IN (?, ?) AND $SIZE = ? AND " +
            "($DISPLAY_NAME = ? OR $DISPLAY_NAME LIKE ?)"
        val args = arrayOf(relative, relative.trimEnd('/'), source.length().toString(), name, pattern)
        resolver.query(collection, arrayOf(MediaStore.Downloads._ID, DISPLAY_NAME, RELATIVE_PATH),
            where, args, "$DATE_ADDED DESC, ${MediaStore.Downloads._ID} DESC")?.use { cursor ->
            var checked = 0
            while (checked < 50 && cursor.moveToNext()) {
                val actual = cursor.getString(1) ?: continue
                if (!matches(name, actual)) continue
                checked++
                val uri = ContentUris.withAppendedId(collection, cursor.getLong(0))
                if (identical(source) { resolver.openInputStream(uri) }) {
                    val path = (cursor.getString(2) ?: relative).trimEnd('/') + "/" + actual
                    return success(path, uri.toString(), true)
                }
            }
        }
        val values = ContentValues().apply {
            put(DISPLAY_NAME, name)
            put(MIME_TYPE, mime)
            put(RELATIVE_PATH, relative)
            put(IS_PENDING, 1)
        }
        val uri = resolver.insert(collection, values) ?: throw IOException()
        try {
            copy(source, resolver.openOutputStream(uri) ?: throw IOException())
            val done = ContentValues().apply { put(IS_PENDING, 0) }
            if (resolver.update(uri, done, null, null) != 1) throw IOException()
        } catch (e: Exception) {
            resolver.delete(uri, null, null)
            throw e
        }
        // The published file belongs to the user even if its display path is unavailable.
        val path = try {
            resolver.query(uri, arrayOf(RELATIVE_PATH, DISPLAY_NAME), null, null, null)?.use {
                if (!it.moveToFirst()) return@use null
                (it.getString(0) ?: relative).trimEnd('/') + "/" + (it.getString(1) ?: name)
            }
        } catch (_: Exception) { null }
        return success(path ?: "$relative$name", uri.toString(), false)
    }

    private fun appDownload(source: File, name: String): Map<String, Any> {
        val root = context.getExternalFilesDir(Environment.DIRECTORY_DOWNLOADS) ?: throw IOException()
        val dir = File(root, "Conduit")
        if (!dir.mkdirs() && !dir.isDirectory) throw IOException()
        val prefix = "Android/data/${context.packageName}/files/$relative"
        dir.listFiles()?.filter { it.isFile && it.length() == source.length() && matches(name, it.name) }
            ?.sortedByDescending { it.lastModified() }?.forEach {
                if (identical(source) { it.inputStream() }) {
                    return success(prefix + it.name, it.toURI().toString(), true, true)
                }
            }
        val stem = File(name).nameWithoutExtension
        var target = File(dir, name)
        var index = 1
        while (target.exists()) target = File(dir, "$stem (${index++})" + name.removePrefix(stem))
        val part = File.createTempFile("conduit", ".part", dir)
        try {
            copy(source, part.outputStream())
            if (!part.renameTo(target)) throw IOException()
            return success(prefix + target.name, target.toURI().toString(), false, true)
        } finally {
            part.delete()
        }
    }
}
