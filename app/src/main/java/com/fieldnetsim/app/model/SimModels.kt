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
    val flushReverse: Boolean = false,
    val udpOnly: Boolean = false,
    val minPacketBytes: Int = 0,
    val maxPacketBytes: Int = 0,
    val latencyMs: Int = 0,
    val jitterMs: Int = 0,
    val bimodalJitter: Boolean = false,
    val spikeProbPercent: Double = 35.0,
    val wavePeriodMs: Int = 0,
    val wavePeakMs: Int = 0,
    val waveShape: String = "sawtooth",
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
    val morphMode: Boolean = false,
    val autoGuardMaxLoss60s: Double = 0.0,
    val autoGuardResumeLoss60s: Double = 0.0,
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
        put("flushReverse", flushReverse)
        put("udpOnly", udpOnly)
        put("minPacketBytes", minPacketBytes)
        put("maxPacketBytes", maxPacketBytes)
        put("latencyMs", latencyMs)
        put("jitterMs", jitterMs)
        put("bimodalJitter", bimodalJitter)
        put("spikeProbPercent", spikeProbPercent)
        put("wavePeriodMs", wavePeriodMs)
        put("wavePeakMs", wavePeakMs)
        put("waveShape", waveShape)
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
        put("morphMode", morphMode)
        put("autoGuardMaxLoss60s", autoGuardMaxLoss60s)
        put("autoGuardResumeLoss60s", autoGuardResumeLoss60s)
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
        if (morphMode) return "4-Phase Continuous Anti-Adapt Morph (Upload UDP • +0–10ms • Zero Cooling)"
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
        val guardTag = if (autoGuardMaxLoss60s > 0.0) " • Auto-Guard ${autoGuardMaxLoss60s.toInt()}%→${autoGuardResumeLoss60s.toInt()}%" else ""
        val timerTag = if (autoRecoverMs > 0) " • Auto-stop ${formatMs(autoRecoverMs)}" else " • Stays ON"

        if (bufferStall) {
            val mode = when {
                stallKeepLatest > 0 -> "Keep-Latest ($stallKeepLatest)"
                flushReverse -> "Reverse Hold & Dump"
                else -> "Hold & Dump"
            }
            return "$mode ($dirTag • $scope)$loopTag$layerTag$guardTag$timerTag"
        }
        if (blackout) {
            return "Drop Stall ($dirTag • $scope)$loopTag$layerTag$guardTag$timerTag"
        }

        val parts = mutableListOf<String>()
        parts += dirTag
        if (asymmetricMode) {
            parts += "↑${latencyMs}ms ±${jitterMs}ms ${lossPercent.toInt()}%"
            parts += "↓${downLatencyMs}ms ±${downJitterMs}ms ${downLossPercent.toInt()}%"
        } else {
            if (wavePeriodMs > 0 && wavePeakMs > 0) {
                val shapeLabel = if (waveShape == "triangle") "Tri Wave" else "Saw Wave"
                parts += "$shapeLabel 0→${wavePeakMs}ms (${wavePeriodMs}ms)"
            }
            if (bimodalJitter && jitterMs > 0) {
                parts += "2-Speed ${latencyMs}ms/+${jitterMs}ms (${spikeProbPercent.toInt()}%)"
            } else {
                if (latencyMs > 0) parts += "${latencyMs}ms delay"
                if (jitterMs > 0) parts += "±${jitterMs}ms wobble"
            }
            if (maxAddedDelayMs > 0) parts += "Cap ${maxAddedDelayMs}ms"
            if (minPacketBytes > 0 || maxPacketBytes > 0) {
                val lo = if (minPacketBytes > 0) "${minPacketBytes}B" else "0B"
                val hi = if (maxPacketBytes > 0) "${maxPacketBytes}B" else "∞"
                parts += "Size $lo–$hi"
            }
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
            flushReverse = obj.optBoolean("flushReverse", false),
            udpOnly = obj.optBoolean("udpOnly", false),
            minPacketBytes = obj.optInt("minPacketBytes", 0),
            maxPacketBytes = obj.optInt("maxPacketBytes", 0),
            latencyMs = obj.optInt("latencyMs", 0),
            jitterMs = obj.optInt("jitterMs", 0),
            bimodalJitter = obj.optBoolean("bimodalJitter", false),
            spikeProbPercent = obj.optDouble("spikeProbPercent", 35.0),
            wavePeriodMs = obj.optInt("wavePeriodMs", 0),
            wavePeakMs = obj.optInt("wavePeakMs", 0),
            waveShape = obj.optString("waveShape", "sawtooth").ifBlank { "sawtooth" },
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
            morphMode = obj.optBoolean("morphMode", false),
            autoGuardMaxLoss60s = obj.optDouble("autoGuardMaxLoss60s", 0.0),
            autoGuardResumeLoss60s = obj.optDouble("autoGuardResumeLoss60s", 0.0),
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
            name = "1. Clean Baseline (Fast UDP)",
            shortTag = "BASE",
            badgeColorHex = 0xFF10B981,
            plainEnglishDesc = "Pure Fast-Path Raw UDP baseline (+0ms, 0% loss). Tests the lower baseline MS without gVisor overhead and captures clean Packet-Size X-Ray.",
            config = ImpairmentConfig(
                enabled = true,
                udpOnly = true,
                latencyMs = 0,
                jitterMs = 0,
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
            name = "2. Sawtooth Wave 75ms (Ultra-Low MS)",
            shortTag = "WAVE 75",
            badgeColorHex = 0xFF38BDF8,
            plainEnglishDesc = "Only ~+35ms avg MS (0% loss)! Continuously bends 100% of 60Hz UDP packet timing (0→75ms→0ms wave) so aim assist loses smooth speed lock without freezing shots.",
            config = ImpairmentConfig(
                enabled = true,
                udpOnly = true,
                latencyMs = 0,
                jitterMs = 15,
                wavePeriodMs = 260,
                wavePeakMs = 75,
                waveShape = "sawtooth",
                maxAddedDelayMs = 95,
                lossPercent = 0.0,
                direction = TrafficDirection.UPLOAD,
                preserveOrder = false,
                autoRecoverMs = 0L,
                presetId = "smooth_desync_light",
                presetName = "Wave 75ms Low-MS"
            )
        ),
        SimPreset(
            id = "smooth_desync_med",
            name = "3. Sawtooth Wave 115ms ★ (Start Here)",
            shortTag = "WAVE 115★",
            badgeColorHex = 0xFFF59E0B,
            plainEnglishDesc = "START HERE (~+50ms avg MS, 0% loss): Warps 100% of 60Hz UDP updates (no smooth fast lane!) to break Flagship aim-assist lock while keeping Team B shots responsive.",
            config = ImpairmentConfig(
                enabled = true,
                udpOnly = true,
                latencyMs = 0,
                jitterMs = 22,
                bimodalJitter = true,
                spikeProbPercent = 35.0,
                wavePeriodMs = 310,
                wavePeakMs = 115,
                waveShape = "sawtooth",
                maxAddedDelayMs = 140,
                lossPercent = 0.0,
                direction = TrafficDirection.UPLOAD,
                preserveOrder = false,
                autoRecoverMs = 0L,
                presetId = "smooth_desync_med",
                presetName = "Wave 115ms ★"
            )
        ),
        SimPreset(
            id = "fast_micro_hitch",
            name = "4. Ambush Reverse 145ms (Low Avg MS)",
            shortTag = "AMB 145",
            badgeColorHex = 0xFFF97316,
            plainEnglishDesc = "Beats adaptive smoothers: stays clean +0ms for 650ms (low MS, fast shots), then fires a sharp 145ms newest-first Reverse Flush (0% loss, no reload loops).",
            config = ImpairmentConfig(
                enabled = true,
                bufferStall = true,
                stallKeepLatest = 0,
                flushReverse = true,
                udpOnly = true,
                latencyMs = 0,
                jitterMs = 0,
                lossPercent = 0.0,
                direction = TrafficDirection.UPLOAD,
                preserveOrder = false,
                pulseOnMs = 145L,
                pulseOffMs = 650L,
                pulseJitterMs = 45L,
                layerPulseOnBase = false,
                autoRecoverMs = 0L,
                presetId = "fast_micro_hitch",
                presetName = "Ambush Rev 145ms"
            )
        ),
        SimPreset(
            id = "jiggle_clump",
            name = "5. Tight 30 Kbps Pacer (60Hz Stretch)",
            shortTag = "30K PACE",
            badgeColorHex = 0xFFA855F7,
            plainEnglishDesc = "Built from your 38 Kbps report: gently squeezes upload to 30 Kbps (110ms cap, 0% intentional loss) to organically stretch & clump 60Hz timing like weak cellular upload.",
            config = ImpairmentConfig(
                enabled = true,
                udpOnly = true,
                latencyMs = 0,
                jitterMs = 18,
                maxAddedDelayMs = 115,
                lossPercent = 0.0,
                upBandwidthKbps = 30,
                queueBacklogMs = 110,
                direction = TrafficDirection.UPLOAD,
                preserveOrder = false,
                pulseOnMs = 420L,
                pulseOffMs = 360L,
                pulseJitterMs = 80L,
                layerPulseOnBase = false,
                autoRecoverMs = 0L,
                presetId = "jiggle_clump",
                presetName = "Tight 30K Pacer"
            )
        ),
        SimPreset(
            id = "strong_ooo_0loss",
            name = "6. Heavy Sawtooth 155ms (0% Loss)",
            shortTag = "WAVE 155",
            badgeColorHex = 0xFF06B6D4,
            plainEnglishDesc = "Stronger wave test (~+70ms avg MS, 0% loss): 0→155ms sawtooth + 35ms bimodal spikes across 100% of UDP packets (fixes Pack v5 #6's 58% smooth fast-lane flaw).",
            config = ImpairmentConfig(
                enabled = true,
                udpOnly = true,
                latencyMs = 0,
                jitterMs = 35,
                bimodalJitter = true,
                spikeProbPercent = 45.0,
                wavePeriodMs = 380,
                wavePeakMs = 155,
                waveShape = "sawtooth",
                maxAddedDelayMs = 180,
                lossPercent = 0.0,
                direction = TrafficDirection.UPLOAD,
                preserveOrder = false,
                autoRecoverMs = 0L,
                presetId = "strong_ooo_0loss",
                presetName = "Heavy Wave 155ms"
            )
        ),
        SimPreset(
            id = "all_traffic_195",
            name = "7. Sharp Ambush Reverse 190ms (0% Loss)",
            shortTag = "AMB 190",
            badgeColorHex = 0xFFEF4444,
            plainEnglishDesc = "Clean +0ms for 520ms (keeps MS low) → sharp 190ms newest-first Reverse Flush (0% loss). Strongest single break without nonstop MS bloat.",
            config = ImpairmentConfig(
                enabled = true,
                bufferStall = true,
                stallKeepLatest = 0,
                flushReverse = true,
                udpOnly = true,
                latencyMs = 0,
                jitterMs = 0,
                lossPercent = 0.0,
                direction = TrafficDirection.UPLOAD,
                preserveOrder = false,
                pulseOnMs = 190L,
                pulseOffMs = 520L,
                pulseJitterMs = 55L,
                layerPulseOnBase = false,
                autoRecoverMs = 0L,
                presetId = "all_traffic_195",
                presetName = "Ambush Rev 190ms"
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
    val autoGuardCooling: Boolean = false,
    val morphPhase: Int = 0,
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
    val downUdpPps: Double = 0.0,
    val tcpUpPps: Double = 0.0,
    val avgUpPacketBytes: Int = 0,
    val avgTcpPacketBytes: Int = 0,
    val addedDelayAvgMs: Int = 0,
    val addedDelayPeakMs: Int = 0,
    val rollingLoss30s: Double = 0.0,
    val rollingLoss60s: Double = 0.0,
    val udpSizeTiny: Long = 0L,
    val udpSizeSmall: Long = 0L,
    val udpSizeMed: Long = 0L,
    val udpSizeLarge: Long = 0L,
    val topUdpPort: Int = 0,
    val topUdpPortPkts: Long = 0L,
    val topUdpServer: String = "",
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
            autoGuardCooling = obj.optBoolean("autoGuardCooling", false),
            morphPhase = obj.optInt("morphPhase", 0),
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
            downUdpPps = obj.optDouble("downUdpPps", 0.0),
            tcpUpPps = obj.optDouble("tcpUpPps", 0.0),
            avgUpPacketBytes = obj.optInt("avgUpPacketBytes", 0),
            avgTcpPacketBytes = obj.optInt("avgTcpPacketBytes", 0),
            addedDelayAvgMs = obj.optInt("addedDelayAvgMs", 0),
            addedDelayPeakMs = obj.optInt("addedDelayPeakMs", 0),
            rollingLoss30s = obj.optDouble("rollingLoss30s", 0.0),
            rollingLoss60s = obj.optDouble("rollingLoss60s", 0.0),
            udpSizeTiny = obj.optLong("udpSizeTiny", 0L),
            udpSizeSmall = obj.optLong("udpSizeSmall", 0L),
            udpSizeMed = obj.optLong("udpSizeMed", 0L),
            udpSizeLarge = obj.optLong("udpSizeLarge", 0L),
            topUdpPort = obj.optInt("topUdpPort", 0),
            topUdpPortPkts = obj.optLong("topUdpPortPkts", 0L),
            topUdpServer = obj.optString("topUdpServer", ""),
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
