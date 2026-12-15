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
            name = "1. Clean Baseline (0% Loss)",
            shortTag = "BASE",
            badgeColorHex = 0xFF10B981,
            plainEnglishDesc = "Pure NA→EU reference (+5ms, 0% loss). Use this to compare normal reloads, hit feel, and baseline UDP/TCP traffic.",
            config = ImpairmentConfig(
                enabled = true,
                udpOnly = true,
                latencyMs = 5,
                jitterMs = 5,
                maxAddedDelayMs = 20,
                lossPercent = 0.0,
                direction = TrafficDirection.UPLOAD,
                preserveOrder = true,
                autoRecoverMs = 0L,
                presetId = "clean_baseline",
                presetName = "Clean Baseline"
            )
        ),
        SimPreset(
            id = "smooth_desync_light",
            name = "2. Ladder 1: 145ms Intact Hold (0% Drop)",
            shortTag = "145MS 0%",
            badgeColorHex = 0xFF38BDF8,
            plainEnglishDesc = "0% packet loss (no reload loops!). Holds ~115–175ms then dumps ALL packets intact over a short wobbly gap — first step past PUBG's ~120ms smoothing buffer.",
            config = ImpairmentConfig(
                enabled = true,
                bufferStall = true,
                stallKeepLatest = 0,
                udpOnly = true,
                latencyMs = 5,
                jitterMs = 45,
                bimodalJitter = true,
                spikeProbPercent = 35.0,
                maxAddedDelayMs = 65,
                lossPercent = 0.0,
                direction = TrafficDirection.UPLOAD,
                preserveOrder = false,
                pulseOnMs = 145L,
                pulseOffMs = 155L,
                pulseJitterMs = 30L,
                layerPulseOnBase = true,
                autoRecoverMs = 0L,
                presetId = "smooth_desync_light",
                presetName = "Ladder 145ms 0%"
            )
        ),
        SimPreset(
            id = "smooth_desync_med",
            name = "3. Ladder 2: 195ms Intact Hold ★ (0% Drop)",
            shortTag = "195MS ★",
            badgeColorHex = 0xFFF59E0B,
            plainEnglishDesc = "START HERE: 0% packet loss (reloads stay safe!) + 160–230ms intact hold (~3–4ft strafe jump past smoothing) layered over a short out-of-order gap.",
            config = ImpairmentConfig(
                enabled = true,
                bufferStall = true,
                stallKeepLatest = 0,
                udpOnly = true,
                latencyMs = 5,
                jitterMs = 55,
                bimodalJitter = true,
                spikeProbPercent = 38.0,
                maxAddedDelayMs = 80,
                lossPercent = 0.0,
                direction = TrafficDirection.UPLOAD,
                preserveOrder = false,
                pulseOnMs = 195L,
                pulseOffMs = 165L,
                pulseJitterMs = 35L,
                layerPulseOnBase = true,
                autoRecoverMs = 0L,
                presetId = "smooth_desync_med",
                presetName = "Ladder 195ms ★"
            )
        ),
        SimPreset(
            id = "fast_micro_hitch",
            name = "4. Ladder 3: 245ms Intact Hold (0% Drop)",
            shortTag = "245MS 0%",
            badgeColorHex = 0xFFF97316,
            plainEnglishDesc = "Stronger step (205–285ms hold, 0% dropped reloads!) — pulls Team B ~4–5ft sideways per strafe to break Flagship aim-assist lock without +200ms steady base ping.",
            config = ImpairmentConfig(
                enabled = true,
                bufferStall = true,
                stallKeepLatest = 0,
                udpOnly = true,
                latencyMs = 5,
                jitterMs = 55,
                bimodalJitter = true,
                spikeProbPercent = 35.0,
                maxAddedDelayMs = 80,
                lossPercent = 0.0,
                direction = TrafficDirection.UPLOAD,
                preserveOrder = false,
                pulseOnMs = 245L,
                pulseOffMs = 175L,
                pulseJitterMs = 40L,
                layerPulseOnBase = true,
                autoRecoverMs = 0L,
                presetId = "fast_micro_hitch",
                presetName = "Ladder 245ms 0%"
            )
        ),
        SimPreset(
            id = "jiggle_clump",
            name = "5. Ladder 4: 290ms Max Hold (0% Drop)",
            shortTag = "290MS 0%",
            badgeColorHex = 0xFFA855F7,
            plainEnglishDesc = "Upper breaking-point test (245–335ms intact hold, still 0% packet loss!). Finds the exact ceiling where Flagship aim assist breaks vs where Team B feels too much hitch.",
            config = ImpairmentConfig(
                enabled = true,
                bufferStall = true,
                stallKeepLatest = 0,
                udpOnly = true,
                latencyMs = 5,
                jitterMs = 45,
                bimodalJitter = true,
                spikeProbPercent = 35.0,
                maxAddedDelayMs = 70,
                lossPercent = 0.0,
                direction = TrafficDirection.UPLOAD,
                preserveOrder = false,
                pulseOnMs = 290L,
                pulseOffMs = 190L,
                pulseJitterMs = 45L,
                layerPulseOnBase = true,
                autoRecoverMs = 0L,
                presetId = "jiggle_clump",
                presetName = "Ladder 290ms 0%"
            )
        ),
        SimPreset(
            id = "strong_ooo_0loss",
            name = "6. Big Out-of-Order +145ms (0% Drop)",
            shortTag = "OOO 145",
            badgeColorHex = 0xFF06B6D4,
            plainEnglishDesc = "No holds — pure 2-speed out-of-order (+5ms fast vs +145ms spike) + 10% duplicates, 0% dropped reloads. Tests big out-of-order jumps vs the Hold Ladder.",
            config = ImpairmentConfig(
                enabled = true,
                udpOnly = true,
                latencyMs = 5,
                jitterMs = 140,
                bimodalJitter = true,
                spikeProbPercent = 42.0,
                maxAddedDelayMs = 165,
                lossPercent = 0.0,
                dupPercent = 10.0,
                direction = TrafficDirection.UPLOAD,
                preserveOrder = false,
                autoRecoverMs = 0L,
                presetId = "strong_ooo_0loss",
                presetName = "Big OOO +145ms"
            )
        ),
        SimPreset(
            id = "all_traffic_195",
            name = "7. Ladder 2 (195ms) — ALL Traffic (UDP+TCP)",
            shortTag = "ALL 195",
            badgeColorHex = 0xFFEF4444,
            plainEnglishDesc = "Exact A/B twin of #3 applied to BOTH UDP + TCP traffic. Compare directly against #3 (and tap Copy Report to check UDP Up vs TCP Up!).",
            config = ImpairmentConfig(
                enabled = true,
                bufferStall = true,
                stallKeepLatest = 0,
                udpOnly = false,
                latencyMs = 5,
                jitterMs = 55,
                bimodalJitter = true,
                spikeProbPercent = 38.0,
                maxAddedDelayMs = 80,
                lossPercent = 0.0,
                direction = TrafficDirection.UPLOAD,
                preserveOrder = false,
                pulseOnMs = 195L,
                pulseOffMs = 165L,
                pulseJitterMs = 35L,
                layerPulseOnBase = true,
                autoRecoverMs = 0L,
                presetId = "all_traffic_195",
                presetName = "All Traffic 195ms"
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
