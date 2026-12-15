package com.fieldnetsim.app.model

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
        subtitle = "4 instant buttons (Normal, Choppy, Hitch, Chaos) right on top of the game"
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
            enabled = obj.optBoolean("enabled", false),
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
)

object SimPresets {
    val ALL: List<SimPreset> = listOf(
        SimPreset(
            id = "mild_shaky",
            name = "1. Mild Shaky Baseline",
            shortTag = "MILD",
            badgeColorHex = 0xFF10B981,
            plainEnglishDesc = "Everyday slightly shaky Wi-Fi. Team A's aim assist should stay smooth here — if it already slips, there is a big netcode bug.",
            config = ImpairmentConfig(
                enabled = true,
                udpOnly = true,
                latencyMs = 40,
                jitterMs = 30,
                lossPercent = 2.0,
                burstCorrelation = 0.0,
                direction = TrafficDirection.BOTH,
                preserveOrder = true,
                autoRecoverMs = 0L,
                presetId = "mild_shaky",
                presetName = "Mild Baseline"
            )
        ),
        SimPreset(
            id = "choppy_upload",
            name = "2. Choppy Upload (Aim-Assist)",
            shortTag = "CHOPPY",
            badgeColorHex = 0xFFF59E0B,
            plainEnglishDesc = "START HERE: Keeps Team B receiving hits smoothly, while Team B's outgoing movement arrives in choppy clumps. Great for testing aim-assist slip!",
            config = ImpairmentConfig(
                enabled = true,
                udpOnly = true,
                latencyMs = 70,
                jitterMs = 75,
                lossPercent = 8.0,
                burstCorrelation = 50.0,
                direction = TrafficDirection.UPLOAD,
                preserveOrder = true,
                autoRecoverMs = 0L,
                presetId = "choppy_upload",
                presetName = "Choppy Upload"
            )
        ),
        SimPreset(
            id = "out_of_order",
            name = "3. Out-of-Order Upload (Snap)",
            shortTag = "REORDER",
            badgeColorHex = 0xFFA855F7,
            plainEnglishDesc = "Scrambles Team B's outgoing movement order so older steps arrive after newer ones — tests if Team B snaps back-and-forth on Team A's screen.",
            config = ImpairmentConfig(
                enabled = true,
                udpOnly = true,
                latencyMs = 85,
                jitterMs = 80,
                lossPercent = 3.0,
                burstCorrelation = 20.0,
                direction = TrafficDirection.UPLOAD,
                preserveOrder = false,
                autoRecoverMs = 0L,
                presetId = "out_of_order",
                presetName = "Out-of-Order"
            )
        ),
        SimPreset(
            id = "hold_dump_loop",
            name = "4. Hold & Dump Loop (Hitch)",
            shortTag = "HITCH",
            badgeColorHex = 0xFFF97316,
            plainEnglishDesc = "Holds Team B's outgoing movement for 0.32s then dumps it all at once every 1.7s — copies real bad Wi-Fi / 5G micro-freezes hands-free!",
            config = ImpairmentConfig(
                enabled = true,
                bufferStall = true,
                udpOnly = true,
                direction = TrafficDirection.UPLOAD,
                pulseOnMs = 320L,
                pulseOffMs = 1400L,
                autoRecoverMs = 0L,
                presetId = "hold_dump_loop",
                presetName = "Hold & Dump"
            )
        ),
        SimPreset(
            id = "tiny_drop_loop",
            name = "5. Micro-Drop Loop (Gaps)",
            shortTag = "GAPS",
            badgeColorHex = 0xFFEC4899,
            plainEnglishDesc = "Silently deletes 0.35s of outgoing movement every 1.7s while staying online — tests if missing chunks make Team B jump and drop aim assist.",
            config = ImpairmentConfig(
                enabled = true,
                blackout = true,
                udpOnly = true,
                direction = TrafficDirection.UPLOAD,
                pulseOnMs = 350L,
                pulseOffMs = 1350L,
                autoRecoverMs = 0L,
                presetId = "tiny_drop_loop",
                presetName = "Micro-Drop Loop"
            )
        ),
        SimPreset(
            id = "choked_upload",
            name = "6. Squeezed Upload (50 Kbps)",
            shortTag = "50K UP",
            badgeColorHex = 0xFF38BDF8,
            plainEnglishDesc = "Squeezes upload down to a thin 50 Kbps pipe so game movement backs up in line — like someone uploading videos on the same home Wi-Fi.",
            config = ImpairmentConfig(
                enabled = true,
                udpOnly = false,
                latencyMs = 45,
                jitterMs = 35,
                lossPercent = 3.0,
                burstCorrelation = 25.0,
                upBandwidthKbps = 50,
                direction = TrafficDirection.UPLOAD,
                preserveOrder = true,
                autoRecoverMs = 0L,
                presetId = "choked_upload",
                presetName = "50k Squeezed"
            )
        ),
        SimPreset(
            id = "heavy_chaos",
            name = "7. Heavy Upload Chaos (Stress)",
            shortTag = "CHAOS",
            badgeColorHex = 0xFFEF4444,
            plainEnglishDesc = "Heavy continuous bad upload stress test (clumped jitter + 15% burst loss) while Team B stays connected — finds the exact breaking point.",
            config = ImpairmentConfig(
                enabled = true,
                udpOnly = true,
                latencyMs = 110,
                jitterMs = 150,
                lossPercent = 15.0,
                burstCorrelation = 55.0,
                direction = TrafficDirection.UPLOAD,
                preserveOrder = true,
                autoRecoverMs = 0L,
                presetId = "heavy_chaos",
                presetName = "Upload Chaos"
            )
        )
    )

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
