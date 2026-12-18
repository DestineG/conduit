package dev.conduit.conduit_mobile

import android.content.ActivityNotFoundException
import android.content.ClipData
import android.content.Context
import android.content.Intent
import android.net.Uri
import androidx.core.content.FileProvider
import java.io.File
import java.io.IOException
import java.util.UUID

internal class ActivityGone : IllegalStateException("ACTIVITY_GONE")

internal object SystemShare {
    fun stage(context: Context, source: File, name: String): Uri {
        val target = if (source.parentFile == context.codeCacheDir.canonicalFile) {
            val dir = File(TransferFilePolicy.root(context, "conduit_shared"), UUID.randomUUID().toString())
            if (!dir.mkdir()) throw IOException()
            val part = File(dir, ".share.part")
            val file = File(dir, name)
            try {
                DownloadPublisher.copy(source, part.outputStream())
                if (!part.renameTo(file)) throw IOException()
                file
            } finally {
                part.delete()
            }
        } else source
        return FileProvider.getUriForFile(context, "${context.packageName}.fileprovider", target)
    }

    fun launch(activity: MainActivity, uri: Uri, name: String, mime: String) {
        if (!activity.canShare) throw ActivityGone()
        fun send(contentType: String) {
            val share = Intent(Intent.ACTION_SEND).apply {
                type = contentType
                putExtra(Intent.EXTRA_STREAM, uri)
                putExtra(Intent.EXTRA_SUBJECT, name)
                putExtra(Intent.EXTRA_TITLE, name)
                clipData = ClipData.newRawUri(name, uri)
                addFlags(Intent.FLAG_GRANT_READ_URI_PERMISSION)
            }
            val chooser = Intent.createChooser(share, name).apply {
                clipData = ClipData.newRawUri(name, uri)
                addFlags(Intent.FLAG_GRANT_READ_URI_PERMISSION)
            }
            activity.startActivity(chooser)
        }
        try {
            send(mime)
        } catch (e: ActivityNotFoundException) {
            if (mime == "*/*") throw e
            send("*/*")
        }
    }
}
