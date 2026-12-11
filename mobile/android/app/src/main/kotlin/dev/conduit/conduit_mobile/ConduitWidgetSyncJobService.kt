package dev.conduit.conduit_mobile

import android.app.job.JobInfo
import android.app.job.JobParameters
import android.app.job.JobScheduler
import android.app.job.JobService
import android.content.ComponentName
import android.content.Context
import android.os.PersistableBundle
import java.net.HttpURLConnection
import java.util.concurrent.atomic.AtomicReference

/**
 * Tier-2 native JobScheduler follow-up chain (0 third-party dependencies).
 * Scheduled ONLY when KeepAlive is OFF, app is backgrounded, and a session is
 * actively running (`45s -> 2m -> 5m -> 15m`). Cancels immediately once idle,
 * offline, foregrounded, or KeepAlive is enabled (0 battery when idle).
 */
class ConduitWidgetSyncJobService : JobService() {
    private val activeConn = AtomicReference<HttpURLConnection?>(null)
    @Volatile
    private var cancelled = false

    override fun onStartJob(params: JobParameters): Boolean {
        val appCtx = applicationContext
        if (ConduitWidgetSyncer.isKeepAliveEnabled(appCtx) ||
            ConduitWidgetSyncer.isAppInForeground(appCtx) ||
            !ConduitWidgetSyncer.isConfigured(appCtx)
        ) {
            return false
        }

        val step = params.extras.getInt(EXTRA_STEP, 0)
        cancelled = false
        Thread({
            try {
                val res = ConduitWidgetSyncer.fetchOnce(
                    context = appCtx,
                    afterDigest = "",
                    waitMs = 0,
                    activeConnectionHolder = activeConn,
                    isCancelled = {
                        cancelled ||
                            ConduitWidgetSyncer.isAppInForeground(appCtx) ||
                            ConduitWidgetSyncer.isKeepAliveEnabled(appCtx)
                    }
                )
                if (!cancelled &&
                    res.ok &&
                    res.runningCount > 0 &&
                    step + 1 < BACKOFF_DELAYS_MS.size &&
                    !ConduitWidgetSyncer.isKeepAliveEnabled(appCtx) &&
                    !ConduitWidgetSyncer.isAppInForeground(appCtx)
                ) {
                    scheduleNext(appCtx, step + 1)
                }
            } finally {
                jobFinished(params, false)
            }
        }, "ConduitWidgetSyncJob").start()
        return true
    }

    override fun onStopJob(params: JobParameters): Boolean {
        cancelled = true
        try {
            activeConn.getAndSet(null)?.disconnect()
        } catch (_: Exception) {
        }
        return false
    }

    companion object {
        private const val JOB_ID = 42010
        private const val EXTRA_STEP = "step"
        private val BACKOFF_DELAYS_MS = longArrayOf(
            45_000L,
            120_000L,
            300_000L,
            900_000L
        )

        fun scheduleNext(context: Context, step: Int) {
            if (step < 0 || step >= BACKOFF_DELAYS_MS.size) return
            val appCtx = context.applicationContext
            if (ConduitWidgetSyncer.isKeepAliveEnabled(appCtx) ||
                ConduitWidgetSyncer.isAppInForeground(appCtx)
            ) {
                return
            }
            val scheduler = appCtx.getSystemService(Context.JOB_SCHEDULER_SERVICE) as? JobScheduler
                ?: return
            val extras = PersistableBundle().apply { putInt(EXTRA_STEP, step) }
            val info = JobInfo.Builder(
                JOB_ID,
                ComponentName(appCtx, ConduitWidgetSyncJobService::class.java)
            )
                .setRequiredNetworkType(JobInfo.NETWORK_TYPE_ANY)
                .setMinimumLatency(BACKOFF_DELAYS_MS[step])
                .setOverrideDeadline(BACKOFF_DELAYS_MS[step] + 60_000L)
                .setExtras(extras)
                .build()
            try {
                scheduler.schedule(info)
            } catch (_: Exception) {
            }
        }

        fun cancel(context: Context) {
            val scheduler = context.applicationContext
                .getSystemService(Context.JOB_SCHEDULER_SERVICE) as? JobScheduler ?: return
            try {
                scheduler.cancel(JOB_ID)
            } catch (_: Exception) {
            }
        }
    }
}
