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
 * Live independent phone & network health snapshot sampled outside GameNet QA's VPN.
 */
data class LiveDeviceHealth(
    val localPingMs: Int = -1,    // Direct RTT to 1.1.1.1:443 (local ISP health)
    val euPingMs: Int = -1,       // Direct NA->EU RTT to Frankfurt AWS (transatlantic health)
    val tempC: Double = 0.0,      // Samsung A15 battery/chassis temp in Celsius
    val thermalStatus: Int = -1,  // Android PowerManager.currentThermalStatus (0=NONE, 1=LIGHT, 2=MOD, 3=SEV, 4+=CRIT)
    val availRamMb: Int = -1      // Free/available Android RAM in MB (exposes memory pressure / GC pauses)
)

/**
 * Aggregated live-monitor telemetry recorded automatically for one preset (or Normal baseline)
 * during live gameplay tests, including Packet-Size X-Ray buckets and top UDP destination port.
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
    val tcpBytesSum: Long = 0L,
    val tcpBytesSamples: Int = 0,
    val upKbpsSum: Double = 0.0,
    val downKbpsSum: Double = 0.0,
    val addedDelayAvgSum: Long = 0L,
    val addedDelayPeakMax: Int = 0,
    val packetsUp: Long = 0L,
    val packetsDown: Long = 0L,
    val droppedUp: Long = 0L,
    val droppedDown: Long = 0L,
    val udpSizeMicro: Long = 0L,
    val udpSizeSub52: Long = 0L,
    val udpSizeSub60: Long = 0L,
    val udpSizeTiny: Long = 0L,
    val udpSizeSmall: Long = 0L,
    val udpSizeMed: Long = 0L,
    val udpSizeLarge: Long = 0L,
    val exactUpByteSizes: String = "",
    val exactDownByteSizes: String = "",
    val quietUpByteSizes: String = "",
    val fightUpByteSizes: String = "",
    val echoByteSizes: String = "",
    val topUdpPort: Int = 0,
    val lastUpdatedMs: Long = 0L,
    val packName: String = ""
) {
    val durationSec: Int get() = (durationMs / 1000L).toInt()
    val avgUdpPps: Double get() = if (samples > 0) udpPpsSum / samples else 0.0
    val avgTcpPps: Double get() = if (samples > 0) tcpPpsSum / samples else 0.0
    val avgUdpBytes: Int get() = if (udpBytesSamples > 0) (udpBytesSum / udpBytesSamples).toInt() else 0
    val avgTcpBytes: Int get() = if (tcpBytesSamples > 0) (tcpBytesSum / tcpBytesSamples).toInt() else 0
    val avgUpKbps: Double get() = if (samples > 0) upKbpsSum / samples else 0.0
    val avgDownKbps: Double get() = if (samples > 0) downKbpsSum / samples else 0.0
    val avgAddedDelayMs: Int get() = if (samples > 0) (addedDelayAvgSum.toDouble() / samples).roundToInt() else 0
    val totalDropped: Long get() = droppedUp + droppedDown
    val totalPassed: Long get() = packetsUp + packetsDown
    val totalSizedUdp: Long get() = udpSizeTiny + udpSizeSmall + udpSizeMed + udpSizeLarge

    fun compactOneLiner(): String {
        val udpBytesPart = if (avgUdpBytes > 0) " (${avgUdpBytes}B)" else ""
        return "UDP ${avgUdpPps.roundToInt()}/s$udpBytesPart • +${avgAddedDelayMs}ms (pk +${addedDelayPeakMax}ms) • Drop $totalDropped"
    }

    fun xRaySummary(): String? {
        val tot = totalSizedUdp
        if (tot <= 0L) return null
        val pTiny = ((udpSizeTiny * 100.0) / tot).roundToInt()
        val pSmall = ((udpSizeSmall * 100.0) / tot).roundToInt()
        val pMed = ((udpSizeMed * 100.0) / tot).roundToInt()
        val pLarge = ((udpSizeLarge * 100.0) / tot).roundToInt()
        val subTot = udpSizeMicro + udpSizeSub52 + udpSizeSub60
        val subPart = if (subTot > 0L) {
            val pMic = ((udpSizeMicro * 100.0) / tot).roundToInt()
            val p51 = ((udpSizeSub52 * 100.0) / tot).roundToInt()
            val p59 = ((udpSizeSub60 * 100.0) / tot).roundToInt()
            " [<42B $pMic% / 42-51B $p51% / 52-59B $p59%]"
        } else {
            ""
        }
        return "UDP Sizes: <60B $pTiny% (${udpSizeTiny})$subPart | 60-84B $pSmall% (${udpSizeSmall}) | 85-130B $pMed% (${udpSizeMed}) | >130B $pLarge% (${udpSizeLarge})"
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
        put("tcpBytesSum", tcpBytesSum)
        put("tcpBytesSamples", tcpBytesSamples)
        put("upKbpsSum", upKbpsSum)
        put("downKbpsSum", downKbpsSum)
        put("addedDelayAvgSum", addedDelayAvgSum)
        put("addedDelayPeakMax", addedDelayPeakMax)
        put("packetsUp", packetsUp)
        put("packetsDown", packetsDown)
        put("droppedUp", droppedUp)
        put("droppedDown", droppedDown)
        put("udpSizeMicro", udpSizeMicro)
        put("udpSizeSub52", udpSizeSub52)
        put("udpSizeSub60", udpSizeSub60)
        put("udpSizeTiny", udpSizeTiny)
        put("udpSizeSmall", udpSizeSmall)
        put("udpSizeMed", udpSizeMed)
        put("udpSizeLarge", udpSizeLarge)
        put("exactUpByteSizes", exactUpByteSizes)
        put("exactDownByteSizes", exactDownByteSizes)
        put("quietUpByteSizes", quietUpByteSizes)
        put("fightUpByteSizes", fightUpByteSizes)
        put("echoByteSizes", echoByteSizes)
        put("topUdpPort", 0)
        put("lastUpdatedMs", lastUpdatedMs)
        put("packName", packName)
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
            tcpBytesSum = obj.optLong("tcpBytesSum", 0L),
            tcpBytesSamples = obj.optInt("tcpBytesSamples", 0),
            upKbpsSum = obj.optDouble("upKbpsSum", 0.0),
            downKbpsSum = obj.optDouble("downKbpsSum", 0.0),
            addedDelayAvgSum = obj.optLong("addedDelayAvgSum", 0L),
            addedDelayPeakMax = obj.optInt("addedDelayPeakMax", 0),
            packetsUp = obj.optLong("packetsUp", 0L),
            packetsDown = obj.optLong("packetsDown", 0L),
            droppedUp = obj.optLong("droppedUp", 0L),
            droppedDown = obj.optLong("droppedDown", 0L),
            udpSizeMicro = obj.optLong("udpSizeMicro", 0L),
            udpSizeSub52 = obj.optLong("udpSizeSub52", 0L),
            udpSizeSub60 = obj.optLong("udpSizeSub60", 0L),
            udpSizeTiny = obj.optLong("udpSizeTiny", 0L),
            udpSizeSmall = obj.optLong("udpSizeSmall", 0L),
            udpSizeMed = obj.optLong("udpSizeMed", 0L),
            udpSizeLarge = obj.optLong("udpSizeLarge", 0L),
            exactUpByteSizes = obj.optString("exactUpByteSizes", ""),
            exactDownByteSizes = obj.optString("exactDownByteSizes", ""),
            quietUpByteSizes = obj.optString("quietUpByteSizes", ""),
            fightUpByteSizes = obj.optString("fightUpByteSizes", ""),
            echoByteSizes = obj.optString("echoByteSizes", ""),
            topUdpPort = 0,
            lastUpdatedMs = obj.optLong("lastUpdatedMs", 0L),
            packName = obj.optString("packName", "")
        )
    }
}

/**
 * Chronological record of each individual preset switch segment so AI can see
 * exact switch order and duration during live matches.
 */
data class SwitchTimelineEvent(
    val startTimeMs: Long,
    val presetId: String,
    val presetName: String,
    val durationMs: Long = 0L,
    val samples: Int = 0,
    val udpPpsSum: Double = 0.0,
    val addedDelayAvgSum: Long = 0L,
    val addedDelayPeakMax: Int = 0,
    val droppedUp: Long = 0L
) {
    val durationSec: Int get() = (durationMs / 1000L).toInt()
    val avgUdpPps: Int get() = if (samples > 0) (udpPpsSum / samples).roundToInt() else 0
    val avgAddedDelayMs: Int get() = if (samples > 0) (addedDelayAvgSum.toDouble() / samples).roundToInt() else 0

    fun toJson(): JSONObject = JSONObject().apply {
        put("startTimeMs", startTimeMs)
        put("presetId", presetId)
        put("presetName", presetName)
        put("durationMs", durationMs)
        put("samples", samples)
        put("udpPpsSum", udpPpsSum)
        put("addedDelayAvgSum", addedDelayAvgSum)
        put("addedDelayPeakMax", addedDelayPeakMax)
        put("droppedUp", droppedUp)
    }

    companion object {
        fun fromJson(obj: JSONObject): SwitchTimelineEvent = SwitchTimelineEvent(
            startTimeMs = obj.optLong("startTimeMs", 0L),
            presetId = obj.optString("presetId", "unknown"),
            presetName = obj.optString("presetName", "Unknown"),
            durationMs = obj.optLong("durationMs", 0L),
            samples = obj.optInt("samples", 0),
            udpPpsSum = obj.optDouble("udpPpsSum", 0.0),
            addedDelayAvgSum = obj.optLong("addedDelayAvgSum", 0L),
            addedDelayPeakMax = obj.optInt("addedDelayPeakMax", 0),
            droppedUp = obj.optLong("droppedUp", 0L)
        )
    }
}

/**
 * Forensic 10-second slice OR user-tapped event marker ("WORKED" / "MELTED") capturing
 * exact Upload/Download UDP rates, drops/sec, real ISP & EU ping, A15 phone temp, and anonymized server tag.
 */
data class ForensicEntry(
    val timeMs: Long,
    val kind: String, // "SLICE", "WORKED", "MELTED"
    val presetName: String,
    val upUdpPps: Int,
    val downUdpPps: Int,
    val dropPerSec: Double,
    val downKbps: Int,
    val addedDelayAvgMs: Int,
    val tinyPct: Int,
    val localPingMs: Int,
    val euPingMs: Int,
    val tempC: Double,
    val serverEndpoint: String,
    val rollingLoss30s: Double = 0.0,
    val rollingLoss60s: Double = 0.0,
    val cooling: Boolean = false,
    val morphPhase: Int = 0,
    val combatGear: Int = 0,
    val serverScalePct: Int = 100,
    val schedLagPeakMs: Int = 0,
    val thermalStatus: Int = -1,
    val availRamMb: Int = -1,
    val topUpBytes10s: String = "",
    val upGapP50Ms: Int = 0,
    val upGapP95Ms: Int = 0,
    val downGapP50Ms: Int = 0,
    val downGapP95Ms: Int = 0,
    val outUpGapP50Ms: Int = 0,
    val outUpGapP95Ms: Int = 0,
    val outUpMaxHoleMs: Int = 0,
    val outUpClumpPerSec: Double = 0.0,
    val topDownBytes10s: String = "",
    val recent5sFight: String = "",
    val fightStrip3s: String = "",
    val fightStripMaxCleanMs: Int = 0,
    val downDropPerSec: Double = 0.0,
    val outDownGapP95Ms: Int = 0,
    val outDownMaxHoleMs: Int = 0,
    val downSizeBands10s: String = "",
    val upDropMovPerSec: Double = 0.0,
    val upDropActPerSec: Double = 0.0,
    val activePhaseTag: String = "",
    val echoRttMs: Int = 0,
    val srvReactDeltaPct: Int = 0
) {
    fun toJson(): JSONObject = JSONObject().apply {
        put("timeMs", timeMs)
        put("kind", kind)
        put("presetName", presetName)
        put("upUdpPps", upUdpPps)
        put("downUdpPps", downUdpPps)
        put("dropPerSec", dropPerSec)
        put("downKbps", downKbps)
        put("addedDelayAvgMs", addedDelayAvgMs)
        put("tinyPct", tinyPct)
        put("localPingMs", localPingMs)
        put("euPingMs", euPingMs)
        put("tempC", tempC)
        put("serverEndpoint", serverEndpoint)
        put("rollingLoss30s", rollingLoss30s)
        put("rollingLoss60s", rollingLoss60s)
        put("cooling", cooling)
        put("morphPhase", morphPhase)
        put("combatGear", combatGear)
        put("serverScalePct", serverScalePct)
        put("schedLagPeakMs", schedLagPeakMs)
        put("thermalStatus", thermalStatus)
        put("availRamMb", availRamMb)
        put("topUpBytes10s", topUpBytes10s)
        put("upGapP50Ms", upGapP50Ms)
        put("upGapP95Ms", upGapP95Ms)
        put("downGapP50Ms", downGapP50Ms)
        put("downGapP95Ms", downGapP95Ms)
        put("outUpGapP50Ms", outUpGapP50Ms)
        put("outUpGapP95Ms", outUpGapP95Ms)
        put("outUpMaxHoleMs", outUpMaxHoleMs)
        put("outUpClumpPerSec", outUpClumpPerSec)
        put("topDownBytes10s", topDownBytes10s)
        put("recent5sFight", recent5sFight)
        put("fightStrip3s", fightStrip3s)
        put("fightStripMaxCleanMs", fightStripMaxCleanMs)
        put("downDropPerSec", downDropPerSec)
        put("outDownGapP95Ms", outDownGapP95Ms)
        put("outDownMaxHoleMs", outDownMaxHoleMs)
        put("downSizeBands10s", downSizeBands10s)
        put("upDropMovPerSec", upDropMovPerSec)
        put("upDropActPerSec", upDropActPerSec)
        put("activePhaseTag", activePhaseTag)
        put("echoRttMs", echoRttMs)
        put("srvReactDeltaPct", srvReactDeltaPct)
    }

    companion object {
        fun fromJson(obj: JSONObject): ForensicEntry = ForensicEntry(
            timeMs = obj.optLong("timeMs", 0L),
            kind = obj.optString("kind", "SLICE"),
            presetName = obj.optString("presetName", "Normal"),
            upUdpPps = obj.optInt("upUdpPps", 0),
            downUdpPps = obj.optInt("downUdpPps", 0),
            dropPerSec = obj.optDouble("dropPerSec", 0.0),
            downKbps = obj.optInt("downKbps", 0),
            addedDelayAvgMs = obj.optInt("addedDelayAvgMs", 0),
            tinyPct = obj.optInt("tinyPct", 0),
            localPingMs = obj.optInt("localPingMs", -1),
            euPingMs = obj.optInt("euPingMs", -1),
            tempC = obj.optDouble("tempC", 0.0),
            serverEndpoint = obj.optString("serverEndpoint", ""),
            rollingLoss30s = obj.optDouble("rollingLoss30s", 0.0),
            rollingLoss60s = obj.optDouble("rollingLoss60s", 0.0),
            cooling = obj.optBoolean("cooling", false),
            morphPhase = obj.optInt("morphPhase", 0),
            combatGear = obj.optInt("combatGear", 0),
            serverScalePct = obj.optInt("serverScalePct", 100),
            schedLagPeakMs = obj.optInt("schedLagPeakMs", 0),
            thermalStatus = obj.optInt("thermalStatus", -1),
            availRamMb = obj.optInt("availRamMb", -1),
            topUpBytes10s = obj.optString("topUpBytes10s", ""),
            upGapP50Ms = obj.optInt("upGapP50Ms", 0),
            upGapP95Ms = obj.optInt("upGapP95Ms", 0),
            downGapP50Ms = obj.optInt("downGapP50Ms", 0),
            downGapP95Ms = obj.optInt("downGapP95Ms", 0),
            outUpGapP50Ms = obj.optInt("outUpGapP50Ms", 0),
            outUpGapP95Ms = obj.optInt("outUpGapP95Ms", 0),
            outUpMaxHoleMs = obj.optInt("outUpMaxHoleMs", 0),
            outUpClumpPerSec = obj.optDouble("outUpClumpPerSec", 0.0),
            topDownBytes10s = obj.optString("topDownBytes10s", ""),
            recent5sFight = obj.optString("recent5sFight", ""),
            fightStrip3s = obj.optString("fightStrip3s", ""),
            fightStripMaxCleanMs = obj.optInt("fightStripMaxCleanMs", 0),
            downDropPerSec = obj.optDouble("downDropPerSec", 0.0),
            outDownGapP95Ms = obj.optInt("outDownGapP95Ms", 0),
            outDownMaxHoleMs = obj.optInt("outDownMaxHoleMs", 0),
            downSizeBands10s = obj.optString("downSizeBands10s", ""),
            upDropMovPerSec = obj.optDouble("upDropMovPerSec", 0.0),
            upDropActPerSec = obj.optDouble("upDropActPerSec", 0.0),
            activePhaseTag = obj.optString("activePhaseTag", ""),
            echoRttMs = obj.optInt("echoRttMs", 0),
            srvReactDeltaPct = obj.optInt("srvReactDeltaPct", 0)
        )
    }
}

/**
 * Thread-safe per-preset live telemetry + chronological switch timeline + 10s forensic slice recorder.
 */
class QaSessionRecorder(
    initialRecords: List<PresetTelemetryRecord> = emptyList(),
    initialTimeline: List<SwitchTimelineEvent> = emptyList(),
    initialForensics: List<ForensicEntry> = emptyList()
) {
    private val lock = Any()
    private val records = LinkedHashMap<String, PresetTelemetryRecord>()
    private val timeline = ArrayDeque<SwitchTimelineEvent>()
    private val forensics = ArrayDeque<ForensicEntry>()
    // Privacy lock (v1.3.7): map real server endpoints in memory to anonymous local tags (#1, #2, #3...)
    // so zero real game server IPs or ports are ever saved or sent to GitHub!
    private val serverAliases = LinkedHashMap<String, String>()
    private val usedServerAliasNums = HashSet<Int>()
    private var nextServerAliasNum = 1

    private var prevStats: EngineStats? = null
    private var prevTimestampMs: Long = 0L
    private var lastActiveKey: String? = null

    // 10-second rolling forensic slice accumulators
    private var sliceStartMs: Long = 0L
    private var sliceSamples: Int = 0
    private var sliceUpPpsSum: Double = 0.0
    private var sliceDownPpsSum: Double = 0.0
    private var sliceDownKbpsSum: Double = 0.0
    private var sliceAddedMsSum: Long = 0L
    private var sliceDropsUp: Long = 0L
    private var sliceTiny: Long = 0L
    private var sliceTotalSized: Long = 0L
    private var sliceSchedLagMax: Int = 0

    private fun recordKey(presetId: String, packName: String): String {
        val cleanPack = packName.trim()
        return if (presetId != "normal" && cleanPack.isNotBlank()) "$cleanPack::$presetId" else presetId
    }

    init {
        initialRecords.forEach { records[recordKey(it.presetId, it.packName)] = it }
        initialTimeline.takeLast(MAX_TIMELINE_EVENTS).forEach { timeline.addLast(it) }
        val loadedForensics = initialForensics.takeLast(MAX_FORENSIC_ENTRIES)
        loadedForensics.forEach { entry ->
            val ep = entry.serverEndpoint.trim()
            if (ep.startsWith("#") && ep.length > 1) {
                ep.substring(1).toIntOrNull()?.let { usedServerAliasNums.add(it) }
            }
        }
        loadedForensics.forEach { entry ->
            forensics.addLast(entry.copy(serverEndpoint = anonymizeServerLocked(entry.serverEndpoint)))
        }
    }

    private fun anonymizeServerLocked(raw: String): String {
        val cleaned = raw.trim()
        if (cleaned.isBlank()) return ""
        if (cleaned.startsWith("#") && cleaned.length > 1 && cleaned.substring(1).all { it.isDigit() }) {
            cleaned.substring(1).toIntOrNull()?.let { usedServerAliasNums.add(it) }
            return cleaned
        }
        return serverAliases.getOrPut(cleaned) {
            while (usedServerAliasNums.contains(nextServerAliasNum)) nextServerAliasNum++
            val tag = "#$nextServerAliasNum"
            usedServerAliasNums.add(nextServerAliasNum)
            nextServerAliasNum++
            tag
        }
    }

    fun onStatsSample(
        stats: EngineStats,
        nowMs: Long = System.currentTimeMillis(),
        health: LiveDeviceHealth = LiveDeviceHealth(),
        packName: String = ""
    ): List<PresetTelemetryRecord> {
        synchronized(lock) {
            if (!stats.vpnRunning) {
                resetTrackingLocked()
                return records.values.toList()
            }

            val rawPresetId = if (stats.impairmentActive) stats.presetId.ifBlank { "custom" } else "normal"
            val cleanPack = if (stats.impairmentActive) packName.trim() else ""
            val key = recordKey(rawPresetId, cleanPack)
            val label = if (stats.impairmentActive) stats.presetName.ifBlank { rawPresetId } else "Normal (Baseline)"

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
            val dMicro = if (prev != null && stats.udpSizeMicro >= prev.udpSizeMicro) stats.udpSizeMicro - prev.udpSizeMicro else 0L
            val dSub52 = if (prev != null && stats.udpSizeSub52 >= prev.udpSizeSub52) stats.udpSizeSub52 - prev.udpSizeSub52 else 0L
            val dSub60 = if (prev != null && stats.udpSizeSub60 >= prev.udpSizeSub60) stats.udpSizeSub60 - prev.udpSizeSub60 else 0L
            val dTiny = if (prev != null && stats.udpSizeTiny >= prev.udpSizeTiny) stats.udpSizeTiny - prev.udpSizeTiny else 0L
            val dSmall = if (prev != null && stats.udpSizeSmall >= prev.udpSizeSmall) stats.udpSizeSmall - prev.udpSizeSmall else 0L
            val dMed = if (prev != null && stats.udpSizeMed >= prev.udpSizeMed) stats.udpSizeMed - prev.udpSizeMed else 0L
            val dLarge = if (prev != null && stats.udpSizeLarge >= prev.udpSizeLarge) stats.udpSizeLarge - prev.udpSizeLarge else 0L

            prevStats = stats
            prevTimestampMs = nowMs

            // Fix v1.3.8: Prevent cross-preset bleed (e.g. "Normal: Drop 5") when ApplyConfig fires an immediate
            // switch broadcast (<=300ms) or switches to Normal (which has 0% drops). Credit those trailing deltas
            // cleanly to the previous active preset & timeline segment before opening the new segment!
            val prevKey = lastActiveKey
            val switched = (prevKey != key || timeline.isEmpty())
            val creditTrailingToPrev = switched && prevKey != null && prevKey != key &&
                (dtMs <= 300L || (!stats.impairmentActive && (dDropUp > 0L || dDropDown > 0L)))

            val curDtMs: Long
            val curDUp: Long
            val curDDown: Long
            val curDDropUp: Long
            val curDDropDown: Long
            val curDMicro: Long
            val curDSub52: Long
            val curDSub60: Long
            val curDTiny: Long
            val curDSmall: Long
            val curDMed: Long
            val curDLarge: Long

            if (creditTrailingToPrev) {
                val trailingKey = prevKey!!
                records[trailingKey]?.let { prevRec ->
                    records[trailingKey] = prevRec.copy(
                        durationMs = prevRec.durationMs + dtMs,
                        packetsUp = prevRec.packetsUp + dUp,
                        packetsDown = prevRec.packetsDown + dDown,
                        droppedUp = prevRec.droppedUp + dDropUp,
                        droppedDown = prevRec.droppedDown + dDropDown,
                        udpSizeMicro = prevRec.udpSizeMicro + dMicro,
                        udpSizeSub52 = prevRec.udpSizeSub52 + dSub52,
                        udpSizeSub60 = prevRec.udpSizeSub60 + dSub60,
                        udpSizeTiny = prevRec.udpSizeTiny + dTiny,
                        udpSizeSmall = prevRec.udpSizeSmall + dSmall,
                        udpSizeMed = prevRec.udpSizeMed + dMed,
                        udpSizeLarge = prevRec.udpSizeLarge + dLarge,
                        lastUpdatedMs = nowMs
                    )
                }
                if (timeline.isNotEmpty()) {
                    val prevSeg = timeline.removeLast()
                    timeline.addLast(
                        prevSeg.copy(
                            durationMs = prevSeg.durationMs + dtMs,
                            droppedUp = prevSeg.droppedUp + dDropUp
                        )
                    )
                }
                curDtMs = 0L; curDUp = 0L; curDDown = 0L; curDDropUp = 0L; curDDropDown = 0L
                curDMicro = 0L; curDSub52 = 0L; curDSub60 = 0L
                curDTiny = 0L; curDSmall = 0L; curDMed = 0L; curDLarge = 0L
            } else {
                curDtMs = dtMs; curDUp = dUp; curDDown = dDown; curDDropUp = dDropUp; curDDropDown = dDropDown
                curDMicro = dMicro; curDSub52 = dSub52; curDSub60 = dSub60
                curDTiny = dTiny; curDSmall = dSmall; curDMed = dMed; curDLarge = dLarge
            }

            val existing = records[key] ?: PresetTelemetryRecord(
                presetId = rawPresetId,
                presetName = label,
                packName = cleanPack
            )
            val updated = existing.copy(
                presetId = rawPresetId,
                presetName = label,
                packName = cleanPack.ifBlank { existing.packName },
                durationMs = existing.durationMs + curDtMs,
                samples = existing.samples + 1,
                udpPpsSum = existing.udpPpsSum + stats.udpUpPps,
                udpPpsPeak = max(existing.udpPpsPeak, stats.udpUpPps),
                udpBytesSum = existing.udpBytesSum + if (stats.avgUpPacketBytes > 0) stats.avgUpPacketBytes.toLong() else 0L,
                udpBytesSamples = existing.udpBytesSamples + if (stats.avgUpPacketBytes > 0) 1 else 0,
                tcpPpsSum = existing.tcpPpsSum + stats.tcpUpPps,
                tcpPpsPeak = max(existing.tcpPpsPeak, stats.tcpUpPps),
                tcpBytesSum = existing.tcpBytesSum + if (stats.avgTcpPacketBytes > 0) stats.avgTcpPacketBytes.toLong() else 0L,
                tcpBytesSamples = existing.tcpBytesSamples + if (stats.avgTcpPacketBytes > 0) 1 else 0,
                upKbpsSum = existing.upKbpsSum + stats.upKbps,
                downKbpsSum = existing.downKbpsSum + stats.downKbps,
                addedDelayAvgSum = existing.addedDelayAvgSum + stats.addedDelayAvgMs.toLong(),
                addedDelayPeakMax = max(existing.addedDelayPeakMax, stats.addedDelayPeakMs),
                packetsUp = existing.packetsUp + curDUp,
                packetsDown = existing.packetsDown + curDDown,
                droppedUp = existing.droppedUp + curDDropUp,
                droppedDown = existing.droppedDown + curDDropDown,
                udpSizeMicro = existing.udpSizeMicro + curDMicro,
                udpSizeSub52 = existing.udpSizeSub52 + curDSub52,
                udpSizeSub60 = existing.udpSizeSub60 + curDSub60,
                udpSizeTiny = existing.udpSizeTiny + curDTiny,
                udpSizeSmall = existing.udpSizeSmall + curDSmall,
                udpSizeMed = existing.udpSizeMed + curDMed,
                udpSizeLarge = existing.udpSizeLarge + curDLarge,
                exactUpByteSizes = stats.topUpByteSizes.ifBlank { existing.exactUpByteSizes },
                exactDownByteSizes = stats.topDownByteSizes.ifBlank { existing.exactDownByteSizes },
                quietUpByteSizes = stats.topUpBytesQuiet.ifBlank { existing.quietUpByteSizes },
                fightUpByteSizes = stats.topUpBytesFight.ifBlank { existing.fightUpByteSizes },
                echoByteSizes = stats.topEchoBytes.ifBlank { existing.echoByteSizes },
                topUdpPort = 0,
                lastUpdatedMs = nowMs
            )
            records[key] = updated

            // Track exact chronological switch timeline (each switch gets its own segment!).
            if (switched) {
                lastActiveKey = key
                resetSliceLocked(nowMs)
                timeline.addLast(
                    SwitchTimelineEvent(
                        startTimeMs = nowMs,
                        presetId = rawPresetId,
                        presetName = label,
                        durationMs = curDtMs,
                        samples = 1,
                        udpPpsSum = stats.udpUpPps,
                        addedDelayAvgSum = stats.addedDelayAvgMs.toLong(),
                        addedDelayPeakMax = stats.addedDelayPeakMs,
                        droppedUp = curDDropUp
                    )
                )
                while (timeline.size > MAX_TIMELINE_EVENTS) {
                    timeline.removeFirst()
                }
            } else {
                val last = timeline.removeLast()
                timeline.addLast(
                    last.copy(
                        presetName = label,
                        durationMs = last.durationMs + curDtMs,
                        samples = last.samples + 1,
                        udpPpsSum = last.udpPpsSum + stats.udpUpPps,
                        addedDelayAvgSum = last.addedDelayAvgSum + stats.addedDelayAvgMs.toLong(),
                        addedDelayPeakMax = max(last.addedDelayPeakMax, stats.addedDelayPeakMs),
                        droppedUp = last.droppedUp + curDDropUp
                    )
                )
            }

            // Accumulate 10-second forensic slice during active gameplay/preset runs.
            if (sliceStartMs == 0L) sliceStartMs = nowMs
            sliceSamples++
            sliceUpPpsSum += stats.udpUpPps
            sliceDownPpsSum += stats.downUdpPps
            sliceDownKbpsSum += stats.downKbps
            sliceAddedMsSum += stats.addedDelayAvgMs.toLong()
            sliceDropsUp += curDDropUp
            sliceTiny += curDTiny
            sliceTotalSized += (curDTiny + curDSmall + curDMed + curDLarge)
            sliceSchedLagMax = max(sliceSchedLagMax, stats.schedLagPeakMs)

            val sliceElapsedMs = nowMs - sliceStartMs
            if (sliceElapsedMs >= FORENSIC_SLICE_INTERVAL_MS && sliceSamples > 0) {
                val avgUp = (sliceUpPpsSum / sliceSamples).roundToInt()
                if (stats.impairmentActive || avgUp >= 15) {
                    val elapsedSec = max(1.0, sliceElapsedMs / 1000.0)
                    val tinyPct = if (sliceTotalSized > 0L) ((sliceTiny * 100.0) / sliceTotalSized).roundToInt() else 0
                    val rawSrv = stats.topUdpServer.ifBlank { if (stats.topUdpPort > 0) ":${stats.topUdpPort}" else "" }
                    val srv = anonymizeServerLocked(rawSrv)
                    addForensicEntryLocked(
                        ForensicEntry(
                            timeMs = nowMs,
                            kind = "SLICE",
                            presetName = label,
                            upUdpPps = avgUp,
                            downUdpPps = (sliceDownPpsSum / sliceSamples).roundToInt(),
                            dropPerSec = (sliceDropsUp / elapsedSec * 10.0).roundToInt() / 10.0,
                            downKbps = (sliceDownKbpsSum / sliceSamples).roundToInt(),
                            addedDelayAvgMs = (sliceAddedMsSum.toDouble() / sliceSamples).roundToInt(),
                            tinyPct = tinyPct,
                            localPingMs = health.localPingMs,
                            euPingMs = health.euPingMs,
                            tempC = health.tempC,
                            serverEndpoint = srv,
                            rollingLoss30s = stats.rollingLoss30s,
                            rollingLoss60s = stats.rollingLoss60s,
                            cooling = stats.autoGuardCooling,
                            morphPhase = stats.morphPhase,
                            combatGear = stats.combatGear,
                            serverScalePct = stats.serverScalePct,
                            schedLagPeakMs = sliceSchedLagMax,
                            thermalStatus = health.thermalStatus,
                            availRamMb = health.availRamMb,
                            topUpBytes10s = stats.topUpBytes10s,
                            upGapP50Ms = stats.upGapP50Ms,
                            upGapP95Ms = stats.upGapP95Ms,
                            downGapP50Ms = stats.downGapP50Ms,
                            downGapP95Ms = stats.downGapP95Ms,
                            outUpGapP50Ms = stats.outUpGapP50Ms,
                            outUpGapP95Ms = stats.outUpGapP95Ms,
                            outUpMaxHoleMs = stats.outUpMaxHoleMs,
                            outUpClumpPerSec = stats.outUpClumpPerSec,
                            topDownBytes10s = stats.topDownBytes10s,
                            downDropPerSec = stats.downDropPerSec,
                            outDownGapP95Ms = stats.outDownGapP95Ms,
                            outDownMaxHoleMs = stats.outDownMaxHoleMs,
                            downSizeBands10s = stats.downSizeBands10s,
                            upDropMovPerSec = stats.upDropMovPerSec,
                            upDropActPerSec = stats.upDropActPerSec,
                            activePhaseTag = stats.activePhaseTag,
                            echoRttMs = stats.echoRttMs,
                            srvReactDeltaPct = stats.srvReactDeltaPct
                        )
                    )
                }
                resetSliceLocked(nowMs)
            }

            return records.values.toList()
        }
    }

    /**
     * Stamps an immediate forensic snapshot when the user taps "Mark: Worked ✓" or "Mark: Melted 1ms ✗".
     */
    fun recordMarker(
        kind: String,
        stats: EngineStats,
        health: LiveDeviceHealth,
        nowMs: Long = System.currentTimeMillis()
    ): List<ForensicEntry> {
        synchronized(lock) {
            val label = if (stats.impairmentActive) stats.presetName.ifBlank { stats.presetId } else "Normal (Baseline)"
            val sliceAgeMs = if (sliceStartMs > 0L && nowMs > sliceStartMs) nowMs - sliceStartMs else 0L
            val dropRate = if (sliceAgeMs >= 3_000L) {
                if (sliceDropsUp > 0L) (sliceDropsUp / (sliceAgeMs / 1000.0) * 10.0).roundToInt() / 10.0 else 0.0
            } else if (sliceDropsUp > 0L && sliceAgeMs > 0L) {
                (sliceDropsUp / max(1.0, sliceAgeMs / 1000.0) * 10.0).roundToInt() / 10.0
            } else if (stats.impairmentActive && stats.udpUpPps > 0.0 && stats.rollingLoss30s > 0.0) {
                // Fallback ONLY right after a 10s slice rollover (<3s) so markers never falsely show 0.0/s mid-drop!
                ((stats.udpUpPps * stats.rollingLoss30s / 100.0) * 10.0).roundToInt() / 10.0
            } else {
                0.0
            }
            val tinyPct = if (sliceTotalSized >= 20L) {
                ((sliceTiny * 100.0) / sliceTotalSized).roundToInt()
            } else {
                val totAll = stats.udpSizeTiny + stats.udpSizeSmall + stats.udpSizeMed + stats.udpSizeLarge
                if (totAll > 0L) ((stats.udpSizeTiny * 100.0) / totAll).roundToInt() else 0
            }
            val rawSrv = stats.topUdpServer.ifBlank { if (stats.topUdpPort > 0) ":${stats.topUdpPort}" else "" }
            val srv = anonymizeServerLocked(rawSrv)
            addForensicEntryLocked(
                ForensicEntry(
                    timeMs = nowMs,
                    kind = kind.uppercase(Locale.US),
                    presetName = label,
                    upUdpPps = stats.udpUpPps.roundToInt(),
                    downUdpPps = stats.downUdpPps.roundToInt(),
                    dropPerSec = dropRate,
                    downKbps = stats.downKbps.roundToInt(),
                    addedDelayAvgMs = stats.addedDelayAvgMs,
                    tinyPct = tinyPct,
                    localPingMs = health.localPingMs,
                    euPingMs = health.euPingMs,
                    tempC = health.tempC,
                    serverEndpoint = srv,
                    rollingLoss30s = stats.rollingLoss30s,
                    rollingLoss60s = stats.rollingLoss60s,
                    cooling = stats.autoGuardCooling,
                    morphPhase = stats.morphPhase,
                    combatGear = stats.combatGear,
                    serverScalePct = stats.serverScalePct,
                    schedLagPeakMs = max(sliceSchedLagMax, stats.schedLagPeakMs),
                    thermalStatus = health.thermalStatus,
                    availRamMb = health.availRamMb,
                    topUpBytes10s = stats.topUpBytes10s,
                    upGapP50Ms = stats.upGapP50Ms,
                    upGapP95Ms = stats.upGapP95Ms,
                    downGapP50Ms = stats.downGapP50Ms,
                    downGapP95Ms = stats.downGapP95Ms,
                    outUpGapP50Ms = stats.outUpGapP50Ms,
                    outUpGapP95Ms = stats.outUpGapP95Ms,
                    outUpMaxHoleMs = stats.outUpMaxHoleMs,
                    outUpClumpPerSec = stats.outUpClumpPerSec,
                    topDownBytes10s = stats.topDownBytes10s,
                    recent5sFight = stats.recent5sFight,
                    fightStrip3s = stats.fightStrip3s,
                    fightStripMaxCleanMs = stats.fightStripMaxCleanMs,
                    downDropPerSec = stats.downDropPerSec,
                    outDownGapP95Ms = stats.outDownGapP95Ms,
                    outDownMaxHoleMs = stats.outDownMaxHoleMs,
                    downSizeBands10s = stats.downSizeBands10s,
                    upDropMovPerSec = stats.upDropMovPerSec,
                    upDropActPerSec = stats.upDropActPerSec,
                    activePhaseTag = stats.activePhaseTag,
                    echoRttMs = stats.echoRttMs,
                    srvReactDeltaPct = stats.srvReactDeltaPct
                )
            )
            return forensics.toList()
        }
    }

    private fun addForensicEntryLocked(entry: ForensicEntry) {
        forensics.addLast(entry)
        while (forensics.size > MAX_FORENSIC_ENTRIES) {
            forensics.removeFirst()
        }
    }

    private fun resetSliceLocked(nowMs: Long) {
        sliceStartMs = nowMs
        sliceSamples = 0
        sliceUpPpsSum = 0.0
        sliceDownPpsSum = 0.0
        sliceDownKbpsSum = 0.0
        sliceAddedMsSum = 0L
        sliceDropsUp = 0L
        sliceTiny = 0L
        sliceTotalSized = 0L
        sliceSchedLagMax = 0
    }

    private fun resetTrackingLocked() {
        prevStats = null
        prevTimestampMs = 0L
        lastActiveKey = null
        resetSliceLocked(0L)
    }

    fun resetTrackingAnchor() {
        synchronized(lock) {
            resetTrackingLocked()
        }
    }

    fun clearAll(): List<PresetTelemetryRecord> {
        synchronized(lock) {
            records.clear()
            timeline.clear()
            forensics.clear()
            serverAliases.clear()
            usedServerAliasNums.clear()
            nextServerAliasNum = 1
            resetTrackingLocked()
            return emptyList()
        }
    }

    fun snapshot(): List<PresetTelemetryRecord> = synchronized(lock) {
        records.values.toList()
    }

    fun timelineSnapshot(): List<SwitchTimelineEvent> = synchronized(lock) {
        timeline.toList()
    }

    fun forensicSnapshot(): List<ForensicEntry> = synchronized(lock) {
        forensics.toList()
    }

    companion object {
        private const val MAX_TIMELINE_EVENTS = 40
        private const val MAX_FORENSIC_ENTRIES = 120
        private const val FORENSIC_SLICE_INTERVAL_MS = 10_000L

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

        fun encodeTimeline(list: List<SwitchTimelineEvent>): String {
            val arr = JSONArray()
            list.forEach { arr.put(it.toJson()) }
            return arr.toString()
        }

        fun decodeTimeline(raw: String?): List<SwitchTimelineEvent> {
            if (raw.isNullOrBlank()) return emptyList()
            return runCatching {
                val arr = JSONArray(raw)
                val out = mutableListOf<SwitchTimelineEvent>()
                for (i in 0 until arr.length()) {
                    val item = arr.optJSONObject(i) ?: continue
                    out += SwitchTimelineEvent.fromJson(item)
                }
                out
            }.getOrElse { emptyList() }
        }

        fun encodeForensics(list: List<ForensicEntry>): String {
            val arr = JSONArray()
            list.forEach { arr.put(it.toJson()) }
            return arr.toString()
        }

        fun decodeForensics(raw: String?): List<ForensicEntry> {
            if (raw.isNullOrBlank()) return emptyList()
            return runCatching {
                val arr = JSONArray(raw)
                val out = mutableListOf<ForensicEntry>()
                for (i in 0 until arr.length()) {
                    val item = arr.optJSONObject(i) ?: continue
                    out += ForensicEntry.fromJson(item)
                }
                out
            }.getOrElse { emptyList() }
        }

        fun formatShareableReport(
            records: List<PresetTelemetryRecord>,
            packLabel: String?,
            deviceLabel: String = "${Build.MANUFACTURER} ${Build.MODEL}",
            timeline: List<SwitchTimelineEvent> = emptyList(),
            forensics: List<ForensicEntry> = emptyList()
        ): String {
            val ts = SimpleDateFormat("yyyy-MM-dd HH:mm", Locale.US).format(Date())
            val sb = StringBuilder()
            sb.appendLine("=== GameNet QA Report (v${BuildConfig.VERSION_NAME}) ===")
            sb.appendLine("Device: $deviceLabel | Time: $ts")
            if (!packLabel.isNullOrBlank()) {
                sb.appendLine("AI Pack: $packLabel")
            }
            if (records.isEmpty() && forensics.isEmpty()) {
                sb.appendLine("No presets recorded yet. Start Engine and run a preset first.")
                return sb.toString().trim()
            }

            // Overall X-Ray Packet Size Summary across the whole session (blind byte counts only — zero ports/IPs!)
            val sumMicro = records.sumOf { it.udpSizeMicro }
            val sumSub52 = records.sumOf { it.udpSizeSub52 }
            val sumSub60 = records.sumOf { it.udpSizeSub60 }
            val sumTiny = records.sumOf { it.udpSizeTiny }
            val sumSmall = records.sumOf { it.udpSizeSmall }
            val sumMed = records.sumOf { it.udpSizeMed }
            val sumLarge = records.sumOf { it.udpSizeLarge }
            val sumTot = sumTiny + sumSmall + sumMed + sumLarge
            if (sumTot > 0L) {
                val pT = ((sumTiny * 100.0) / sumTot).roundToInt()
                val pS = ((sumSmall * 100.0) / sumTot).roundToInt()
                val pM = ((sumMed * 100.0) / sumTot).roundToInt()
                val pL = ((sumLarge * 100.0) / sumTot).roundToInt()
                val subTot = sumMicro + sumSub52 + sumSub60
                val subStr = if (subTot > 0L) {
                    val pMic = ((sumMicro * 100.0) / sumTot).roundToInt()
                    val p51 = ((sumSub52 * 100.0) / sumTot).roundToInt()
                    val p59 = ((sumSub60 * 100.0) / sumTot).roundToInt()
                    " [<42B $pMic% / 42-51B $p51% / 52-59B $p59%]"
                } else {
                    ""
                }
                sb.appendLine("Traffic X-Ray: <60B $pT% ($sumTiny)$subStr | 60-84B $pS% ($sumSmall) | 85-130B $pM% ($sumMed) | >130B $pL% ($sumLarge)")
            }
            val latestUpBytes = records.filter { it.exactUpByteSizes.isNotBlank() }.maxByOrNull { it.lastUpdatedMs }?.exactUpByteSizes.orEmpty()
            val latestDownBytes = records.filter { it.exactDownByteSizes.isNotBlank() }.maxByOrNull { it.lastUpdatedMs }?.exactDownByteSizes.orEmpty()
            if (latestUpBytes.isNotBlank() || latestDownBytes.isNotBlank()) {
                val upPart = if (latestUpBytes.isNotBlank()) "Up [$latestUpBytes]" else ""
                val dnPart = if (latestDownBytes.isNotBlank()) "Down [$latestDownBytes]" else ""
                val joined = listOf(upPart, dnPart).filter { it.isNotBlank() }.joinToString(" | ")
                sb.appendLine("Exact Byte X-Ray: $joined")
            }
            val latestQuietBytes = records.filter { it.quietUpByteSizes.isNotBlank() }.maxByOrNull { it.lastUpdatedMs }?.quietUpByteSizes.orEmpty()
            val latestFightBytes = records.filter { it.fightUpByteSizes.isNotBlank() }.maxByOrNull { it.lastUpdatedMs }?.fightUpByteSizes.orEmpty()
            if (latestQuietBytes.isNotBlank() || latestFightBytes.isNotBlank()) {
                val qPart = if (latestQuietBytes.isNotBlank()) "Quiet [$latestQuietBytes]" else ""
                val fPart = if (latestFightBytes.isNotBlank()) "Fight [$latestFightBytes]" else ""
                val joined = listOf(qPart, fPart).filter { it.isNotBlank() }.joinToString(" | ")
                sb.appendLine("Quiet vs Fight Bytes: $joined")
            }
            val latestEchoBytes = records.filter { it.echoByteSizes.isNotBlank() }.maxByOrNull { it.lastUpdatedMs }?.echoByteSizes.orEmpty()
            if (latestEchoBytes.isNotBlank()) {
                sb.appendLine("Echo Ping Bytes: [$latestEchoBytes]")
            }

            if (records.isNotEmpty()) {
                val distinctPacks = records.map { it.packName }.filter { it.isNotBlank() }.distinct()
                val showPackTag = distinctPacks.size > 1
                sb.appendLine()
                records.forEachIndexed { idx, rec ->
                    val udpInfo = if (rec.avgUdpBytes > 0) {
                        "${rec.avgUdpPps.roundToInt()}/s (pk ${rec.udpPpsPeak.roundToInt()}/s, ${rec.avgUdpBytes}B)"
                    } else {
                        "${rec.avgUdpPps.roundToInt()}/s (pk ${rec.udpPpsPeak.roundToInt()}/s)"
                    }
                    val tcpBytesPart = if (rec.avgTcpBytes > 0) ", ${rec.avgTcpBytes}B" else ""
                    val packSuffix = if (showPackTag && rec.packName.isNotBlank()) " (${rec.packName})" else ""
                    sb.appendLine("${idx + 1}. ${rec.presetName} [${rec.presetId}]$packSuffix — ${rec.durationSec}s")
                    sb.appendLine("   UDP Up: $udpInfo | TCP Up: ${rec.avgTcpPps.roundToInt()}/s (pk ${rec.tcpPpsPeak.roundToInt()}/s$tcpBytesPart)")
                    sb.appendLine("   Added Ping: +${rec.avgAddedDelayMs}ms avg / +${rec.addedDelayPeakMax}ms peak")
                    sb.appendLine("   Speed: ${formatKbps(rec.avgUpKbps)} up / ${formatKbps(rec.avgDownKbps)} down | Passed: ${rec.totalPassed} | Dropped: ${rec.droppedUp} up / ${rec.droppedDown} down")
                    rec.xRaySummary()?.let { xray ->
                        sb.appendLine("   $xray")
                    }
                }
            }

            val clockFmt = SimpleDateFormat("HH:mm:ss", Locale.US)

            // Forensic 10-second slices + Marked Events (Loss / Phase / Ping / Thermal / CPU Lag / RAM / Gap / OutU / DnShp / UpDrp / React / TopB / DnB / Anon Server Tag)
            if (forensics.isNotEmpty()) {
                sb.appendLine()
                sb.appendLine("--- Forensic 10s Log & Marked Events (Loss / Phase / Ping / Temp+Th / Lag / RAM / Gap / OutU / DnShp / TopB / Srv Tag) ---")
                val reportAliases = LinkedHashMap<String, String>()
                val usedNums = HashSet<Int>()
                forensics.forEach { f ->
                    val ep = f.serverEndpoint.trim()
                    if (ep.startsWith("#") && ep.length > 1) {
                        ep.substring(1).toIntOrNull()?.let { usedNums.add(it) }
                    }
                }
                var nextAliasNum = 1
                fun sanitizeServerTag(raw: String): String {
                    val cleaned = raw.trim()
                    if (cleaned.isBlank()) return ""
                    if (cleaned.startsWith("#") && cleaned.length > 1 && cleaned.substring(1).all { it.isDigit() }) {
                        return cleaned
                    }
                    return reportAliases.getOrPut(cleaned) {
                        while (usedNums.contains(nextAliasNum)) nextAliasNum++
                        val tag = "#$nextAliasNum"
                        usedNums.add(nextAliasNum)
                        nextAliasNum++
                        tag
                    }
                }
                forensics.takeLast(55).forEach { f ->
                    val clock = if (f.timeMs > 0L) clockFmt.format(Date(f.timeMs)) else "--:--:--"
                    val tag = when (f.kind) {
                        "WORKED" -> "[★ WORKED]"
                        "MELTED" -> "[✗ MELTED 1ms]"
                        else -> "[10s]"
                    }
                    val coolTag = if (f.cooling) " [COOL]" else ""
                    val gearTag = if (f.combatGear in 1..2) " [G${f.combatGear}]" else ""
                    val phaseTag = when {
                        f.activePhaseTag.isNotBlank() && f.activePhaseTag != "Normal" -> " [${f.activePhaseTag}]"
                        f.morphPhase in 1..4 -> " [M${f.morphPhase}]"
                        else -> ""
                    }
                    val scaleTag = if (f.serverScalePct > 100) {
                        String.format(Locale.US, " [S%.2fx]", f.serverScalePct / 100.0)
                    } else {
                        ""
                    }
                    val rollPart = String.format(Locale.US, "L30 %.0f%%/L60 %.0f%%", f.rollingLoss30s, f.rollingLoss60s)
                    val pingPart = buildString {
                        if (f.localPingMs >= 0) append("ISP ${f.localPingMs}ms")
                        if (f.euPingMs >= 0) {
                            if (isNotEmpty()) append("/")
                            append("EU ${f.euPingMs}ms")
                        }
                    }.ifBlank { "Ping --" }
                    val tempBase = if (f.tempC > 0.0) String.format(Locale.US, "%.1fC", f.tempC) else "--C"
                    val thPart = if (f.thermalStatus >= 0) "/Th${f.thermalStatus}" else ""
                    val lagPart = " | Lag ${f.schedLagPeakMs}ms"
                    val ramPart = if (f.availRamMb >= 0) " | RAM ${f.availRamMb}M" else ""
                    val gapPart = if (f.upGapP50Ms > 0 || f.downGapP50Ms > 0) {
                        " | Gap U${f.upGapP50Ms}/${f.upGapP95Ms} D${f.downGapP50Ms}/${f.downGapP95Ms}ms"
                    } else {
                        ""
                    }
                    val outGapPart = if (f.outUpGapP50Ms > 0 || f.outUpMaxHoleMs > 0 || f.outUpClumpPerSec > 0.0) {
                        val clumpPart = if (f.outUpClumpPerSec > 0.0) " Clump ${f.outUpClumpPerSec}/s" else ""
                        " | OutU ${f.outUpGapP50Ms}/${f.outUpGapP95Ms}(max ${f.outUpMaxHoleMs})ms$clumpPart"
                    } else {
                        ""
                    }
                    val dnShpPart = if (f.downDropPerSec > 0.0 || f.outDownMaxHoleMs > 0 || f.downSizeBands10s.isNotBlank()) {
                        val szPart = if (f.downSizeBands10s.isNotBlank()) " DnSz[${f.downSizeBands10s}]" else ""
                        " | DnShp ${f.downDropPerSec}/s OutD ${f.outDownGapP95Ms}(${f.outDownMaxHoleMs})ms$szPart"
                    } else {
                        ""
                    }
                    val upDrpPart = if (f.upDropMovPerSec > 0.0 || f.upDropActPerSec > 0.0) {
                        " | UpDrp ${f.upDropMovPerSec}m/${f.upDropActPerSec}a"
                    } else {
                        ""
                    }
                    val reactPart = if (f.echoRttMs > 0 || f.srvReactDeltaPct != 0) {
                        val rttStr = if (f.echoRttMs > 0) " Rtt${f.echoRttMs}ms" else ""
                        val srvStr = if (f.srvReactDeltaPct != 0) {
                            val sign = if (f.srvReactDeltaPct > 0) "+" else ""
                            " Srv$sign${f.srvReactDeltaPct}%"
                        } else ""
                        " | React$rttStr$srvStr"
                    } else {
                        ""
                    }
                    val topBPart = if (f.topUpBytes10s.isNotBlank()) " | TopB[${f.topUpBytes10s}]" else ""
                    val dnBPart = if (f.topDownBytes10s.isNotBlank()) " | DnB[${f.topDownBytes10s}]" else ""
                    val safeSrv = sanitizeServerTag(f.serverEndpoint)
                    val srvPart = if (safeSrv.isNotBlank()) " | Srv $safeSrv" else ""
                    sb.appendLine(
                        "$clock $tag ${f.presetName}$gearTag$phaseTag$scaleTag$coolTag | $rollPart | Up ${f.upUdpPps}/s (Drop ${f.dropPerSec}/s) | Down ${f.downUdpPps}/s (${f.downKbps}k) | +${f.addedDelayAvgMs}ms | <60B ${f.tinyPct}% | $pingPart | $tempBase$thPart$lagPart$ramPart$gapPart$outGapPart$dnShpPart$upDrpPart$reactPart$topBPart$dnBPart$srvPart"
                    )
                    if (f.recent5sFight.isNotBlank()) {
                        sb.appendLine("   5s Replay: ${f.recent5sFight}")
                    }
                    if (f.kind != "SLICE" && f.fightStrip3s.isNotBlank()) {
                        sb.appendLine("   3s Strip(100ms): maxCln=${f.fightStripMaxCleanMs}ms | ${f.fightStrip3s}")
                    }
                }
            }

            // Chronological Switch Timeline
            val meaningfulSwitches = timeline.filter { it.durationSec >= 2 || it.samples >= 3 }
            if (meaningfulSwitches.isNotEmpty()) {
                sb.appendLine()
                sb.appendLine("--- Preset Switch Timeline (Chronological) ---")
                meaningfulSwitches.takeLast(20).forEach { ev ->
                    val clock = if (ev.startTimeMs > 0L) clockFmt.format(Date(ev.startTimeMs)) else "--:--:--"
                    sb.appendLine("$clock | ${ev.presetName} (${ev.durationSec}s) | UDP ${ev.avgUdpPps}/s | +${ev.avgAddedDelayMs}ms (pk +${ev.addedDelayPeakMax}ms) | Drop ${ev.droppedUp}")
                }
            }

            return sb.toString().trim()
        }
    }
}
