package dev.conduit.conduit_mobile

import android.app.NotificationManager
import android.app.job.JobScheduler
import android.content.Context
import android.os.Build

object LegacyCleanup {
    fun run(context: Context) {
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
