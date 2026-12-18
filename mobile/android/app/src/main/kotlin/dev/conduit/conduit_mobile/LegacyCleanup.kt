package dev.conduit.conduit_mobile

import android.app.NotificationManager
import android.app.job.JobScheduler
import android.content.Context
import android.os.Build

object LegacyCleanup {
    private fun cleanFiles(context: Context) {
        val now = System.currentTimeMillis()
        for (root in listOf(context.codeCacheDir, context.cacheDir)) {
            root.canonicalFile.listFiles()?.forEach {
                if (TransferFilePolicy.legacy.matches(it.name) && it == it.canonicalFile && it.isFile) it.delete()
            }
        }
        for (shared in listOf(false, true)) {
            val root = TransferFilePolicy.root(context, if (shared) "conduit_shared" else "conduit_downloads")
            val cutoff = now - (if (shared) 24 else 1) * 3600000L
            root.listFiles()?.forEach { dir ->
                if (dir != dir.canonicalFile) return@forEach
                if (!shared && dir.isFile && dir.name.endsWith(".part") && dir.lastModified() < cutoff) {
                    dir.delete()
                } else if (dir.isDirectory) {
                    dir.listFiles()?.forEach { file ->
                        if ((shared || (file.name.startsWith(".") && file.name.endsWith(".part"))) &&
                            file == file.canonicalFile && file.isFile && file.lastModified() < cutoff) file.delete()
                    }
                    if (shared && dir.lastModified() < cutoff) dir.delete()
                }
            }
        }
    }

    fun run(context: Context) {
        FileTransferChannel.executor.execute { runCatching { cleanFiles(context) } }
        // Independent operations so a failure cannot block startup or other cleanup.
        runCatching {
            (context.getSystemService(Context.JOB_SCHEDULER_SERVICE) as JobScheduler).cancel(42010)
        }
        runCatching {
            val name = "conduit_widget_prefs"
            if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.N) {
                context.deleteSharedPreferences(name)
            } else {
                context.getSharedPreferences(name, Context.MODE_PRIVATE).edit().clear().apply()
            }
        }
        if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.O) {
            runCatching {
                val manager = context.getSystemService(Context.NOTIFICATION_SERVICE) as NotificationManager
                manager.deleteNotificationChannel("conduit_keepalive")
                manager.deleteNotificationChannel("conduit_tasks")
            }
        }
    }
}
