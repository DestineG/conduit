package dev.conduit.conduit_mobile

import android.app.NotificationChannel
import android.app.NotificationManager
import android.app.PendingIntent
import android.app.Service
import android.content.BroadcastReceiver
import android.content.Context
import android.content.Intent
import android.content.IntentFilter
import android.content.pm.ServiceInfo
import android.net.ConnectivityManager
import android.net.Network
import android.net.NetworkCapabilities
import android.net.Uri
import android.os.Build
import android.os.IBinder
import androidx.core.app.NotificationCompat
import androidx.core.app.ServiceCompat
import java.net.HttpURLConnection
import java.util.concurrent.atomic.AtomicBoolean
import java.util.concurrent.atomic.AtomicReference

/**
 * Tier-3 optional ForegroundService running a pure-Kotlin native HTTP long-poll
 * loop (`wait_ms=25000`) against `/api/v3/widget-summary`.
 *
 * - Survives swiping MainActivity away from Recents (`START_STICKY` when enabled)
 * - Yields automatically whenever Flutter UI is in foreground (zero double traffic)
 * - Suspends immediately on network loss via `ConnectivityManager.NetworkCallback`
 * - Forces an immediate refresh on screen unlock (`ACTION_USER_PRESENT`) if >5s stale
 * - Overrides `onTimeout` (Android 15 6h dataSync cap) for clean shutdown
 */
class ConduitKeepAliveService : Service() {

    private val running = AtomicBoolean(false)
    private val networkAvailable = AtomicBoolean(true)
    private val forceImmediate = AtomicBoolean(false)
    private val activeConn = AtomicReference<HttpURLConnection?>(null)
    private val wakeMonitor = Object()

    private var workerThread: Thread? = null
    private var connectivityManager: ConnectivityManager? = null
    private var networkCallback: ConnectivityManager.NetworkCallback? = null
    private var userPresentReceiver: BroadcastReceiver? = null
    private var receiverRegistered = false

    override fun onBind(intent: Intent?): IBinder? = null

    override fun onStartCommand(intent: Intent?, flags: Int, startId: Int): Int {
        if (intent?.action == ACTION_STOP) {
            stopCleanly()
            return START_NOT_STICKY
        }

        // If restarted by system with null intent, respect persisted keep_alive_enabled flag.
        if (intent == null && !ConduitWidgetSyncer.isKeepAliveEnabled(this)) {
            stopCleanly()
            return START_NOT_STICKY
        }

        val hostName = intent?.getStringExtra(EXTRA_HOST_NAME)
            ?.takeIf { it.isNotBlank() }
            ?: ConduitWidgetSyncer.getHostName(this)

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
            .setContentText("实时同步 $hostName 桌面小组件与任务通知")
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

        activeInstance.set(this)
        ConduitWidgetSyncJobService.cancel(this)
        startDaemonIfNeeded()
        wakeLoop(immediate = false)
        return START_STICKY
    }

    override fun onTimeout(startId: Int, fgsType: Int) {
        stopCleanly()
    }

    override fun onDestroy() {
        activeInstance.compareAndSet(this, null)
        stopDaemon()
        super.onDestroy()
    }

    private fun stopCleanly() {
        stopDaemon()
        try {
            ServiceCompat.stopForeground(this, ServiceCompat.STOP_FOREGROUND_REMOVE)
        } catch (_: Exception) {
        }
        stopSelf()
    }

    private fun startDaemonIfNeeded() {
        if (!running.compareAndSet(false, true)) return
        registerNetworkCallback()
        registerUserPresentReceiver()

        val t = Thread({ runLoop() }, "ConduitKeepAliveLongPoll")
        workerThread = t
        t.start()
    }

    private fun stopDaemon() {
        running.set(false)
        unregisterUserPresentReceiver()
        unregisterNetworkCallback()
        abortActiveConnection()
        synchronized(wakeMonitor) {
            wakeMonitor.notifyAll()
        }
        workerThread = null
    }

    private fun abortActiveConnection() {
        try {
            activeConn.getAndSet(null)?.disconnect()
        } catch (_: Exception) {
        }
    }

    internal fun wakeLoop(immediate: Boolean) {
        if (immediate) {
            forceImmediate.set(true)
            abortActiveConnection()
        }
        synchronized(wakeMonitor) {
            wakeMonitor.notifyAll()
        }
    }

    internal fun pauseForForeground() {
        forceImmediate.set(false)
        abortActiveConnection()
        synchronized(wakeMonitor) {
            wakeMonitor.notifyAll()
        }
    }

    private fun runLoop() {
        val backoffStepsMs = longArrayOf(3_000L, 6_000L, 15_000L, 30_000L)
        var failStreak = 0
        var lastDigest = ConduitWidgetSyncer.getLastDigest(this)

        while (running.get()) {
            val shouldPark: () -> Boolean = {
                ConduitWidgetSyncer.isAppInForeground(this) ||
                    !networkAvailable.get() ||
                    !ConduitWidgetSyncer.isConfigured(this)
            }
            if (shouldPark()) {
                waitInterruptibly(60_000L, shouldWait = shouldPark)
                lastDigest = ConduitWidgetSyncer.getLastDigest(this)
                continue
            }

            val immediate = forceImmediate.getAndSet(false)
            val queryDigest = if (immediate) "" else lastDigest
            val waitMs = if (immediate) 0 else 25_000

            val res = ConduitWidgetSyncer.fetchOnce(
                context = this,
                afterDigest = queryDigest,
                waitMs = waitMs,
                activeConnectionHolder = activeConn,
                isCancelled = {
                    !running.get() ||
                        ConduitWidgetSyncer.isAppInForeground(this) ||
                        forceImmediate.get() ||
                        !networkAvailable.get()
                }
            )

            if (!running.get()) break
            if (res.cancelled) {
                failStreak = 0
                lastDigest = ConduitWidgetSyncer.getLastDigest(this)
                continue
            }

            if (res.ok) {
                failStreak = 0
                if (res.digest.isNotEmpty()) {
                    lastDigest = res.digest
                }
            } else if (res.unauthorized) {
                // Device was revoked; stop retrying aggressively until re-paired.
                waitInterruptibly(60_000L) { !forceImmediate.get() }
            } else {
                val delay = backoffStepsMs[minOf(failStreak, backoffStepsMs.size - 1)]
                failStreak++
                waitInterruptibly(delay) {
                    !forceImmediate.get() && !ConduitWidgetSyncer.isAppInForeground(this)
                }
            }
        }
    }

    private fun waitInterruptibly(ms: Long, shouldWait: () -> Boolean = { true }) {
        synchronized(wakeMonitor) {
            if (!running.get() || !shouldWait()) return
            try {
                wakeMonitor.wait(ms)
            } catch (_: InterruptedException) {
            }
        }
    }

    private fun hasAnyActiveNetwork(cm: ConnectivityManager): Boolean {
        if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.M) {
            val active = cm.activeNetwork ?: return false
            val caps = cm.getNetworkCapabilities(active) ?: return true
            return caps.hasTransport(NetworkCapabilities.TRANSPORT_WIFI) ||
                caps.hasTransport(NetworkCapabilities.TRANSPORT_ETHERNET) ||
                caps.hasTransport(NetworkCapabilities.TRANSPORT_CELLULAR) ||
                caps.hasTransport(NetworkCapabilities.TRANSPORT_VPN)
        }
        @Suppress("DEPRECATION")
        return cm.activeNetworkInfo?.isConnected == true
    }

    private fun registerNetworkCallback() {
        val cm = getSystemService(Context.CONNECTIVITY_SERVICE) as? ConnectivityManager ?: return
        connectivityManager = cm
        networkAvailable.set(hasAnyActiveNetwork(cm))

        val cb = object : ConnectivityManager.NetworkCallback() {
            override fun onAvailable(network: Network) {
                networkAvailable.set(true)
                wakeLoop(immediate = true)
            }

            override fun onLost(network: Network) {
                val stillUp = hasAnyActiveNetwork(cm)
                networkAvailable.set(stillUp)
                if (!stillUp) {
                    abortActiveConnection()
                    if (!ConduitWidgetSyncer.isAppInForeground(this@ConduitKeepAliveService)) {
                        ConduitWidgetSyncer.markOfflineDegraded(this@ConduitKeepAliveService)
                    }
                }
            }
        }
        networkCallback = cb
        try {
            cm.registerDefaultNetworkCallback(cb)
        } catch (_: Exception) {
            networkCallback = null
        }
    }

    private fun unregisterNetworkCallback() {
        val cm = connectivityManager
        val cb = networkCallback
        networkCallback = null
        if (cm != null && cb != null) {
            try {
                cm.unregisterNetworkCallback(cb)
            } catch (_: Exception) {
            }
        }
    }

    private fun registerUserPresentReceiver() {
        if (receiverRegistered) return
        val receiver = object : BroadcastReceiver() {
            override fun onReceive(context: Context?, intent: Intent?) {
                if (intent?.action != Intent.ACTION_USER_PRESENT) return
                if (ConduitWidgetSyncer.isAppInForeground(this@ConduitKeepAliveService)) return
                val ageMs = System.currentTimeMillis() -
                    ConduitWidgetSyncer.getLastSyncMs(this@ConduitKeepAliveService)
                if (ageMs > 5_000L) {
                    wakeLoop(immediate = true)
                }
            }
        }
        userPresentReceiver = receiver
        try {
            val filter = IntentFilter(Intent.ACTION_USER_PRESENT)
            if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.TIRAMISU) {
                registerReceiver(receiver, filter, Context.RECEIVER_NOT_EXPORTED)
            } else {
                registerReceiver(receiver, filter)
            }
            receiverRegistered = true
        } catch (_: Exception) {
            userPresentReceiver = null
        }
    }

    private fun unregisterUserPresentReceiver() {
        if (!receiverRegistered) return
        val r = userPresentReceiver
        receiverRegistered = false
        userPresentReceiver = null
        if (r != null) {
            try {
                unregisterReceiver(r)
            } catch (_: Exception) {
            }
        }
    }

    private fun ensureChannel() {
        if (Build.VERSION.SDK_INT < Build.VERSION_CODES.O) return
        val mgr = getSystemService(Context.NOTIFICATION_SERVICE) as NotificationManager
        val channel = NotificationChannel(
            CHANNEL_ID,
            "后台实时连接守护",
            NotificationManager.IMPORTANCE_LOW
        ).apply {
            description = "可选：开启后锁屏或划掉卡片也能实时更新桌面小组件并秒收通知"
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

        private val activeInstance = AtomicReference<ConduitKeepAliveService?>(null)

        fun wakeIfRunning(forceImmediate: Boolean) {
            activeInstance.get()?.wakeLoop(immediate = forceImmediate)
        }

        fun pauseIfRunning() {
            activeInstance.get()?.pauseForForeground()
        }
    }
}
