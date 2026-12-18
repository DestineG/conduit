package dev.conduit.conduit_mobile

import android.content.ActivityNotFoundException
import io.flutter.plugin.common.BinaryMessenger
import io.flutter.plugin.common.MethodChannel
import java.io.IOException
import java.util.concurrent.Executors
import java.util.concurrent.atomic.AtomicBoolean

internal class FileTransferChannel(private val activity: MainActivity) {
    companion object {
        val executor = Executors.newSingleThreadExecutor()
    }

    fun register(messenger: BinaryMessenger) {
        MethodChannel(messenger, "dev.conduit/file_transfer").setMethodCallHandler { call, result ->
            val replied = AtomicBoolean(false)
            fun reply(send: () -> Unit) {
                if (replied.compareAndSet(false, true)) activity.runOnUiThread { send() }
            }
            val share = call.method == "shareFile"
            val context = activity.applicationContext
            executor.execute {
                try {
                    if (call.method == "getDownloadCacheDir") {
                        val path = TransferFilePolicy.root(context, "conduit_downloads").canonicalPath
                        reply { result.success(path) }
                    } else if (share || call.method == "saveFile") {
                        val source = TransferFilePolicy.source(context,
                            call.argument<String>("source_path").orEmpty(),
                            call.argument<Number>("expected_size")?.toLong() ?: -1L)
                        val name = TransferFilePolicy.safeName(call.argument<String>("filename").orEmpty())
                        val mime = TransferFilePolicy.mime(name, call.argument<String>("mime_type").orEmpty(), share)
                        if (share) {
                            val uri = SystemShare.stage(context, source, name)
                            reply {
                                val response = try {
                                    SystemShare.launch(activity, uri, name, mime)
                                    mapOf("ok" to true, "chooser_launched" to true)
                                } catch (e: Exception) {
                                    failure(e)
                                }
                                result.success(response)
                            }
                        } else {
                            val saved = DownloadPublisher(context).save(source, name, mime)
                            reply { result.success(saved) }
                        }
                    } else reply { result.notImplemented() }
                } catch (e: Exception) {
                    if (call.method == "getDownloadCacheDir") {
                        reply { result.error("CACHE_UNAVAILABLE", "无法访问下载缓存", null) }
                    } else reply { result.success(failure(e)) }
                }
            }
        }
    }

    private fun failure(error: Exception): Map<String, Any> {
        val (code, message) = when (error) {
            is ActivityGone -> "ACTIVITY_GONE" to "请返回 Conduit 后再分享"
            is InvalidSource -> "INVALID_SOURCE" to "文件已失效或不在允许的缓存目录中"
            is IllegalArgumentException -> "PROVIDER_CONFIG" to "文件提供程序配置异常"
            is SecurityException -> "PERMISSION_DENIED" to "系统拒绝了文件访问请求"
            is ActivityNotFoundException -> "NO_HANDLER" to "无法打开分享面板，请检查可用应用"
            is IOException -> "WRITE_FAILED" to "文件读写失败，请检查存储空间"
            else -> "TRANSFER_FAILED" to "文件传输失败，请稍后重试"
        }
        return mapOf("ok" to false, "chooser_launched" to false, "cancelled" to false,
            "error_code" to code, "error_message" to message)
    }
}
