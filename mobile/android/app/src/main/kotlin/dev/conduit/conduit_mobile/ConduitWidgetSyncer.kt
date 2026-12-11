package dev.conduit.conduit_mobile

import android.Manifest
import android.app.NotificationChannel
import android.app.NotificationManager
import android.app.PendingIntent
import android.content.Context
import android.content.Intent
import android.content.pm.PackageManager
import android.net.Uri
import android.os.Build
import android.util.Base64
import androidx.core.app.NotificationCompat
import androidx.core.app.NotificationManagerCompat
import androidx.core.content.ContextCompat
import org.json.JSONArray
import org.json.JSONObject
import java.io.BufferedReader
import java.io.InputStreamReader
import java.net.HttpURLConnection
import java.net.URL
import java.net.URLEncoder
import java.util.concurrent.atomic.AtomicReference
import javax.crypto.Cipher
import javax.crypto.Mac
import javax.crypto.spec.GCMParameterSpec
import javax.crypto.spec.SecretKeySpec

/**
 * Pure Android-stdlib native HTTP sync engine for Conduit home-screen widgets
 * and background notifications (zero third-party dependencies):
 * - Authenticates via per-device read-only HMAC-SHA256 (`widget_secret`)
 * - Decrypts optional `AES-256-GCM` response envelopes for LAN privacy
 * - Self-heals clock skew (`401 clock_skew` -> updates `clock_offset_ms` + 1 retry)
 * - Probes ordered HTTP endpoints and caches `last_good_endpoint`
 * - Deduplicates native notifications via persisted ring of 30 `seen_notif_ids`
 */
object ConduitWidgetSyncer {
    private const val KEY_HOST_ID = "host_id"
    private const val KEY_HOST_NAME = "host_name"
    private const val KEY_DEVICE_ID = "device_id"
    private const val KEY_WIDGET_SECRET_B64 = "widget_secret_b64"
    private const val KEY_ENDPOINTS_JSON = "endpoints_json"
    private const val KEY_LAST_GOOD_ENDPOINT = "last_good_endpoint"
    private const val KEY_CLOCK_OFFSET_MS = "clock_offset_ms"
    private const val KEY_NOTIFICATIONS_ENABLED = "notifications_enabled"
    private const val KEY_KEEP_ALIVE_ENABLED = "keep_alive_enabled"
    private const val KEY_LAST_DIGEST = "last_digest"
    private const val KEY_LAST_SYNC_MS = "last_sync_ms"
    private const val KEY_SEEN_NOTIF_IDS = "seen_notif_ids_json"
    private const val KEY_SEEN_NOTIF_INIT = "seen_notif_initialized"

    @Volatile
    private var appInForeground: Boolean = false
    private val seenNotifLock = Any()

    private const val CHANNEL_APPROVALS = "conduit_approvals"
    private const val CHANNEL_TASKS = "conduit_tasks"
    private const val MAX_SEEN_NOTIFS = 30

    data class SyncResult(
        val ok: Boolean,
        val runningCount: Int = 0,
        val digest: String = "",
        val unauthorized: Boolean = false,
        val unconfigured: Boolean = false,
        val cancelled: Boolean = false
    )

    private fun prefs(context: Context) = context.applicationContext.getSharedPreferences(
        ConduitWidgetProvider.PREFS_NAME,
        Context.MODE_PRIVATE
    )

    fun isConfigured(context: Context): Boolean {
        val p = prefs(context)
        val deviceId = p.getString(KEY_DEVICE_ID, "") ?: ""
        val secret = p.getString(KEY_WIDGET_SECRET_B64, "") ?: ""
        val endpoints = parseEndpoints(p)
        return deviceId.isNotEmpty() && secret.isNotEmpty() && endpoints.isNotEmpty()
    }

    fun isAppInForeground(context: Context): Boolean = appInForeground

    fun recordForegroundSync(context: Context) {
        prefs(context).edit()
            .putLong(KEY_LAST_SYNC_MS, System.currentTimeMillis())
            .remove(KEY_LAST_DIGEST)
            .apply()
    }

    fun markNotificationsSeen(context: Context, notifIds: List<String>) {
        synchronized(seenNotifLock) {
            val p = prefs(context)
            val initialized = p.getBoolean(KEY_SEEN_NOTIF_INIT, false)
            if (notifIds.isEmpty()) {
                if (!initialized) {
                    p.edit().putBoolean(KEY_SEEN_NOTIF_INIT, true).apply()
                }
                return
            }
            val seenList = mutableListOf<String>()
            try {
                val arr = JSONArray(p.getString(KEY_SEEN_NOTIF_IDS, "[]") ?: "[]")
                for (i in 0 until arr.length()) {
                    val id = arr.optString(i, "")
                    if (id.isNotEmpty()) seenList.add(id)
                }
            } catch (_: Exception) {
            }
            var changed = false
            for (raw in notifIds) {
                val id = raw.trim()
                if (id.isNotEmpty() && !seenList.contains(id)) {
                    seenList.add(id)
                    changed = true
                }
            }
            if (!changed && initialized) return
            val trimmed = if (seenList.size > MAX_SEEN_NOTIFS) {
                seenList.subList(seenList.size - MAX_SEEN_NOTIFS, seenList.size)
            } else {
                seenList
            }
            val outArr = JSONArray()
            for (id in trimmed) outArr.put(id)
            p.edit()
                .putBoolean(KEY_SEEN_NOTIF_INIT, true)
                .putString(KEY_SEEN_NOTIF_IDS, outArr.toString())
                .apply()
        }
    }

    fun isKeepAliveEnabled(context: Context): Boolean =
        prefs(context).getBoolean(KEY_KEEP_ALIVE_ENABLED, false)

    fun getHostName(context: Context): String =
        prefs(context).getString(KEY_HOST_NAME, "Conduit")?.ifBlank { "Conduit" } ?: "Conduit"

    fun getLastDigest(context: Context): String =
        prefs(context).getString(KEY_LAST_DIGEST, "") ?: ""

    fun getLastSyncMs(context: Context): Long =
        prefs(context).getLong(KEY_LAST_SYNC_MS, 0L)

    fun updateConfig(
        context: Context,
        hostId: String,
        hostName: String,
        deviceId: String,
        widgetSecretB64: String?,
        endpointsJson: String,
        clockOffsetMs: Long,
        notificationsEnabled: Boolean,
        keepAliveEnabled: Boolean
    ) {
        val appCtx = context.applicationContext
        val editor = prefs(appCtx).edit()
            .putString(KEY_HOST_ID, hostId)
            .putString(KEY_HOST_NAME, hostName)
            .putString(KEY_DEVICE_ID, deviceId)
            .putString(KEY_ENDPOINTS_JSON, endpointsJson)
            .putLong(KEY_CLOCK_OFFSET_MS, clockOffsetMs)
            .putBoolean(KEY_NOTIFICATIONS_ENABLED, notificationsEnabled)
            .putBoolean(KEY_KEEP_ALIVE_ENABLED, keepAliveEnabled)

        if (widgetSecretB64 != null) {
            editor.putString(KEY_WIDGET_SECRET_B64, widgetSecretB64)
            if (widgetSecretB64.isEmpty()) {
                editor.remove(KEY_LAST_GOOD_ENDPOINT)
                editor.remove(KEY_LAST_DIGEST)
            }
        }
        editor.apply()

        if (keepAliveEnabled) {
            ConduitWidgetSyncJobService.cancel(appCtx)
            ConduitKeepAliveService.wakeIfRunning(forceImmediate = false)
        }
    }

    fun setAppInForeground(context: Context, inForeground: Boolean) {
        val appCtx = context.applicationContext
        appInForeground = inForeground
        if (inForeground) {
            ConduitWidgetSyncJobService.cancel(appCtx)
            ConduitKeepAliveService.pauseIfRunning()
        } else {
            if (isKeepAliveEnabled(appCtx)) {
                ConduitKeepAliveService.wakeIfRunning(forceImmediate = true)
            } else if (hasRunningSnapshot(appCtx) && isConfigured(appCtx)) {
                ConduitWidgetSyncJobService.scheduleNext(appCtx, step = 0)
            }
        }
    }

    fun hasRunningSnapshot(context: Context): Boolean {
        val raw = prefs(context).getString(ConduitWidgetProvider.KEY_SNAPSHOT_JSON, null)
            ?: return false
        return try {
            val obj = JSONObject(raw)
            obj.optBoolean("connected", false) && obj.optInt("running_count", 0) > 0
        } catch (_: Exception) {
            false
        }
    }

    fun fetchOnce(
        context: Context,
        afterDigest: String = "",
        waitMs: Int = 0,
        activeConnectionHolder: AtomicReference<HttpURLConnection?>? = null,
        isCancelled: () -> Boolean = { false }
    ): SyncResult {
        if (isCancelled()) return SyncResult(ok = false, cancelled = true)
        val appCtx = context.applicationContext
        val p = prefs(appCtx)
        val deviceId = p.getString(KEY_DEVICE_ID, "")?.trim() ?: ""
        val secretB64 = p.getString(KEY_WIDGET_SECRET_B64, "")?.trim() ?: ""
        if (deviceId.isEmpty() || secretB64.isEmpty()) {
            return SyncResult(ok = false, unconfigured = true)
        }

        val secretBytes = try {
            Base64.decode(secretB64, Base64.DEFAULT)
        } catch (_: Exception) {
            return SyncResult(ok = false, unconfigured = true)
        }
        if (secretBytes.isEmpty()) {
            return SyncResult(ok = false, unconfigured = true)
        }

        val endpoints = parseEndpoints(p)
        if (endpoints.isEmpty()) {
            return SyncResult(ok = false, unconfigured = true)
        }

        val clampedWaitMs = waitMs.coerceIn(0, 25000)

        for (baseUrl in endpoints) {
            if (isCancelled()) return SyncResult(ok = false, cancelled = true)
            var attempt = 0
            while (attempt < 2) {
                if (isCancelled()) return SyncResult(ok = false, cancelled = true)
                attempt++
                val clockOffsetMs = p.getLong(KEY_CLOCK_OFFSET_MS, 0L)
                val tsStr = (System.currentTimeMillis() + clockOffsetMs).toString()
                val waitStr = clampedWaitMs.toString()
                val sigInput = "$deviceId|$tsStr|$afterDigest|$waitStr"
                val sigHex = hmacSha256Hex(secretBytes, sigInput.toByteArray(Charsets.UTF_8))

                val encodedDigest = URLEncoder.encode(afterDigest, "UTF-8")
                val fullUrl = "${baseUrl.trimEnd('/')}/api/v3/widget-summary" +
                    "?after_digest=$encodedDigest&wait_ms=$waitStr"

                var conn: HttpURLConnection? = null
                try {
                    conn = (URL(fullUrl).openConnection() as HttpURLConnection).apply {
                        requestMethod = "GET"
                        connectTimeout = 1500
                        readTimeout = clampedWaitMs + 2500
                        useCaches = false
                        setRequestProperty("X-Conduit-Device", deviceId)
                        setRequestProperty("X-Conduit-Ts", tsStr)
                        setRequestProperty("X-Conduit-Sig", sigHex)
                        setRequestProperty("X-Conduit-Accept-Enc", "aes-256-gcm")
                    }
                    activeConnectionHolder?.set(conn)

                    val code = conn.responseCode
                    val stream = if (code in 200..299) conn.inputStream else conn.errorStream
                    val body = if (stream != null) {
                        BufferedReader(InputStreamReader(stream, Charsets.UTF_8)).use { it.readText() }
                    } else {
                        ""
                    }

                    if (code == 401) {
                        val errJson = try {
                            JSONObject(body)
                        } catch (_: Exception) {
                            null
                        }
                        if (errJson?.optString("error") == "clock_skew" && attempt == 1) {
                            val serverNowMs = errJson.optLong("server_now_ms", 0L)
                            if (serverNowMs > 0L) {
                                val newOffset = serverNowMs - System.currentTimeMillis()
                                p.edit().putLong(KEY_CLOCK_OFFSET_MS, newOffset).apply()
                                continue
                            }
                        }
                        markOfflineDegraded(appCtx)
                        return SyncResult(ok = false, unauthorized = true)
                    }

                    if (code != 200 || body.isBlank()) {
                        break
                    }

                    val outerJson = JSONObject(body)
                    val plainJson = if (outerJson.optString("enc") == "aes-256-gcm") {
                        val nonce = Base64.decode(outerJson.getString("nonce"), Base64.DEFAULT)
                        val ct = Base64.decode(outerJson.getString("ct"), Base64.DEFAULT)
                        val plainBytes = decryptAesGcm(secretBytes, nonce, ct)
                        JSONObject(String(plainBytes, Charsets.UTF_8))
                    } else {
                        outerJson
                    }

                    val digest = plainJson.optString("digest", "")
                    val runningCount = plainJson.optInt("running_count", 0)
                    p.edit()
                        .putString(KEY_LAST_GOOD_ENDPOINT, baseUrl)
                        .putString(KEY_LAST_DIGEST, digest)
                        .putLong(KEY_LAST_SYNC_MS, System.currentTimeMillis())
                        .putString(ConduitWidgetProvider.KEY_SNAPSHOT_JSON, plainJson.toString())
                        .apply()

                    ConduitWidgetProvider.updateAllWidgets(appCtx)
                    maybeDispatchNotifications(appCtx, plainJson.optJSONArray("notifications"))

                    return SyncResult(
                        ok = true,
                        runningCount = runningCount,
                        digest = digest
                    )
                } catch (_: Exception) {
                    if (isCancelled()) {
                        return SyncResult(ok = false, cancelled = true)
                    }
                    break
                } finally {
                    activeConnectionHolder?.compareAndSet(conn, null)
                    try {
                        conn?.disconnect()
                    } catch (_: Exception) {
                    }
                }
            }
        }

        if (isCancelled()) return SyncResult(ok = false, cancelled = true)
        markOfflineDegraded(appCtx)
        return SyncResult(ok = false)
    }

    fun markOfflineDegraded(context: Context) {
        val appCtx = context.applicationContext
        val p = prefs(appCtx)
        val raw = p.getString(ConduitWidgetProvider.KEY_SNAPSHOT_JSON, null)
        if (!raw.isNullOrBlank()) {
            try {
                val obj = JSONObject(raw)
                obj.put("connected", false)
                obj.put("status_label", "未连接")
                p.edit()
                    .putString(ConduitWidgetProvider.KEY_SNAPSHOT_JSON, obj.toString())
                    .apply()
            } catch (_: Exception) {
            }
        }
        ConduitWidgetProvider.updateAllWidgets(appCtx)
    }

    private fun parseEndpoints(p: android.content.SharedPreferences): List<String> {
        val list = mutableListOf<String>()
        val lastGood = p.getString(KEY_LAST_GOOD_ENDPOINT, "")?.trim() ?: ""
        if (lastGood.isNotEmpty()) list.add(lastGood)
        val raw = p.getString(KEY_ENDPOINTS_JSON, "[]") ?: "[]"
        try {
            val arr = JSONArray(raw)
            for (i in 0 until arr.length()) {
                val item = arr.optString(i, "").trim()
                if (item.isNotEmpty() && !list.contains(item)) {
                    list.add(item)
                }
            }
        } catch (_: Exception) {
        }
        return list
    }

    private fun hmacSha256Hex(key: ByteArray, data: ByteArray): String {
        val mac = Mac.getInstance("HmacSHA256")
        mac.init(SecretKeySpec(key, "HmacSHA256"))
        val digest = mac.doFinal(data)
        val sb = StringBuilder(digest.size * 2)
        for (b in digest) {
            sb.append(String.format("%02x", b.toInt() and 0xFF))
        }
        return sb.toString()
    }

    private fun decryptAesGcm(key: ByteArray, nonce: ByteArray, ctWithTag: ByteArray): ByteArray {
        val cipher = Cipher.getInstance("AES/GCM/NoPadding")
        cipher.init(
            Cipher.DECRYPT_MODE,
            SecretKeySpec(key, "AES"),
            GCMParameterSpec(128, nonce)
        )
        return cipher.doFinal(ctWithTag)
    }

    private fun maybeDispatchNotifications(context: Context, notifs: JSONArray?) {
        synchronized(seenNotifLock) {
            val p = prefs(context)
            val initialized = p.getBoolean(KEY_SEEN_NOTIF_INIT, false)
            if (notifs == null || notifs.length() == 0) {
                if (!initialized) {
                    p.edit().putBoolean(KEY_SEEN_NOTIF_INIT, true).apply()
                }
                return
            }
            if (!p.getBoolean(KEY_NOTIFICATIONS_ENABLED, true)) return

            val seenList = mutableListOf<String>()
            try {
                val arr = JSONArray(p.getString(KEY_SEEN_NOTIF_IDS, "[]") ?: "[]")
                for (i in 0 until arr.length()) {
                    val id = arr.optString(i, "")
                    if (id.isNotEmpty()) seenList.add(id)
                }
            } catch (_: Exception) {
            }
            var changed = false

            for (i in 0 until notifs.length()) {
                val item = notifs.optJSONObject(i) ?: continue
                val notifId = item.optString("notif_id", "").trim()
                if (notifId.isEmpty() || seenList.contains(notifId)) continue
                seenList.add(notifId)
                changed = true
                if (initialized && !isAppInForeground(context)) {
                    val sessionId = item.optString("session_id", "")
                    val title = item.optString("title", "Conduit").ifBlank { "Conduit" }
                    val body = item.optString("body", "")
                    val highPriority = item.optBoolean("high_priority", false)
                    showSystemNotification(
                        context = context,
                        sessionId = sessionId,
                        title = title,
                        body = body,
                        highPriority = highPriority
                    )
                }
            }

            if (!initialized || changed) {
                val trimmed = if (seenList.size > MAX_SEEN_NOTIFS) {
                    seenList.subList(seenList.size - MAX_SEEN_NOTIFS, seenList.size)
                } else {
                    seenList
                }
                val outArr = JSONArray()
                for (id in trimmed) outArr.put(id)
                p.edit()
                    .putBoolean(KEY_SEEN_NOTIF_INIT, true)
                    .putString(KEY_SEEN_NOTIF_IDS, outArr.toString())
                    .apply()
            }
        }
    }

    private fun showSystemNotification(
        context: Context,
        sessionId: String,
        title: String,
        body: String,
        highPriority: Boolean
    ) {
        if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.TIRAMISU &&
            ContextCompat.checkSelfPermission(context, Manifest.permission.POST_NOTIFICATIONS)
            != PackageManager.PERMISSION_GRANTED
        ) {
            return
        }
        ensureNotificationChannels(context)
        val channelId = if (highPriority) CHANNEL_APPROVALS else CHANNEL_TASKS
        val encodedId = Uri.encode(sessionId)
        val openIntent = Intent(
            Intent.ACTION_VIEW,
            Uri.parse(if (sessionId.isNotEmpty()) "conduit://session/$encodedId" else "conduit://open"),
            context,
            MainActivity::class.java
        ).apply {
            flags = Intent.FLAG_ACTIVITY_NEW_TASK or
                Intent.FLAG_ACTIVITY_CLEAR_TOP or
                Intent.FLAG_ACTIVITY_SINGLE_TOP
        }
        val notifIntId = ((sessionId.ifEmpty { title + body }).hashCode() and 0x7FFFFFFF).coerceAtLeast(1)
        val pending = PendingIntent.getActivity(
            context,
            notifIntId,
            openIntent,
            PendingIntent.FLAG_UPDATE_CURRENT or PendingIntent.FLAG_IMMUTABLE
        )
        val builder = NotificationCompat.Builder(context, channelId)
            .setSmallIcon(R.mipmap.ic_launcher)
            .setContentTitle(title)
            .setContentText(body)
            .setAutoCancel(true)
            .setContentIntent(pending)
            .setPriority(
                if (highPriority) NotificationCompat.PRIORITY_HIGH
                else NotificationCompat.PRIORITY_DEFAULT
            )
            .setDefaults(NotificationCompat.DEFAULT_SOUND or NotificationCompat.DEFAULT_VIBRATE)
        try {
            NotificationManagerCompat.from(context).notify(notifIntId, builder.build())
        } catch (_: SecurityException) {
        }
    }

    private fun ensureNotificationChannels(context: Context) {
        if (Build.VERSION.SDK_INT < Build.VERSION_CODES.O) return
        val mgr = context.getSystemService(Context.NOTIFICATION_SERVICE) as NotificationManager
        val approvals = NotificationChannel(
            CHANNEL_APPROVALS,
            "审批请求",
            NotificationManager.IMPORTANCE_HIGH
        ).apply {
            description = "Agent 等待你审批高危操作时的高优先级提醒"
            enableVibration(true)
        }
        val tasks = NotificationChannel(
            CHANNEL_TASKS,
            "任务状态",
            NotificationManager.IMPORTANCE_DEFAULT
        ).apply {
            description = "Agent 任务完成或执行出错时的状态提醒"
            enableVibration(true)
        }
        mgr.createNotificationChannel(approvals)
        mgr.createNotificationChannel(tasks)
    }
}
