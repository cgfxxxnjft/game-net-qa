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
    val udpOnly: Boolean = false,
    val latencyMs: Int = 0,
    val jitterMs: Int = 0,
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
        put("udpOnly", udpOnly)
        put("latencyMs", latencyMs)
        put("jitterMs", jitterMs)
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
        val loopTag = if (pulseOnMs > 0 && pulseOffMs > 0) {
            " • Loop ${formatMs(pulseOnMs)} ON / ${formatMs(pulseOffMs)} OFF"
        } else ""
        val timerTag = if (autoRecoverMs > 0) " • Auto-stop ${formatMs(autoRecoverMs)}" else " • Stays ON"

        if (bufferStall) {
            return "Hold & Dump ($dirTag • $scope)$loopTag$timerTag"
        }
        if (blackout) {
            return "Drop Stall ($dirTag • $scope)$loopTag$timerTag"
        }

        val parts = mutableListOf<String>()
        parts += dirTag
        if (asymmetricMode) {
            parts += "↑${latencyMs}ms ±${jitterMs}ms ${lossPercent.toInt()}%"
            parts += "↓${downLatencyMs}ms ±${downJitterMs}ms ${downLossPercent.toInt()}%"
        } else {
            if (latencyMs > 0) parts += "${latencyMs}ms delay"
            if (jitterMs > 0) parts += "±${jitterMs}ms wobble"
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
            udpOnly = obj.optBoolean("udpOnly", false),
            latencyMs = obj.optInt("latencyMs", 0),
            jitterMs = obj.optInt("jitterMs", 0),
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
            name = "1. Clean Baseline (Must Pass)",
            shortTag = "BASE",
            badgeColorHex = 0xFF10B981,
            plainEnglishDesc = "Light everyday Wi-Fi wobble. Team A's aim assist MUST feel 100% smooth here.",
            config = ImpairmentConfig(
                enabled = true,
                udpOnly = true,
                latencyMs = 40,
                jitterMs = 25,
                lossPercent = 2.0,
                burstCorrelation = 0.0,
                direction = TrafficDirection.BOTH,
                preserveOrder = true,
                autoRecoverMs = 0L,
                presetId = "clean_baseline",
                presetName = "Clean Baseline"
            )
        ),
        SimPreset(
            id = "smooth_desync_light",
            name = "2. Smooth Desync — Light",
            shortTag = "SMOOTH-L",
            badgeColorHex = 0xFF38BDF8,
            plainEnglishDesc = "Stays inside PUBG-style character smoothing so Team B looks smooth on Team A's screen while testing subtle hitbox trail & aim-assist slip.",
            config = ImpairmentConfig(
                enabled = true,
                udpOnly = true,
                latencyMs = 65,
                jitterMs = 45,
                lossPercent = 4.0,
                burstCorrelation = 35.0,
                direction = TrafficDirection.UPLOAD,
                preserveOrder = true,
                autoRecoverMs = 0L,
                presetId = "smooth_desync_light",
                presetName = "Smooth Light"
            )
        ),
        SimPreset(
            id = "smooth_desync_med",
            name = "3. Smooth Desync — Sweet Spot ★",
            shortTag = "SMOOTH",
            badgeColorHex = 0xFFF59E0B,
            plainEnglishDesc = "START HERE: Built for PUBG-style netcode. Keeps Team B looking mostly normal while separating visual body from server hitbox on fast left/right strafes!",
            config = ImpairmentConfig(
                enabled = true,
                udpOnly = true,
                latencyMs = 85,
                jitterMs = 65,
                lossPercent = 6.0,
                burstCorrelation = 45.0,
                direction = TrafficDirection.UPLOAD,
                preserveOrder = true,
                autoRecoverMs = 0L,
                presetId = "smooth_desync_med",
                presetName = "Smooth Sweet"
            )
        ),
        SimPreset(
            id = "fast_micro_hitch",
            name = "4. Fast Micro-Hitch (0.18s / 0.45s)",
            shortTag = "HITCH",
            badgeColorHex = 0xFFF97316,
            plainEnglishDesc = "Short 0.18s Hold & Dump every 0.45s (no long 1.4s normal gap!). Fast enough to fire 2–3 times inside EVERY 1v1 spray without obvious big teleports.",
            config = ImpairmentConfig(
                enabled = true,
                bufferStall = true,
                udpOnly = true,
                direction = TrafficDirection.UPLOAD,
                pulseOnMs = 180L,
                pulseOffMs = 450L,
                autoRecoverMs = 0L,
                presetId = "fast_micro_hitch",
                presetName = "Fast Hitch"
            )
        ),
        SimPreset(
            id = "jiggle_clump",
            name = "5. Strong Jiggle Clump (Aim Break)",
            shortTag = "CLUMP",
            badgeColorHex = 0xFFA855F7,
            plainEnglishDesc = "Stronger upload packet clumping + 9% burst loss. Team B stays online and takes damage, while fast strafes heavily stress Team A's aim-assist lock.",
            config = ImpairmentConfig(
                enabled = true,
                udpOnly = true,
                latencyMs = 95,
                jitterMs = 95,
                lossPercent = 9.0,
                burstCorrelation = 55.0,
                direction = TrafficDirection.UPLOAD,
                preserveOrder = true,
                autoRecoverMs = 0L,
                presetId = "jiggle_clump",
                presetName = "Jiggle Clump"
            )
        ),
        SimPreset(
            id = "tight_55k_up",
            name = "6. Tight Upload Pipe (55 Kbps)",
            shortTag = "55K UP",
            badgeColorHex = 0xFF06B6D4,
            plainEnglishDesc = "Squeezes Team B's upload to 55 Kbps so movement queues up smoothly behind the real player — just like busy home Wi-Fi.",
            config = ImpairmentConfig(
                enabled = true,
                udpOnly = false,
                latencyMs = 45,
                jitterMs = 35,
                lossPercent = 3.0,
                burstCorrelation = 25.0,
                upBandwidthKbps = 55,
                direction = TrafficDirection.UPLOAD,
                preserveOrder = true,
                autoRecoverMs = 0L,
                presetId = "tight_55k_up",
                presetName = "55k Upload"
            )
        ),
        SimPreset(
            id = "heavy_hitch_stress",
            name = "7. Visible Snap Stress (0.30s / 0.55s)",
            shortTag = "SNAP",
            badgeColorHex = 0xFFEF4444,
            plainEnglishDesc = "Heavy upper-limit test: 0.30s Hold & Dump every 0.55s. Finds the breaking point where smoothing gives up and Team B visibly jumps.",
            config = ImpairmentConfig(
                enabled = true,
                bufferStall = true,
                udpOnly = true,
                direction = TrafficDirection.UPLOAD,
                pulseOnMs = 300L,
                pulseOffMs = 550L,
                autoRecoverMs = 0L,
                presetId = "heavy_hitch_stress",
                presetName = "Snap Stress"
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
