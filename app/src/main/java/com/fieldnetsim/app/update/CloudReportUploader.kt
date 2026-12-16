package com.fieldnetsim.app.update

import com.fieldnetsim.app.BuildConfig
import org.json.JSONObject
import java.io.OutputStreamWriter
import java.net.HttpURLConnection
import java.net.URL

data class CloudSendResult(
    val ok: Boolean,
    val message: String,
    val commentUrl: String? = null
)

/**
 * 1-tap direct uploader that posts the formatted GameNet QA Report directly as a comment
 * on GitHub Issue #1 of cgfxxxnjft/game-net-qa so the AI can read it in 1 second
 * without manual phone -> Chromebook -> chat copy-paste!
 *
 * Security: The user's Fine-Grained Token (scoped ONLY to Issues Read/Write on game-net-qa)
 * is stored strictly in local device SharedPreferences and never committed to git or baked into the APK.
 */
object CloudReportUploader {
    const val DEFAULT_ISSUE_API_URL =
        "https://api.github.com/repos/cgfxxxnjft/game-net-qa/issues/1/comments"

    fun uploadReportToGitHub(reportText: String, token: String): CloudSendResult {
        val cleanToken = token.trim()
        if (cleanToken.isEmpty()) {
            return CloudSendResult(
                ok = false,
                message = "Add your GitHub token once in the QA Report card to enable 1-tap Send to AI."
            )
        }
        val bodyText = "```text\n$reportText\n```"
        val payload = JSONObject().apply {
            put("body", bodyText)
        }.toString()

        var conn: HttpURLConnection? = null
        return try {
            conn = (URL(DEFAULT_ISSUE_API_URL).openConnection() as HttpURLConnection).apply {
                requestMethod = "POST"
                connectTimeout = 10_000
                readTimeout = 15_000
                doOutput = true
                setRequestProperty("Accept", "application/vnd.github+json")
                setRequestProperty("Authorization", "Bearer $cleanToken")
                setRequestProperty("X-GitHub-Api-Version", "2022-11-28")
                setRequestProperty("Content-Type", "application/json; charset=utf-8")
                setRequestProperty("User-Agent", "GameNetQA/${BuildConfig.VERSION_NAME}")
            }
            OutputStreamWriter(conn.outputStream, Charsets.UTF_8).use { writer ->
                writer.write(payload)
                writer.flush()
            }
            val code = conn.responseCode
            val stream = if (code in 200..299) conn.inputStream else conn.errorStream
            val respBody = stream?.bufferedReader()?.use { it.readText() }.orEmpty()
            if (code in 200..299) {
                val url = runCatching { JSONObject(respBody).optString("html_url", "") }
                    .getOrNull()
                    ?.takeIf { it.isNotBlank() }
                CloudSendResult(
                    ok = true,
                    message = "Sent to AI ✓ — just say 'check report' in chat!",
                    commentUrl = url
                )
            } else {
                val errDetail = runCatching { JSONObject(respBody).optString("message", "") }
                    .getOrNull()
                    ?.takeIf { it.isNotBlank() }
                    ?: "HTTP $code"
                CloudSendResult(
                    ok = false,
                    message = "Send failed ($code): $errDetail"
                )
            }
        } catch (e: Exception) {
            CloudSendResult(
                ok = false,
                message = "Send failed: ${e.message ?: "Network error"}"
            )
        } finally {
            conn?.disconnect()
        }
    }
}
