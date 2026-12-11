package dev.conduit.conduit_mobile

import android.app.PendingIntent
import android.appwidget.AppWidgetManager
import android.appwidget.AppWidgetProvider
import android.content.ComponentName
import android.content.Context
import android.content.Intent
import android.graphics.Color
import android.net.Uri
import android.os.Bundle
import android.view.View
import android.widget.RemoteViews
import org.json.JSONArray
import org.json.JSONObject

enum class ConduitWidgetSize {
    SMALL,
    MEDIUM,
    LARGE,
}

abstract class BaseConduitWidgetProvider : AppWidgetProvider() {
    abstract val defaultSize: ConduitWidgetSize

    override fun onReceive(context: Context, intent: Intent) {
        if (intent.action == ConduitWidgetProvider.ACTION_WIDGET_REFRESH) {
            val appCtx = context.applicationContext
            ConduitWidgetProvider.updateAllWidgets(appCtx, refreshing = true)
            val pending = goAsync()
            Thread({
                var updatedWidgets = false
                try {
                    val res = ConduitWidgetSyncer.fetchOnce(
                        context = appCtx,
                        afterDigest = "",
                        waitMs = 0
                    )
                    updatedWidgets = !res.unconfigured && !res.cancelled
                    if (res.ok &&
                        res.runningCount > 0 &&
                        !ConduitWidgetSyncer.isKeepAliveEnabled(appCtx) &&
                        !ConduitWidgetSyncer.isAppInForeground(appCtx)
                    ) {
                        ConduitWidgetSyncJobService.scheduleNext(appCtx, step = 0)
                    } else if (!res.ok || res.runningCount == 0) {
                        ConduitWidgetSyncJobService.cancel(appCtx)
                    }
                } catch (_: Exception) {
                    updatedWidgets = false
                } finally {
                    if (!updatedWidgets) {
                        ConduitWidgetProvider.updateAllWidgets(appCtx, refreshing = false)
                    }
                    pending.finish()
                }
            }, "ConduitWidgetRefresh").start()
            return
        }
        super.onReceive(context, intent)
    }

    override fun onUpdate(
        context: Context,
        appWidgetManager: AppWidgetManager,
        appWidgetIds: IntArray
    ) {
        for (appWidgetId in appWidgetIds) {
            ConduitWidgetProvider.updateSingleWidget(
                context = context,
                manager = appWidgetManager,
                appWidgetId = appWidgetId,
                defaultSize = defaultSize
            )
        }
        val appCtx = context.applicationContext
        if (!ConduitWidgetSyncer.isAppInForeground(appCtx) &&
            ConduitWidgetSyncer.isConfigured(appCtx)
        ) {
            val pending = goAsync()
            Thread({
                try {
                    ConduitWidgetSyncer.fetchOnce(
                        context = appCtx,
                        afterDigest = "",
                        waitMs = 0
                    )
                } finally {
                    pending.finish()
                }
            }, "ConduitWidgetOnUpdateSync").start()
        }
    }

    override fun onAppWidgetOptionsChanged(
        context: Context,
        appWidgetManager: AppWidgetManager,
        appWidgetId: Int,
        newOptions: Bundle
    ) {
        super.onAppWidgetOptionsChanged(context, appWidgetManager, appWidgetId, newOptions)
        ConduitWidgetProvider.updateSingleWidget(
            context = context,
            manager = appWidgetManager,
            appWidgetId = appWidgetId,
            defaultSize = defaultSize
        )
    }
}

class ConduitWidgetSmallProvider : BaseConduitWidgetProvider() {
    override val defaultSize: ConduitWidgetSize = ConduitWidgetSize.SMALL
}

class ConduitWidgetLargeProvider : BaseConduitWidgetProvider() {
    override val defaultSize: ConduitWidgetSize = ConduitWidgetSize.LARGE
}

/**
 * Default 4x2 widget provider. Preserves original class name so widgets
 * already pinned on user home screens upgrade seamlessly.
 */
class ConduitWidgetProvider : BaseConduitWidgetProvider() {
    override val defaultSize: ConduitWidgetSize = ConduitWidgetSize.MEDIUM

    companion object {
        const val PREFS_NAME = "conduit_widget_prefs"
        const val KEY_SNAPSHOT_JSON = "snapshot_json"
        const val ACTION_WIDGET_REFRESH = "dev.conduit.action.WIDGET_REFRESH"

        private val ALL_ROW_IDS = intArrayOf(
            R.id.row_0,
            R.id.row_1,
            R.id.row_2,
            R.id.row_3,
            R.id.row_4
        )
        private val ALL_DOT_IDS = intArrayOf(
            R.id.row_0_dot,
            R.id.row_1_dot,
            R.id.row_2_dot,
            R.id.row_3_dot,
            R.id.row_4_dot
        )
        private val ALL_TITLE_IDS = intArrayOf(
            R.id.row_0_title,
            R.id.row_1_title,
            R.id.row_2_title,
            R.id.row_3_title,
            R.id.row_4_title
        )
        private val ALL_BADGE_IDS = intArrayOf(
            R.id.row_0_badge,
            R.id.row_1_badge,
            R.id.row_2_badge,
            R.id.row_3_badge,
            R.id.row_4_badge
        )

        private const val LAUNCH_FLAGS =
            Intent.FLAG_ACTIVITY_NEW_TASK or
                Intent.FLAG_ACTIVITY_CLEAR_TOP or
                Intent.FLAG_ACTIVITY_SINGLE_TOP

        fun updateAllWidgets(context: Context, refreshing: Boolean = false) {
            val manager = AppWidgetManager.getInstance(context)
            val providers = listOf(
                ConduitWidgetSmallProvider::class.java to ConduitWidgetSize.SMALL,
                ConduitWidgetProvider::class.java to ConduitWidgetSize.MEDIUM,
                ConduitWidgetLargeProvider::class.java to ConduitWidgetSize.LARGE,
            )
            for ((cls, size) in providers) {
                val component = ComponentName(context, cls)
                val ids = manager.getAppWidgetIds(component)
                for (id in ids) {
                    updateSingleWidget(context, manager, id, size, refreshing = refreshing)
                }
            }
        }

        private fun resolveEffectiveSize(
            defaultSize: ConduitWidgetSize,
            minWidthDp: Int,
            minHeightDp: Int
        ): ConduitWidgetSize {
            if (minWidthDp > 0 && minWidthDp < 185) {
                return ConduitWidgetSize.SMALL
            }
            if (minHeightDp >= 210) {
                return ConduitWidgetSize.LARGE
            }
            if (minHeightDp in 1..179 && defaultSize == ConduitWidgetSize.LARGE) {
                return ConduitWidgetSize.MEDIUM
            }
            return defaultSize
        }

        internal fun updateSingleWidget(
            context: Context,
            manager: AppWidgetManager,
            appWidgetId: Int,
            defaultSize: ConduitWidgetSize,
            refreshing: Boolean = false
        ) {
            val options = manager.getAppWidgetOptions(appWidgetId)
            val minWidthDp = options.getInt(AppWidgetManager.OPTION_APPWIDGET_MIN_WIDTH, 0)
            val minHeightDp = options.getInt(AppWidgetManager.OPTION_APPWIDGET_MIN_HEIGHT, 0)
            val effectiveSize = resolveEffectiveSize(defaultSize, minWidthDp, minHeightDp)

            val layoutRes = when (effectiveSize) {
                ConduitWidgetSize.SMALL -> R.layout.conduit_widget_small
                ConduitWidgetSize.MEDIUM -> R.layout.conduit_widget
                ConduitWidgetSize.LARGE -> R.layout.conduit_widget_large
            }
            val layoutSlots = when (effectiveSize) {
                ConduitWidgetSize.SMALL -> 1
                ConduitWidgetSize.MEDIUM -> 2
                ConduitWidgetSize.LARGE -> 5
            }

            val views = RemoteViews(context.packageName, layoutRes)
            val prefs = context.getSharedPreferences(PREFS_NAME, Context.MODE_PRIVATE)
            val rawJson = prefs.getString(KEY_SNAPSHOT_JSON, null)

            // Header tap -> conduit://open (unified singleTask flags)
            val openIntent = Intent(
                Intent.ACTION_VIEW,
                Uri.parse("conduit://open"),
                context,
                MainActivity::class.java
            ).apply {
                flags = LAUNCH_FLAGS
            }
            val openPending = PendingIntent.getActivity(
                context,
                appWidgetId * 16,
                openIntent,
                PendingIntent.FLAG_UPDATE_CURRENT or PendingIntent.FLAG_IMMUTABLE
            )
            views.setOnClickPendingIntent(R.id.widget_header, openPending)
            views.setOnClickPendingIntent(R.id.widget_empty_text, openPending)

            // Refresh button -> explicit broadcast to ConduitWidgetProvider (never launches MainActivity!)
            val refreshIntent = Intent(context, ConduitWidgetProvider::class.java).apply {
                action = ACTION_WIDGET_REFRESH
            }
            val refreshPending = PendingIntent.getBroadcast(
                context,
                appWidgetId * 16 + 15,
                refreshIntent,
                PendingIntent.FLAG_UPDATE_CURRENT or PendingIntent.FLAG_IMMUTABLE
            )
            views.setOnClickPendingIntent(R.id.widget_refresh_btn, refreshPending)

            val json = try {
                if (rawJson.isNullOrBlank()) null else JSONObject(rawJson)
            } catch (_: Exception) {
                null
            }

            if (json == null || !json.optBoolean("paired", false)) {
                views.setTextViewText(R.id.widget_host_name, "Conduit")
                views.setTextViewText(R.id.widget_status_label, "未配对 ↗")
                views.setViewVisibility(R.id.widget_refresh_btn, View.GONE)
                views.setTextColor(R.id.widget_status_dot, Color.parseColor("#64748B"))
                if (effectiveSize == ConduitWidgetSize.LARGE) {
                    views.setViewVisibility(R.id.widget_quota_line, View.GONE)
                }
                views.setViewVisibility(R.id.widget_empty_text, View.VISIBLE)
                views.setTextViewText(
                    R.id.widget_empty_text,
                    if (effectiveSize == ConduitWidgetSize.SMALL) "点击连接电脑 →" else "点击连接你的电脑 →"
                )
                for (i in 0 until layoutSlots) {
                    views.setViewVisibility(ALL_ROW_IDS[i], View.GONE)
                }
                manager.updateAppWidget(appWidgetId, views)
                return
            }

            val hostName = json.optString("host_name", "Conduit")
            val connected = json.optBoolean("connected", false)
            val baseStatusLabel = json.optString("status_label", if (connected) "已连接" else "未连接")
            val quotaLine = json.optString("quota_line", "").trim()
            val runningCount = json.optInt("running_count", 0)
            val waitingCount = json.optInt("waiting_approval_count", 0)

            val headerStatus = when {
                refreshing -> "刷新中…"
                !connected -> "未连接"
                effectiveSize == ConduitWidgetSize.SMALL && waitingCount > 0 -> "待审 $waitingCount"
                effectiveSize == ConduitWidgetSize.SMALL && runningCount > 0 -> "运行 $runningCount"
                effectiveSize == ConduitWidgetSize.MEDIUM && waitingCount > 0 -> "$baseStatusLabel · $waitingCount 待审"
                effectiveSize == ConduitWidgetSize.MEDIUM && runningCount > 0 -> "$baseStatusLabel · $runningCount 运行"
                else -> baseStatusLabel
            }

            views.setViewVisibility(R.id.widget_refresh_btn, View.VISIBLE)
            views.setTextViewText(R.id.widget_host_name, hostName)
            views.setTextViewText(R.id.widget_status_label, headerStatus)
            views.setTextColor(
                R.id.widget_status_dot,
                Color.parseColor(if (connected) "#10B981" else "#64748B")
            )

            var hasQuotaLine = false
            if (effectiveSize == ConduitWidgetSize.LARGE) {
                if (quotaLine.isNotEmpty()) {
                    hasQuotaLine = true
                    views.setViewVisibility(R.id.widget_quota_line, View.VISIBLE)
                    views.setTextViewText(R.id.widget_quota_line, quotaLine)
                } else {
                    views.setViewVisibility(R.id.widget_quota_line, View.GONE)
                }
            }

            val maxRows = when (effectiveSize) {
                ConduitWidgetSize.SMALL -> 1
                ConduitWidgetSize.MEDIUM -> 2
                ConduitWidgetSize.LARGE -> if (minHeightDp in 1..299 || hasQuotaLine) 4 else 5
            }

            val sessions = json.optJSONArray("sessions") ?: JSONArray()
            val visibleCount = minOf(sessions.length(), maxRows)

            if (visibleCount == 0) {
                views.setViewVisibility(R.id.widget_empty_text, View.VISIBLE)
                views.setTextViewText(
                    R.id.widget_empty_text,
                    if (effectiveSize == ConduitWidgetSize.SMALL) "暂无活跃会话" else "暂无活跃会话，点击打开 Conduit →"
                )
            } else {
                views.setViewVisibility(R.id.widget_empty_text, View.GONE)
            }

            for (i in 0 until layoutSlots) {
                if (i < visibleCount) {
                    val item = sessions.optJSONObject(i)
                    val sid = item?.optString("session_id", "") ?: ""
                    val title = item?.optString("title", sid) ?: ""
                    val status = item?.optString("status", "idle") ?: "idle"
                    val rawBadge = item?.optString("badge", "") ?: ""
                    val isOfflineStaleRunning = !connected && status == "running"
                    val badge = if (isOfflineStaleRunning) "离线前运行" else rawBadge

                    val (dotColor, badgeColor) = when {
                        isOfflineStaleRunning -> "#64748B" to "#64748B"
                        status == "waiting_approval" -> "#F59E0B" to "#F59E0B"
                        status == "running" -> "#22D3EE" to "#22D3EE"
                        status == "error" -> "#F43F5E" to "#F43F5E"
                        else -> "#64748B" to "#94A3B8"
                    }

                    val bgRes = if (status == "waiting_approval") {
                        R.drawable.widget_item_bg_approval
                    } else {
                        R.drawable.widget_item_bg
                    }

                    views.setViewVisibility(ALL_ROW_IDS[i], View.VISIBLE)
                    views.setInt(ALL_ROW_IDS[i], "setBackgroundResource", bgRes)
                    views.setTextColor(ALL_DOT_IDS[i], Color.parseColor(dotColor))
                    views.setTextViewText(ALL_TITLE_IDS[i], title)
                    views.setTextViewText(ALL_BADGE_IDS[i], badge)
                    views.setTextColor(ALL_BADGE_IDS[i], Color.parseColor(badgeColor))

                    val encodedId = Uri.encode(sid)
                    val rowIntent = Intent(
                        Intent.ACTION_VIEW,
                        Uri.parse("conduit://session/$encodedId"),
                        context,
                        MainActivity::class.java
                    ).apply {
                        flags = LAUNCH_FLAGS
                    }
                    val rowPending = PendingIntent.getActivity(
                        context,
                        appWidgetId * 16 + i + 1,
                        rowIntent,
                        PendingIntent.FLAG_UPDATE_CURRENT or PendingIntent.FLAG_IMMUTABLE
                    )
                    views.setOnClickPendingIntent(ALL_ROW_IDS[i], rowPending)
                } else {
                    views.setViewVisibility(ALL_ROW_IDS[i], View.GONE)
                }
            }

            manager.updateAppWidget(appWidgetId, views)
        }
    }
}
