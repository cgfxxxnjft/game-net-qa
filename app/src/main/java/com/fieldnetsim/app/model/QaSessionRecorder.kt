package com.fieldnetsim.app.model

import android.os.Build
import com.fieldnetsim.app.BuildConfig
import org.json.JSONArray
import org.json.JSONObject
import java.text.SimpleDateFormat
import java.util.Date
import java.util.Locale
import kotlin.math.max
import kotlin.math.roundToInt

/**
 * Aggregated live-monitor telemetry recorded automatically for one preset (or Normal baseline)
 * during live gameplay tests so the tester never has to watch numbers mid-match.
 */
data class PresetTelemetryRecord(
    val presetId: String,
    val presetName: String,
    val durationMs: Long = 0L,
    val samples: Int = 0,
    val udpPpsSum: Double = 0.0,
    val udpPpsPeak: Double = 0.0,
    val udpBytesSum: Long = 0L,
    val udpBytesSamples: Int = 0,
    val tcpPpsSum: Double = 0.0,
    val tcpPpsPeak: Double = 0.0,
    val upKbpsSum: Double = 0.0,
    val downKbpsSum: Double = 0.0,
    val addedDelayAvgSum: Long = 0L,
    val addedDelayPeakMax: Int = 0,
    val packetsUp: Long = 0L,
    val packetsDown: Long = 0L,
    val droppedUp: Long = 0L,
    val droppedDown: Long = 0L,
    val lastUpdatedMs: Long = 0L
) {
    val durationSec: Int get() = (durationMs / 1000L).toInt()
    val avgUdpPps: Double get() = if (samples > 0) udpPpsSum / samples else 0.0
    val avgTcpPps: Double get() = if (samples > 0) tcpPpsSum / samples else 0.0
    val avgUdpBytes: Int get() = if (udpBytesSamples > 0) (udpBytesSum / udpBytesSamples).toInt() else 0
    val avgUpKbps: Double get() = if (samples > 0) upKbpsSum / samples else 0.0
    val avgDownKbps: Double get() = if (samples > 0) downKbpsSum / samples else 0.0
    val avgAddedDelayMs: Int get() = if (samples > 0) (addedDelayAvgSum.toDouble() / samples).roundToInt() else 0
    val totalDropped: Long get() = droppedUp + droppedDown
    val totalPassed: Long get() = packetsUp + packetsDown

    fun compactOneLiner(): String {
        val udpBytesPart = if (avgUdpBytes > 0) " (${avgUdpBytes}B)" else ""
        return "UDP ${avgUdpPps.roundToInt()}/s$udpBytesPart • TCP ${avgTcpPps.roundToInt()}/s • +${avgAddedDelayMs}ms (pk +${addedDelayPeakMax}ms) • Drop $totalDropped"
    }

    fun toJson(): JSONObject = JSONObject().apply {
        put("presetId", presetId)
        put("presetName", presetName)
        put("durationMs", durationMs)
        put("samples", samples)
        put("udpPpsSum", udpPpsSum)
        put("udpPpsPeak", udpPpsPeak)
        put("udpBytesSum", udpBytesSum)
        put("udpBytesSamples", udpBytesSamples)
        put("tcpPpsSum", tcpPpsSum)
        put("tcpPpsPeak", tcpPpsPeak)
        put("upKbpsSum", upKbpsSum)
        put("downKbpsSum", downKbpsSum)
        put("addedDelayAvgSum", addedDelayAvgSum)
        put("addedDelayPeakMax", addedDelayPeakMax)
        put("packetsUp", packetsUp)
        put("packetsDown", packetsDown)
        put("droppedUp", droppedUp)
        put("droppedDown", droppedDown)
        put("lastUpdatedMs", lastUpdatedMs)
    }

    companion object {
        fun fromJson(obj: JSONObject): PresetTelemetryRecord = PresetTelemetryRecord(
            presetId = obj.optString("presetId", "unknown"),
            presetName = obj.optString("presetName", "Unknown"),
            durationMs = obj.optLong("durationMs", 0L),
            samples = obj.optInt("samples", 0),
            udpPpsSum = obj.optDouble("udpPpsSum", 0.0),
            udpPpsPeak = obj.optDouble("udpPpsPeak", 0.0),
            udpBytesSum = obj.optLong("udpBytesSum", 0L),
            udpBytesSamples = obj.optInt("udpBytesSamples", 0),
            tcpPpsSum = obj.optDouble("tcpPpsSum", 0.0),
            tcpPpsPeak = obj.optDouble("tcpPpsPeak", 0.0),
            upKbpsSum = obj.optDouble("upKbpsSum", 0.0),
            downKbpsSum = obj.optDouble("downKbpsSum", 0.0),
            addedDelayAvgSum = obj.optLong("addedDelayAvgSum", 0L),
            addedDelayPeakMax = obj.optInt("addedDelayPeakMax", 0),
            packetsUp = obj.optLong("packetsUp", 0L),
            packetsDown = obj.optLong("packetsDown", 0L),
            droppedUp = obj.optLong("droppedUp", 0L),
            droppedDown = obj.optLong("droppedDown", 0L),
            lastUpdatedMs = obj.optLong("lastUpdatedMs", 0L)
        )
    }
}

/**
 * Thread-safe per-preset live telemetry recorder backed by JSON persistence in SimPrefs.
 */
class QaSessionRecorder(initialRecords: List<PresetTelemetryRecord> = emptyList()) {
    private val lock = Any()
    private val records = LinkedHashMap<String, PresetTelemetryRecord>()
    private var prevStats: EngineStats? = null
    private var prevTimestampMs: Long = 0L

    init {
        initialRecords.forEach { records[it.presetId] = it }
    }

    fun onStatsSample(stats: EngineStats, nowMs: Long = System.currentTimeMillis()): List<PresetTelemetryRecord> {
        synchronized(lock) {
            if (!stats.vpnRunning) {
                prevStats = null
                prevTimestampMs = 0L
                return records.values.toList()
            }

            val key = if (stats.impairmentActive) stats.presetId.ifBlank { "custom" } else "normal"
            val label = if (stats.impairmentActive) stats.presetName.ifBlank { key } else "Normal (Baseline)"

            val dtMs = if (prevTimestampMs > 0L) {
                (nowMs - prevTimestampMs).coerceIn(0L, 2000L)
            } else {
                0L
            }

            val prev = prevStats
            val dUp = if (prev != null && stats.packetsUp >= prev.packetsUp) stats.packetsUp - prev.packetsUp else 0L
            val dDown = if (prev != null && stats.packetsDown >= prev.packetsDown) stats.packetsDown - prev.packetsDown else 0L
            val dDropUp = if (prev != null && stats.packetsDroppedUp >= prev.packetsDroppedUp) stats.packetsDroppedUp - prev.packetsDroppedUp else 0L
            val dDropDown = if (prev != null && stats.packetsDroppedDown >= prev.packetsDroppedDown) stats.packetsDroppedDown - prev.packetsDroppedDown else 0L

            prevStats = stats
            prevTimestampMs = nowMs

            val existing = records[key] ?: PresetTelemetryRecord(presetId = key, presetName = label)
            val updated = existing.copy(
                presetName = label,
                durationMs = existing.durationMs + dtMs,
                samples = existing.samples + 1,
                udpPpsSum = existing.udpPpsSum + stats.udpUpPps,
                udpPpsPeak = max(existing.udpPpsPeak, stats.udpUpPps),
                udpBytesSum = existing.udpBytesSum + if (stats.avgUpPacketBytes > 0) stats.avgUpPacketBytes.toLong() else 0L,
                udpBytesSamples = existing.udpBytesSamples + if (stats.avgUpPacketBytes > 0) 1 else 0,
                tcpPpsSum = existing.tcpPpsSum + stats.tcpUpPps,
                tcpPpsPeak = max(existing.tcpPpsPeak, stats.tcpUpPps),
                upKbpsSum = existing.upKbpsSum + stats.upKbps,
                downKbpsSum = existing.downKbpsSum + stats.downKbps,
                addedDelayAvgSum = existing.addedDelayAvgSum + stats.addedDelayAvgMs.toLong(),
                addedDelayPeakMax = max(existing.addedDelayPeakMax, stats.addedDelayPeakMs),
                packetsUp = existing.packetsUp + dUp,
                packetsDown = existing.packetsDown + dDown,
                droppedUp = existing.droppedUp + dDropUp,
                droppedDown = existing.droppedDown + dDropDown,
                lastUpdatedMs = nowMs
            )
            records[key] = updated
            return records.values.toList()
        }
    }

    fun resetTrackingAnchor() {
        synchronized(lock) {
            prevStats = null
            prevTimestampMs = 0L
        }
    }

    fun clearAll(): List<PresetTelemetryRecord> {
        synchronized(lock) {
            records.clear()
            prevStats = null
            prevTimestampMs = 0L
            return emptyList()
        }
    }

    fun snapshot(): List<PresetTelemetryRecord> = synchronized(lock) {
        records.values.toList()
    }

    companion object {
        fun encodeRecords(list: List<PresetTelemetryRecord>): String {
            val arr = JSONArray()
            list.forEach { arr.put(it.toJson()) }
            return arr.toString()
        }

        fun decodeRecords(raw: String?): List<PresetTelemetryRecord> {
            if (raw.isNullOrBlank()) return emptyList()
            return runCatching {
                val arr = JSONArray(raw)
                val out = mutableListOf<PresetTelemetryRecord>()
                for (i in 0 until arr.length()) {
                    val item = arr.optJSONObject(i) ?: continue
                    out += PresetTelemetryRecord.fromJson(item)
                }
                out
            }.getOrElse { emptyList() }
        }

        fun formatShareableReport(
            records: List<PresetTelemetryRecord>,
            packLabel: String?,
            deviceLabel: String = "${Build.MANUFACTURER} ${Build.MODEL}"
        ): String {
            val ts = SimpleDateFormat("yyyy-MM-dd HH:mm", Locale.US).format(Date())
            val sb = StringBuilder()
            sb.appendLine("=== GameNet QA Report (v${BuildConfig.VERSION_NAME}) ===")
            sb.appendLine("Device: $deviceLabel | Time: $ts")
            if (!packLabel.isNullOrBlank()) {
                sb.appendLine("AI Pack: $packLabel")
            }
            if (records.isEmpty()) {
                sb.appendLine("No presets recorded yet. Start Engine and run a preset first.")
                return sb.toString().trim()
            }
            sb.appendLine()
            records.forEachIndexed { idx, rec ->
                val udpInfo = if (rec.avgUdpBytes > 0) {
                    "${rec.avgUdpPps.roundToInt()}/s (pk ${rec.udpPpsPeak.roundToInt()}/s, ${rec.avgUdpBytes}B)"
                } else {
                    "${rec.avgUdpPps.roundToInt()}/s (pk ${rec.udpPpsPeak.roundToInt()}/s)"
                }
                sb.appendLine("${idx + 1}. ${rec.presetName} [${rec.presetId}] — ${rec.durationSec}s")
                sb.appendLine("   UDP Up: $udpInfo | TCP Up: ${rec.avgTcpPps.roundToInt()}/s (pk ${rec.tcpPpsPeak.roundToInt()}/s)")
                sb.appendLine("   Added Ping: +${rec.avgAddedDelayMs}ms avg / +${rec.addedDelayPeakMax}ms peak")
                sb.appendLine("   Speed: ${formatKbps(rec.avgUpKbps)} up / ${formatKbps(rec.avgDownKbps)} down | Passed: ${rec.totalPassed} | Dropped: ${rec.droppedUp} up / ${rec.droppedDown} down")
            }
            return sb.toString().trim()
        }
    }
}
