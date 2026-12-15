package com.fieldnetsim.app.model

import org.json.JSONArray
import org.json.JSONObject

enum class TrafficDirection(val wireValue: String, val label: String) {
    UPLOAD("upload", "Upload Only"),
    BOTH("both", "Both Up & Down"),
    DOWNLOAD("download", "Download Only");

    companion object {
        fun fromWire(value: String?): TrafficDirection =
            entries.firstOrNull { it.wireValue.equals(value, ignoreCase = true) } ?: UPLOAD
    }
}

enum class OverlayStyle(val id: String, val label: String, val subtitle: String) {
    FIELD_PILL(
        id = "field_pill",
        label = "QA Pill (Simple)",
        subtitle = "One floating button with Tap Toggle or Push-to-Hold + quick preset menu"
    ),
    STREAM_DECK(
        id = "stream_deck",
        label = "QA Quick Dock",
        subtitle = "4 instant buttons (Normal, Smooth, Hitch, Clump) right on top of the game"
    );

    companion object {
        fun fromId(id: String?): OverlayStyle =
            entries.firstOrNull { it.id == id } ?: FIELD_PILL
    }
}

data class ImpairmentConfig(
    val enabled: Boolean = false,
    val blackout: Boolean = false,
    val bufferStall: Boolean = false,
    val stallKeepLatest: Int = 0,
    val udpOnly: Boolean = false,
    val latencyMs: Int = 0,
    val jitterMs: Int = 0,
    val bimodalJitter: Boolean = false,
    val spikeProbPercent: Double = 35.0,
    val maxAddedDelayMs: Int = 0,
    val lossPercent: Double = 0.0,
    val burstCorrelation: Double = 0.0,
    val dupPercent: Double = 0.0,
    val downBandwidthKbps: Int = 0,
    val upBandwidthKbps: Int = 0,
    val queueBacklogMs: Int = 0,
    val direction: TrafficDirection = TrafficDirection.UPLOAD,
    val preserveOrder: Boolean = true,
    val autoRecoverMs: Long = 0L,
    val pulseOnMs: Long = 0L,
    val pulseOffMs: Long = 0L,
    val pulseJitterMs: Long = 0L,
    val layerPulseOnBase: Boolean = false,
    val asymmetricMode: Boolean = false,
    val downLatencyMs: Int = 0,
    val downJitterMs: Int = 0,
    val downLossPercent: Double = 0.0,
    val downBurstCorr: Double = 0.0,
    val presetId: String = "normal",
    val presetName: String = "Normal"
) {
    fun toJson(): JSONObject = JSONObject().apply {
        put("enabled", enabled)
        put("blackout", blackout)
        put("bufferStall", bufferStall)
        put("stallKeepLatest", stallKeepLatest)
        put("udpOnly", udpOnly)
        put("latencyMs", latencyMs)
        put("jitterMs", jitterMs)
        put("bimodalJitter", bimodalJitter)
        put("spikeProbPercent", spikeProbPercent)
        put("maxAddedDelayMs", maxAddedDelayMs)
        put("lossPercent", lossPercent)
        put("burstCorrelation", burstCorrelation)
        put("dupPercent", dupPercent)
        put("downBandwidthKbps", downBandwidthKbps)
        put("upBandwidthKbps", upBandwidthKbps)
        put("queueBacklogMs", queueBacklogMs)
        put("direction", direction.wireValue)
        put("preserveOrder", preserveOrder)
        put("autoRecoverMs", autoRecoverMs)
        put("pulseOnMs", pulseOnMs)
        put("pulseOffMs", pulseOffMs)
        put("pulseJitterMs", pulseJitterMs)
        put("layerPulseOnBase", layerPulseOnBase)
        put("asymmetricMode", asymmetricMode)
        put("downLatencyMs", downLatencyMs)
        put("downJitterMs", downJitterMs)
        put("downLossPercent", downLossPercent)
        put("downBurstCorr", downBurstCorr)
        put("presetId", presetId)
        put("presetName", presetName)
    }

    fun compactSummary(): String {
        if (!enabled) return "Normal full-speed connection"
        val scope = if (udpOnly) "Game UDP Only" else "All Traffic"
        val dirTag = when {
            asymmetricMode -> "Separate Up/Down"
            direction == TrafficDirection.UPLOAD -> "Upload Only"
            direction == TrafficDirection.DOWNLOAD -> "Download Only"
            else -> "Up & Down"
        }
        val randTag = if (pulseJitterMs > 0) " ±${pulseJitterMs}ms" else ""
        val loopTag = if (pulseOnMs > 0 && pulseOffMs > 0) {
            " • Loop ${formatMs(pulseOnMs)}/${formatMs(pulseOffMs)}$randTag"
        } else ""
        val layerTag = if (layerPulseOnBase) " • Layered Gap" else ""
        val timerTag = if (autoRecoverMs > 0) " • Auto-stop ${formatMs(autoRecoverMs)}" else " • Stays ON"

        if (bufferStall) {
            val mode = if (stallKeepLatest > 0) "Keep-Latest ($stallKeepLatest)" else "Hold & Dump"
            return "$mode ($dirTag • $scope)$loopTag$layerTag$timerTag"
        }
        if (blackout) {
            return "Drop Stall ($dirTag • $scope)$loopTag$layerTag$timerTag"
        }

        val parts = mutableListOf<String>()
        parts += dirTag
        if (asymmetricMode) {
            parts += "↑${latencyMs}ms ±${jitterMs}ms ${lossPercent.toInt()}%"
            parts += "↓${downLatencyMs}ms ±${downJitterMs}ms ${downLossPercent.toInt()}%"
        } else {
            if (bimodalJitter && jitterMs > 0) {
                parts += "2-Speed ${latencyMs}ms/+${jitterMs}ms (${spikeProbPercent.toInt()}%)"
            } else {
                if (latencyMs > 0) parts += "${latencyMs}ms delay"
                if (jitterMs > 0) parts += "±${jitterMs}ms wobble"
            }
            if (maxAddedDelayMs > 0) parts += "Cap ${maxAddedDelayMs}ms"
            if (lossPercent > 0.0) {
                val burst = if (burstCorrelation > 0.0) " (${burstCorrelation.toInt()}% clumps)" else ""
                parts += "${lossPercent.toInt()}% loss$burst"
            }
        }
        if (!preserveOrder) parts += "Out-of-Order"
        if (dupPercent > 0.0) parts += "${dupPercent.toInt()}% dup"
        if (downBandwidthKbps > 0 || upBandwidthKbps > 0) {
            val d = if (downBandwidthKbps > 0) "${downBandwidthKbps}k↓" else "∞↓"
            val u = if (upBandwidthKbps > 0) "${upBandwidthKbps}k↑" else "∞↑"
            parts += "$u / $d"
        }
        if (udpOnly) parts += "UDP Only"
        return parts.joinToString(" • ") + loopTag + if (autoRecoverMs > 0) " • Auto ${formatMs(autoRecoverMs)}" else ""
    }

    companion object {
        fun normal(): ImpairmentConfig = ImpairmentConfig(
            enabled = false,
            blackout = false,
            bufferStall = false,
            presetId = "normal",
            presetName = "Normal"
        )

        fun fromJson(obj: JSONObject): ImpairmentConfig = ImpairmentConfig(
            enabled = obj.optBoolean("enabled", true),
            blackout = obj.optBoolean("blackout", false),
            bufferStall = obj.optBoolean("bufferStall", false),
            stallKeepLatest = obj.optInt("stallKeepLatest", 0),
            udpOnly = obj.optBoolean("udpOnly", false),
            latencyMs = obj.optInt("latencyMs", 0),
            jitterMs = obj.optInt("jitterMs", 0),
            bimodalJitter = obj.optBoolean("bimodalJitter", false),
            spikeProbPercent = obj.optDouble("spikeProbPercent", 35.0),
            maxAddedDelayMs = obj.optInt("maxAddedDelayMs", 0),
            lossPercent = obj.optDouble("lossPercent", 0.0),
            burstCorrelation = obj.optDouble("burstCorrelation", 0.0),
            dupPercent = obj.optDouble("dupPercent", 0.0),
            downBandwidthKbps = obj.optInt("downBandwidthKbps", 0),
            upBandwidthKbps = obj.optInt("upBandwidthKbps", 0),
            queueBacklogMs = obj.optInt("queueBacklogMs", 0),
            direction = TrafficDirection.fromWire(obj.optString("direction", "upload")),
            preserveOrder = obj.optBoolean("preserveOrder", true),
            autoRecoverMs = obj.optLong("autoRecoverMs", 0L),
            pulseOnMs = obj.optLong("pulseOnMs", 0L),
            pulseOffMs = obj.optLong("pulseOffMs", 0L),
            pulseJitterMs = obj.optLong("pulseJitterMs", 0L),
            layerPulseOnBase = obj.optBoolean("layerPulseOnBase", false),
            asymmetricMode = obj.optBoolean("asymmetricMode", false),
            downLatencyMs = obj.optInt("downLatencyMs", 0),
            downJitterMs = obj.optInt("downJitterMs", 0),
            downLossPercent = obj.optDouble("downLossPercent", 0.0),
            downBurstCorr = obj.optDouble("downBurstCorr", 0.0),
            presetId = obj.optString("presetId", "custom"),
            presetName = obj.optString("presetName", "Custom Lab")
        )
    }
}

data class SimPreset(
    val id: String,
    val name: String,
    val shortTag: String,
    val badgeColorHex: Long,
    val plainEnglishDesc: String,
    val config: ImpairmentConfig
) {
    fun toJson(): JSONObject = JSONObject().apply {
        put("id", id)
        put("name", name)
        put("shortTag", shortTag)
        put("badgeColorHex", badgeColorHex)
        put("plainEnglishDesc", plainEnglishDesc)
        put("config", config.toJson())
    }

    companion object {
        fun fromJson(obj: JSONObject): SimPreset {
            val id = obj.optString("id", "ai_preset")
            val name = obj.optString("name", "AI Preset")
            val cfgObj = obj.optJSONObject("config") ?: JSONObject()
            val cfg = ImpairmentConfig.fromJson(cfgObj).copy(
                enabled = true,
                presetId = id,
                presetName = cfgObj.optString("presetName", name)
            )
            val colorRaw = obj.opt("badgeColorHex")
            val colorLong = when (colorRaw) {
                is Number -> colorRaw.toLong()
                is String -> colorRaw.removePrefix("0x").removePrefix("#").toLongOrNull(16) ?: 0xFFF59E0BL
                else -> 0xFFF59E0BL
            }
            return SimPreset(
                id = id,
                name = name,
                shortTag = obj.optString("shortTag", "AI"),
                badgeColorHex = colorLong,
                plainEnglishDesc = obj.optString("plainEnglishDesc", "Imported AI QA preset."),
                config = cfg
            )
        }
    }
}

data class AiProfilePack(
    val packName: String,
    val updatedAt: String,
    val notes: String,
    val presets: List<SimPreset>
) {
    fun toJson(): JSONObject = JSONObject().apply {
        put("packName", packName)
        put("updatedAt", updatedAt)
        put("notes", notes)
        val arr = JSONArray()
        presets.forEach { arr.put(it.toJson()) }
        put("presets", arr)
    }

    companion object {
        fun fromJson(raw: String): AiProfilePack {
            val obj = JSONObject(raw)
            val arr = obj.optJSONArray("presets") ?: JSONArray()
            val list = mutableListOf<SimPreset>()
            for (i in 0 until arr.length()) {
                val item = arr.optJSONObject(i) ?: continue
                list += SimPreset.fromJson(item)
            }
            if (list.isEmpty()) {
                throw IllegalArgumentException("AI profile pack contains no presets")
            }
            return AiProfilePack(
                packName = obj.optString("packName", "AI QA Pack"),
                updatedAt = obj.optString("updatedAt", ""),
                notes = obj.optString("notes", ""),
                presets = list
            )
        }
    }
}

object SimPresets {
    val BUILT_IN: List<SimPreset> = listOf(
        SimPreset(
            id = "clean_baseline",
            name = "1. Clean Reference (Baseline)",
            shortTag = "BASE",
            badgeColorHex = 0xFF10B981,
            plainEnglishDesc = "Very light everyday Wi-Fi check (+15ms). Use this first to compare normal ping & hit feel.",
            config = ImpairmentConfig(
                enabled = true,
                udpOnly = true,
                latencyMs = 15,
                jitterMs = 15,
                maxAddedDelayMs = 45,
                lossPercent = 1.0,
                burstCorrelation = 0.0,
                direction = TrafficDirection.UPLOAD,
                preserveOrder = true,
                autoRecoverMs = 0L,
                presetId = "clean_baseline",
                presetName = "Clean Reference"
            )
        ),
        SimPreset(
            id = "smooth_desync_light",
            name = "2. Keep-Latest Snap — Light",
            shortTag = "SNAP-L",
            badgeColorHex = 0xFF38BDF8,
            plainEnglishDesc = "Holds briefly (60–130ms), drops old middle steps, sends newest position fast. Low ping, zero 0.45s clean spray gap.",
            config = ImpairmentConfig(
                enabled = true,
                bufferStall = true,
                stallKeepLatest = 1,
                udpOnly = true,
                latencyMs = 10,
                jitterMs = 20,
                maxAddedDelayMs = 45,
                direction = TrafficDirection.UPLOAD,
                preserveOrder = false,
                pulseOnMs = 95L,
                pulseOffMs = 150L,
                pulseJitterMs = 35L,
                layerPulseOnBase = true,
                autoRecoverMs = 0L,
                presetId = "smooth_desync_light",
                presetName = "Snap Light"
            )
        ),
        SimPreset(
            id = "smooth_desync_med",
            name = "3. Keep-Latest Snap — Sweet Spot ★",
            shortTag = "SNAP ★",
            badgeColorHex = 0xFFF59E0B,
            plainEnglishDesc = "START HERE: Random 80–170ms micro-holds drop stale middle steps and fire newest step fast, with 2-speed wobble in the short gap so Team A gets no clean spray window!",
            config = ImpairmentConfig(
                enabled = true,
                bufferStall = true,
                stallKeepLatest = 1,
                udpOnly = true,
                latencyMs = 8,
                jitterMs = 55,
                bimodalJitter = true,
                spikeProbPercent = 35.0,
                maxAddedDelayMs = 90,
                lossPercent = 3.0,
                burstCorrelation = 35.0,
                direction = TrafficDirection.UPLOAD,
                preserveOrder = false,
                pulseOnMs = 125L,
                pulseOffMs = 135L,
                pulseJitterMs = 45L,
                layerPulseOnBase = true,
                autoRecoverMs = 0L,
                presetId = "smooth_desync_med",
                presetName = "Snap Sweet Spot"
            )
        ),
        SimPreset(
            id = "fast_micro_hitch",
            name = "4. Random Micro-Hitch (No Clean Gap)",
            shortTag = "HITCH",
            badgeColorHex = 0xFFF97316,
            plainEnglishDesc = "Upgraded Fast Hitch: unpredictable 105–205ms holds keep newest 2 packets (move + fire), layered over short wobble gaps so Team A's smoother can't adapt.",
            config = ImpairmentConfig(
                enabled = true,
                bufferStall = true,
                stallKeepLatest = 2,
                udpOnly = true,
                latencyMs = 10,
                jitterMs = 35,
                maxAddedDelayMs = 70,
                direction = TrafficDirection.UPLOAD,
                preserveOrder = false,
                pulseOnMs = 155L,
                pulseOffMs = 145L,
                pulseJitterMs = 50L,
                layerPulseOnBase = true,
                autoRecoverMs = 0L,
                presetId = "fast_micro_hitch",
                presetName = "Random Hitch"
            )
        ),
        SimPreset(
            id = "jiggle_clump",
            name = "5. Two-Speed Spike (No Smooth Middle)",
            shortTag = "2-SPD",
            badgeColorHex = 0xFFA855F7,
            plainEnglishDesc = "60% fast (+10ms) vs 40% sharp +95ms out-of-order spike + 7% burst loss (hard-capped at +110ms so ping never ratchets to 200ms!).",
            config = ImpairmentConfig(
                enabled = true,
                udpOnly = true,
                latencyMs = 10,
                jitterMs = 85,
                bimodalJitter = true,
                spikeProbPercent = 40.0,
                maxAddedDelayMs = 110,
                lossPercent = 7.0,
                burstCorrelation = 55.0,
                direction = TrafficDirection.UPLOAD,
                preserveOrder = false,
                autoRecoverMs = 0L,
                presetId = "jiggle_clump",
                presetName = "Two-Speed Spike"
            )
        ),
        SimPreset(
            id = "pure_burst_drop",
            name = "6. Zero-Ping Burst Drops (14% Clumps)",
            shortTag = "0MS DROP",
            badgeColorHex = 0xFF06B6D4,
            plainEnglishDesc = "ZERO added ping (+0ms)! Only drops short clumps of outgoing movement steps during strafes — tests missing steps alone with zero behind-cover lag.",
            config = ImpairmentConfig(
                enabled = true,
                udpOnly = true,
                latencyMs = 0,
                jitterMs = 0,
                lossPercent = 14.0,
                burstCorrelation = 72.0,
                direction = TrafficDirection.UPLOAD,
                preserveOrder = true,
                autoRecoverMs = 0L,
                presetId = "pure_burst_drop",
                presetName = "Zero-Ping Drops"
            )
        ),
        SimPreset(
            id = "keep_latest_all_proto",
            name = "7. Keep-Latest Snap (All Traffic)",
            shortTag = "ALL-SNAP",
            badgeColorHex = 0xFFEF4444,
            plainEnglishDesc = "Same smart low-ping Keep-Latest Sweet Spot applied to ALL upload traffic (use if Live Monitor shows your game sends movement over TCP instead of UDP).",
            config = ImpairmentConfig(
                enabled = true,
                bufferStall = true,
                stallKeepLatest = 1,
                udpOnly = false,
                latencyMs = 8,
                jitterMs = 55,
                bimodalJitter = true,
                spikeProbPercent = 35.0,
                maxAddedDelayMs = 90,
                lossPercent = 3.0,
                burstCorrelation = 35.0,
                direction = TrafficDirection.UPLOAD,
                preserveOrder = false,
                pulseOnMs = 125L,
                pulseOffMs = 135L,
                pulseJitterMs = 45L,
                layerPulseOnBase = true,
                autoRecoverMs = 0L,
                presetId = "keep_latest_all_proto",
                presetName = "Snap All Traffic"
            )
        )
    )

    @Volatile
    private var overridePresets: List<SimPreset>? = null

    val ALL: List<SimPreset>
        get() = overridePresets ?: BUILT_IN

    fun setCloudPresets(presets: List<SimPreset>?) {
        overridePresets = if (presets.isNullOrEmpty()) null else presets
    }

    fun byId(id: String): SimPreset? = ALL.firstOrNull { it.id == id }
}

data class EngineStats(
    val vpnRunning: Boolean = false,
    val impairmentActive: Boolean = false,
    val blackoutActive: Boolean = false,
    val bufferStallActive: Boolean = false,
    val pulsePhaseOn: Boolean = false,
    val presetId: String = "normal",
    val presetName: String = "Normal",
    val remainingRecoverMs: Long = 0L,
    val totalRecoverMs: Long = 0L,
    val packetsUp: Long = 0L,
    val packetsDown: Long = 0L,
    val packetsDroppedUp: Long = 0L,
    val packetsDroppedDown: Long = 0L,
    val bytesUp: Long = 0L,
    val bytesDown: Long = 0L,
    val upKbps: Double = 0.0,
    val downKbps: Double = 0.0,
    val activeTcpConns: Long = 0L,
    val activeUdpSessions: Long = 0L,
    val udpUpPps: Double = 0.0,
    val tcpUpPps: Double = 0.0,
    val avgUpPacketBytes: Int = 0,
    val addedDelayAvgMs: Int = 0,
    val addedDelayPeakMs: Int = 0,
    val statusMessage: String = "Ready — tap START ENGINE"
) {
    val totalDropped: Long get() = packetsDroppedUp + packetsDroppedDown
    val totalPackets: Long get() = packetsUp + packetsDown

    companion object {
        fun fromJson(obj: JSONObject): EngineStats = EngineStats(
            vpnRunning = obj.optBoolean("running", true),
            impairmentActive = obj.optBoolean("impairmentActive", false),
            blackoutActive = obj.optBoolean("blackoutActive", false),
            bufferStallActive = obj.optBoolean("bufferStallActive", false),
            pulsePhaseOn = obj.optBoolean("pulsePhaseOn", false),
            presetId = obj.optString("presetId", "normal"),
            presetName = obj.optString("presetName", "Normal"),
            remainingRecoverMs = obj.optLong("remainingRecoverMs", 0L),
            totalRecoverMs = obj.optLong("totalRecoverMs", 0L),
            packetsUp = obj.optLong("packetsUp", 0L),
            packetsDown = obj.optLong("packetsDown", 0L),
            packetsDroppedUp = obj.optLong("packetsDroppedUp", 0L),
            packetsDroppedDown = obj.optLong("packetsDroppedDown", 0L),
            bytesUp = obj.optLong("bytesUp", 0L),
            bytesDown = obj.optLong("bytesDown", 0L),
            upKbps = obj.optDouble("upKbps", 0.0),
            downKbps = obj.optDouble("downKbps", 0.0),
            activeTcpConns = obj.optLong("activeTcpConns", 0L),
            activeUdpSessions = obj.optLong("activeUdpSessions", 0L),
            udpUpPps = obj.optDouble("udpUpPps", 0.0),
            tcpUpPps = obj.optDouble("tcpUpPps", 0.0),
            avgUpPacketBytes = obj.optInt("avgUpPacketBytes", 0),
            addedDelayAvgMs = obj.optInt("addedDelayAvgMs", 0),
            addedDelayPeakMs = obj.optInt("addedDelayPeakMs", 0),
            statusMessage = if (obj.optBoolean("running", true)) "Engine active" else "Stopped"
        )
    }
}

data class AppTargetInfo(
    val packageName: String,
    val appName: String,
    val isSystemApp: Boolean
)

fun formatMs(ms: Long): String {
    if (ms <= 0L) return "Stays ON"
    return if (ms < 1000L) {
        "${ms}ms"
    } else if (ms % 1000L == 0L) {
        "${ms / 1000L}s"
    } else {
        String.format("%.2fs", ms / 1000.0)
    }
}

fun formatKbps(kbps: Double): String {
    return when {
        kbps >= 1000.0 -> String.format("%.1f Mbps", kbps / 1000.0)
        kbps >= 1.0 -> String.format("%.0f Kbps", kbps)
        else -> "0 Kbps"
    }
}
