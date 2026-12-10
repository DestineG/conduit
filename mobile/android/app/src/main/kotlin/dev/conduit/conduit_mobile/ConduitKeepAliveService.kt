package dev.conduit.conduit_mobile

import android.app.NotificationChannel
import android.app.NotificationManager
import android.app.PendingIntent
import android.app.Service
import android.content.Context
import android.content.Intent
import android.content.pm.ServiceInfo
import android.net.Uri
import android.os.Build
import android.os.IBinder
import androidx.core.app.NotificationCompat
import androidx.core.app.ServiceCompat

/**
 * Optional, user-controlled ForegroundService keeping the encrypted LAN
 * WebSocket alive while the screen is locked so task-complete & approval
 * notifications arrive instantaneously. Disabled by default (zero battery cost).
 *
 * Compliant with Android 12+/14+/15:
 * - Uses START_NOT_STICKY and stops safely if restarted with null intent
 * - Guards startForeground in try/catch against ForegroundServiceStartNotAllowedException
 * - Overrides onTimeout (Android 15 6h dataSync limit) to stop cleanly without crash
 */
class ConduitKeepAliveService : Service() {

    override fun onBind(intent: Intent?): IBinder? = null

    override fun onStartCommand(intent: Intent?, flags: Int, startId: Int): Int {
        if (intent == null || intent.action == ACTION_STOP) {
            ServiceCompat.stopForeground(this, ServiceCompat.STOP_FOREGROUND_REMOVE)
            stopSelf()
            return START_NOT_STICKY
        }

        val hostName = intent.getStringExtra(EXTRA_HOST_NAME).orEmpty().ifBlank { "Conduit" }
        ensureChannel()

        val openIntent = Intent(
            Intent.ACTION_VIEW,
            Uri.parse("conduit://open"),
            this,
            MainActivity::class.java
        ).apply {
            this.flags = Intent.FLAG_ACTIVITY_NEW_TASK or
                Intent.FLAG_ACTIVITY_CLEAR_TOP or
                Intent.FLAG_ACTIVITY_SINGLE_TOP
        }
        val pending = PendingIntent.getActivity(
            this,
            NOTIF_ID,
            openIntent,
            PendingIntent.FLAG_UPDATE_CURRENT or PendingIntent.FLAG_IMMUTABLE
        )

        val notification = NotificationCompat.Builder(this, CHANNEL_ID)
            .setSmallIcon(R.mipmap.ic_launcher)
            .setContentTitle("Conduit 后台实时守护中")
            .setContentText("保持与 $hostName 的局域网加密连接")
            .setOngoing(true)
            .setSilent(true)
            .setPriority(NotificationCompat.PRIORITY_LOW)
            .setContentIntent(pending)
            .build()

        try {
            if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.Q) {
                startForeground(
                    NOTIF_ID,
                    notification,
                    ServiceInfo.FOREGROUND_SERVICE_TYPE_DATA_SYNC
                )
            } else {
                startForeground(NOTIF_ID, notification)
            }
        } catch (_: Exception) {
            stopSelf()
            return START_NOT_STICKY
        }
        return START_NOT_STICKY
    }

    override fun onTimeout(startId: Int, fgsType: Int) {
        ServiceCompat.stopForeground(this, ServiceCompat.STOP_FOREGROUND_REMOVE)
        stopSelf()
    }

    private fun ensureChannel() {
        if (Build.VERSION.SDK_INT < Build.VERSION_CODES.O) return
        val mgr = getSystemService(Context.NOTIFICATION_SERVICE) as NotificationManager
        val channel = NotificationChannel(
            CHANNEL_ID,
            "后台实时连接守护",
            NotificationManager.IMPORTANCE_LOW
        ).apply {
            description = "可选：开启后锁屏也能保持局域网加密连接，秒收任务完成与审批通知"
            setShowBadge(false)
            enableVibration(false)
        }
        mgr.createNotificationChannel(channel)
    }

    companion object {
        const val CHANNEL_ID = "conduit_keepalive"
        const val NOTIF_ID = 42001
        const val ACTION_START = "dev.conduit.action.KEEP_ALIVE_START"
        const val ACTION_STOP = "dev.conduit.action.KEEP_ALIVE_STOP"
        const val EXTRA_HOST_NAME = "host_name"
    }
}
