package dev.conduit.conduit_mobile

import android.Manifest
import android.app.Activity
import android.app.NotificationChannel
import android.app.NotificationManager
import android.app.PendingIntent
import android.content.Context
import android.content.Intent
import android.content.pm.PackageManager
import android.net.Uri
import android.os.Build
import android.os.Bundle
import androidx.core.app.ActivityCompat
import androidx.core.app.NotificationCompat
import androidx.core.app.NotificationManagerCompat
import androidx.core.content.ContextCompat
import androidx.core.content.FileProvider
import io.flutter.embedding.android.FlutterActivity
import io.flutter.embedding.engine.FlutterEngine
import io.flutter.plugin.common.EventChannel
import io.flutter.plugin.common.MethodChannel
import java.io.File

class MainActivity : FlutterActivity() {
    companion object {
        private const val METHOD_CHANNEL = "dev.conduit/deep_links"
        private const val EVENT_CHANNEL = "dev.conduit/deep_link_events"
        private const val WIDGET_CHANNEL = "dev.conduit/home_widget"
        private const val NOTIF_CHANNEL = "dev.conduit/notifications"
        private const val FILE_CHANNEL = "dev.conduit/file_transfer"
        private const val KEEP_ALIVE_CHANNEL = "dev.conduit/keep_alive"

        private const val REQ_POST_NOTIFICATIONS = 4101
        private const val REQ_CREATE_DOCUMENT = 4102

        private const val CHANNEL_APPROVALS = "conduit_approvals"
        private const val CHANNEL_TASKS = "conduit_tasks"
    }

    private var initialLink: String? = null
    private var eventSink: EventChannel.EventSink? = null
    private var pendingNotifPermResult: MethodChannel.Result? = null
    private var pendingSaveResult: MethodChannel.Result? = null
    private var pendingSaveSourcePath: String? = null

    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)
        initialLink = extractConduitLink(intent)
        ensureNotificationChannels()
    }

    override fun configureFlutterEngine(flutterEngine: FlutterEngine) {
        super.configureFlutterEngine(flutterEngine)

        MethodChannel(flutterEngine.dartExecutor.binaryMessenger, METHOD_CHANNEL)
            .setMethodCallHandler { call, result ->
                when (call.method) {
                    "getInitialLink" -> {
                        val link = initialLink
                        initialLink = null
                        result.success(link)
                    }
                    else -> result.notImplemented()
                }
            }

        EventChannel(flutterEngine.dartExecutor.binaryMessenger, EVENT_CHANNEL)
            .setStreamHandler(object : EventChannel.StreamHandler {
                override fun onListen(arguments: Any?, events: EventChannel.EventSink?) {
                    eventSink = events
                }

                override fun onCancel(arguments: Any?) {
                    eventSink = null
                }
            })

        MethodChannel(flutterEngine.dartExecutor.binaryMessenger, WIDGET_CHANNEL)
            .setMethodCallHandler { call, result ->
                when (call.method) {
                    "updateSnapshot" -> {
                        val snapshotJson = call.argument<String>("snapshot_json") ?: ""
                        val prefs = applicationContext.getSharedPreferences(
                            ConduitWidgetProvider.PREFS_NAME,
                            MODE_PRIVATE
                        )
                        prefs.edit()
                            .putString(ConduitWidgetProvider.KEY_SNAPSHOT_JSON, snapshotJson)
                            .apply()
                        ConduitWidgetProvider.updateAllWidgets(applicationContext)
                        result.success(null)
                    }
                    else -> result.notImplemented()
                }
            }

        MethodChannel(flutterEngine.dartExecutor.binaryMessenger, NOTIF_CHANNEL)
            .setMethodCallHandler { call, result ->
                when (call.method) {
                    "requestPermission" -> handleRequestNotificationPermission(result)
                    "showNotification" -> {
                        val sessionId = call.argument<String>("session_id") ?: ""
                        val title = call.argument<String>("title") ?: "Conduit"
                        val body = call.argument<String>("body") ?: ""
                        val channelId = call.argument<String>("channel_id") ?: CHANNEL_TASKS
                        val highPriority = call.argument<Boolean>("high_priority") ?: false
                        val sound = call.argument<Boolean>("sound") ?: true
                        val vibrate = call.argument<Boolean>("vibrate") ?: true
                        showNativeNotification(
                            sessionId = sessionId,
                            title = title,
                            body = body,
                            channelId = channelId,
                            highPriority = highPriority,
                            sound = sound,
                            vibrate = vibrate
                        )
                        result.success(null)
                    }
                    else -> result.notImplemented()
                }
            }

        MethodChannel(flutterEngine.dartExecutor.binaryMessenger, FILE_CHANNEL)
            .setMethodCallHandler { call, result ->
                when (call.method) {
                    "saveFile" -> {
                        val sourcePath = call.argument<String>("source_path") ?: ""
                        val filename = call.argument<String>("filename") ?: "download"
                        val rawMime = call.argument<String>("mime_type") ?: "application/octet-stream"
                        val mimeType = rawMime.substringBefore(';').trim().ifEmpty { "application/octet-stream" }
                        if (sourcePath.isEmpty() || !File(sourcePath).exists()) {
                            result.success(false)
                            return@setMethodCallHandler
                        }
                        pendingSaveResult?.success(false)
                        pendingSaveResult = result
                        pendingSaveSourcePath = sourcePath
                        val intent = Intent(Intent.ACTION_CREATE_DOCUMENT).apply {
                            addCategory(Intent.CATEGORY_OPENABLE)
                            type = mimeType
                            putExtra(Intent.EXTRA_TITLE, filename)
                        }
                        @Suppress("DEPRECATION")
                        startActivityForResult(intent, REQ_CREATE_DOCUMENT)
                    }
                    "shareFile" -> {
                        val sourcePath = call.argument<String>("source_path") ?: ""
                        val filename = call.argument<String>("filename") ?: "file"
                        val rawMime = call.argument<String>("mime_type") ?: "*/*"
                        val mimeType = rawMime.substringBefore(';').trim().ifEmpty { "application/octet-stream" }
                        try {
                            val file = File(sourcePath)
                            if (!file.exists()) {
                                result.success(false)
                                return@setMethodCallHandler
                            }
                            val authority = "${applicationContext.packageName}.fileprovider"
                            val uri = FileProvider.getUriForFile(this, authority, file)
                            val shareIntent = Intent(Intent.ACTION_SEND).apply {
                                type = mimeType
                                putExtra(Intent.EXTRA_STREAM, uri)
                                putExtra(Intent.EXTRA_SUBJECT, filename)
                                addFlags(Intent.FLAG_GRANT_READ_URI_PERMISSION)
                            }
                            startActivity(Intent.createChooser(shareIntent, filename))
                            result.success(true)
                        } catch (_: Exception) {
                            result.success(false)
                        }
                    }
                    else -> result.notImplemented()
                }
            }

        MethodChannel(flutterEngine.dartExecutor.binaryMessenger, KEEP_ALIVE_CHANNEL)
            .setMethodCallHandler { call, result ->
                when (call.method) {
                    "start" -> {
                        try {
                            val hostName = call.argument<String>("host_name") ?: "Conduit"
                            val intent = Intent(this, ConduitKeepAliveService::class.java).apply {
                                action = ConduitKeepAliveService.ACTION_START
                                putExtra(ConduitKeepAliveService.EXTRA_HOST_NAME, hostName)
                            }
                            ContextCompat.startForegroundService(this, intent)
                            result.success(true)
                        } catch (_: Exception) {
                            result.success(false)
                        }
                    }
                    "stop" -> {
                        try {
                            val intent = Intent(this, ConduitKeepAliveService::class.java).apply {
                                action = ConduitKeepAliveService.ACTION_STOP
                            }
                            stopService(intent)
                            result.success(true)
                        } catch (_: Exception) {
                            result.success(false)
                        }
                    }
                    else -> result.notImplemented()
                }
            }
    }

    private fun ensureNotificationChannels() {
        if (Build.VERSION.SDK_INT < Build.VERSION_CODES.O) return
        val mgr = getSystemService(Context.NOTIFICATION_SERVICE) as NotificationManager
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

    private fun handleRequestNotificationPermission(result: MethodChannel.Result) {
        if (Build.VERSION.SDK_INT < Build.VERSION_CODES.TIRAMISU) {
            result.success(true)
            return
        }
        if (ContextCompat.checkSelfPermission(this, Manifest.permission.POST_NOTIFICATIONS)
            == PackageManager.PERMISSION_GRANTED
        ) {
            result.success(true)
            return
        }
        pendingNotifPermResult?.success(false)
        pendingNotifPermResult = result
        ActivityCompat.requestPermissions(
            this,
            arrayOf(Manifest.permission.POST_NOTIFICATIONS),
            REQ_POST_NOTIFICATIONS
        )
    }

    private fun showNativeNotification(
        sessionId: String,
        title: String,
        body: String,
        channelId: String,
        highPriority: Boolean,
        sound: Boolean,
        vibrate: Boolean
    ) {
        if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.TIRAMISU &&
            ContextCompat.checkSelfPermission(this, Manifest.permission.POST_NOTIFICATIONS)
            != PackageManager.PERMISSION_GRANTED
        ) {
            return
        }
        ensureNotificationChannels()
        val encodedId = Uri.encode(sessionId)
        val openIntent = Intent(
            Intent.ACTION_VIEW,
            Uri.parse("conduit://session/$encodedId"),
            this,
            MainActivity::class.java
        ).apply {
            flags = Intent.FLAG_ACTIVITY_NEW_TASK or
                Intent.FLAG_ACTIVITY_CLEAR_TOP or
                Intent.FLAG_ACTIVITY_SINGLE_TOP
        }
        val notifId = (sessionId.hashCode() and 0x7FFFFFFF).coerceAtLeast(1)
        val pending = PendingIntent.getActivity(
            this,
            notifId,
            openIntent,
            PendingIntent.FLAG_UPDATE_CURRENT or PendingIntent.FLAG_IMMUTABLE
        )

        var defaults = 0
        if (sound) defaults = defaults or NotificationCompat.DEFAULT_SOUND
        if (vibrate) defaults = defaults or NotificationCompat.DEFAULT_VIBRATE

        val builder = NotificationCompat.Builder(this, channelId)
            .setSmallIcon(R.mipmap.ic_launcher)
            .setContentTitle(title)
            .setContentText(body)
            .setAutoCancel(true)
            .setContentIntent(pending)
            .setPriority(
                if (highPriority) NotificationCompat.PRIORITY_HIGH
                else NotificationCompat.PRIORITY_DEFAULT
            )
            .setDefaults(defaults)
        if (!sound) {
            builder.setSilent(true)
        }

        try {
            NotificationManagerCompat.from(this).notify(notifId, builder.build())
        } catch (_: SecurityException) {
            // Permission revoked at runtime.
        }
    }

    override fun onRequestPermissionsResult(
        requestCode: Int,
        permissions: Array<out String>,
        grantResults: IntArray
    ) {
        super.onRequestPermissionsResult(requestCode, permissions, grantResults)
        if (requestCode == REQ_POST_NOTIFICATIONS) {
            val granted = grantResults.isNotEmpty() &&
                grantResults[0] == PackageManager.PERMISSION_GRANTED
            pendingNotifPermResult?.success(granted)
            pendingNotifPermResult = null
        }
    }

    @Suppress("DEPRECATION")
    override fun onActivityResult(requestCode: Int, resultCode: Int, data: Intent?) {
        super.onActivityResult(requestCode, resultCode, data)
        if (requestCode == REQ_CREATE_DOCUMENT) {
            val res = pendingSaveResult
            val srcPath = pendingSaveSourcePath
            pendingSaveResult = null
            pendingSaveSourcePath = null
            val destUri = data?.data
            if (resultCode == Activity.RESULT_OK && destUri != null && !srcPath.isNullOrEmpty()) {
                Thread {
                    val ok = try {
                        val output = contentResolver.openOutputStream(destUri)
                        if (output == null) {
                            false
                        } else {
                            File(srcPath).inputStream().use { input ->
                                output.use { out ->
                                    input.copyTo(out)
                                }
                            }
                            true
                        }
                    } catch (_: Exception) {
                        false
                    }
                    runOnUiThread {
                        res?.success(ok)
                    }
                }.start()
            } else {
                res?.success(false)
            }
        }
    }

    override fun onNewIntent(intent: Intent) {
        super.onNewIntent(intent)
        setIntent(intent)
        val link = extractConduitLink(intent) ?: return
        if (eventSink != null) {
            eventSink?.success(link)
        } else {
            initialLink = link
        }
    }

    private fun extractConduitLink(intent: Intent?): String? {
        if (intent == null) return null
        val data = intent.dataString ?: return null
        return if (data.startsWith("conduit://")) data else null
    }
}
