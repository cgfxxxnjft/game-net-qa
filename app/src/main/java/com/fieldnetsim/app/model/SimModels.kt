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
    val flushTailDelayMs: Int = 0,
    val splitHoldMinBytes: Int = 0,
    val splitFirstFast: Boolean = false,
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
    val doubleTapOn2Ms: Long = 0L,
    val doubleTapGapMs: Long = 0L,
    val combatSurgeMode: Boolean = false,
    val cruiseOnMs: Long = 0L,
    val cruiseOffMs: Long = 0L,
    val surgeHoldMs: Long = 0L,
    val morphMode: Boolean = false,
    val morphStyle: String = "hybrid",
    val morphOnScalePct: Int = 100,
    val morphOffScalePct: Int = 100,
    val morphMinSec: Int = 0,
    val morphMaxSec: Int = 0,
    val serverAdaptive: Boolean = false,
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
        put("flushTailDelayMs", flushTailDelayMs)
        put("splitHoldMinBytes", splitHoldMinBytes)
        put("splitFirstFast", splitFirstFast)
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
        put("doubleTapOn2Ms", doubleTapOn2Ms)
        put("doubleTapGapMs", doubleTapGapMs)
        put("combatSurgeMode", combatSurgeMode)
        put("cruiseOnMs", cruiseOnMs)
        put("cruiseOffMs", cruiseOffMs)
        put("surgeHoldMs", surgeHoldMs)
        put("morphMode", morphMode)
        put("morphStyle", morphStyle)
        put("morphOnScalePct", morphOnScalePct)
        put("morphOffScalePct", morphOffScalePct)
        put("morphMinSec", morphMinSec)
        put("morphMaxSec", morphMaxSec)
        put("serverAdaptive", serverAdaptive)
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
        val sizeTag = when {
            minPacketBytes > 0 && maxPacketBytes > 0 -> " • ${minPacketBytes}–${maxPacketBytes}B"
            maxPacketBytes > 0 -> " • <=${maxPacketBytes}B Bullet-Safe"
            minPacketBytes > 0 -> " • >=${minPacketBytes}B"
            else -> " • ALL UDP"
        }
        val adaptTag = if (serverAdaptive) " • Auto 28/s Boost" else ""
        if (combatSurgeMode) return "2-Gear Combat-Surge Double-Tap (G1 ~15% Stealth -> G2 Gunfight Surge$sizeTag • +0ms Ping)"
        if (morphMode) {
            val secTag = if (morphMinSec > 0 && morphMaxSec > 0) "${morphMinSec}-${morphMaxSec}s" else if (morphStyle == "classic") "12-18s" else "8-13s"
            val splitLo = if (splitHoldMinBytes > 0) splitHoldMinBytes else 85
            val splitHi = if (maxPacketBytes > 0) "${maxPacketBytes}B" else "∞"
            val firstTag = if (splitFirstFast) " • 1st-Shot +0ms" else ""
            val tailTag = if (flushTailDelayMs > 0) " • +${flushTailDelayMs}ms Tail" else " • 0ms Tail"
            return when (morphStyle) {
                "anti_fade_morph" -> "Anti-Fade 3-Sig Morph (Random $secTag • Fast-First Split <-> Pure-0ms Reset <-> Split DT • $splitLo–$splitHi Shield)"
                "anti_fade_pulse" -> "Wave-Loss Anti-Fade Morph (Random $secTag • 19%–30% Shift • Heavy Split <-> Light Breaker <-> Pure-0ms)"
                "split_morph" -> "Split-Size Morph Shield (Random $secTag • Drop <${splitLo}B + Rev $splitLo–$splitHi$firstTag$tailTag)"
                "pure0ms_fixed" -> "Fixed Pure-0ms Heavy Morph (Random $secTag • Tight DT/Wild/Heavy$sizeTag • +0ms Ping)"
                "pure0ms_max" -> "MAX Pure-0ms Morph (Random $secTag Heavy DT/Wild/Tight$adaptTag$sizeTag • +0ms Ping)"
                "pure0ms" -> "Adaptive Pure-0ms Morph (Random $secTag DT/Wild/Rapid$adaptTag$sizeTag • +0ms Ping)"
                "classic" -> "Classic Pack v14 #4 Morph (Fixed $secTag DT->Wild->Micro-OOO$sizeTag • +1–2ms)"
                else -> "Adaptive Hybrid Morph (Random $secTag DT/Wild/Tight-OOO$adaptTag$sizeTag • +1–2ms)"
            }
        }
        val scope = if (udpOnly) "Game UDP Only" else "All Traffic"
        val dirTag = when {
            asymmetricMode -> "Separate Up/Down"
            direction == TrafficDirection.UPLOAD -> "Upload Only"
            direction == TrafficDirection.DOWNLOAD -> "Download Only"
            else -> "Up & Down"
        }
        val randTag = if (pulseJitterMs > 0) " ±${pulseJitterMs}ms" else ""
        val loopTag = when {
            doubleTapOn2Ms > 0 && doubleTapGapMs > 0 && pulseOnMs > 0 && pulseOffMs > 0 ->
                " • Double-Tap ${pulseOnMs}/${doubleTapGapMs}/${doubleTapOn2Ms}/${pulseOffMs}ms$randTag"
            pulseOnMs > 0 && pulseOffMs > 0 ->
                " • Loop ${formatMs(pulseOnMs)}/${formatMs(pulseOffMs)}$randTag"
            else -> ""
        }
        val layerTag = if (layerPulseOnBase) {
            if (lossPercent > 0.0) " • Layered ${lossPercent.toInt()}% Gap" else " • Layered Gap"
        } else ""
        val guardTag = if (autoGuardMaxLoss60s > 0.0) " • Auto-Guard ${autoGuardMaxLoss60s.toInt()}%→${autoGuardResumeLoss60s.toInt()}%" else ""
        val timerTag = if (autoRecoverMs > 0) " • Auto-stop ${formatMs(autoRecoverMs)}" else " • Stays ON"

        if (bufferStall) {
            val mode = when {
                stallKeepLatest > 0 -> "Keep-Latest ($stallKeepLatest)"
                flushReverse && flushTailDelayMs > 0 -> "Split-Tick Reverse (+${flushTailDelayMs}ms tail)"
                flushReverse -> "Instant Reverse Hold"
                else -> "Hold & Dump"
            }
            return "$mode ($dirTag • $scope$sizeTag)$loopTag$adaptTag$layerTag$guardTag$timerTag"
        }
        if (blackout) {
            val firstTag = if (splitFirstFast) " + 1st-Shot 0ms" else ""
            val splitTag = if (splitHoldMinBytes > 0) " • Split-Shield (<${splitHoldMinBytes}B Drop$firstTag)" else ""
            return "Drop Stall ($dirTag • $scope$sizeTag$splitTag)$loopTag$adaptTag$layerTag$guardTag$timerTag"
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
        return parts.joinToString(" • ") + loopTag + adaptTag + if (autoRecoverMs > 0) " • Auto ${formatMs(autoRecoverMs)}" else ""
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
            flushTailDelayMs = obj.optInt("flushTailDelayMs", 0),
            splitHoldMinBytes = obj.optInt("splitHoldMinBytes", 0),
            splitFirstFast = obj.optBoolean("splitFirstFast", false),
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
            doubleTapOn2Ms = obj.optLong("doubleTapOn2Ms", 0L),
            doubleTapGapMs = obj.optLong("doubleTapGapMs", 0L),
            combatSurgeMode = obj.optBoolean("combatSurgeMode", false),
            cruiseOnMs = obj.optLong("cruiseOnMs", 0L),
            cruiseOffMs = obj.optLong("cruiseOffMs", 0L),
            surgeHoldMs = obj.optLong("surgeHoldMs", 0L),
            morphMode = obj.optBoolean("morphMode", false),
            morphStyle = obj.optString("morphStyle", "hybrid").ifBlank { "hybrid" },
            morphOnScalePct = obj.optInt("morphOnScalePct", 100),
            morphOffScalePct = obj.optInt("morphOffScalePct", 100),
            morphMinSec = obj.optInt("morphMinSec", 0),
            morphMaxSec = obj.optInt("morphMaxSec", 0),
            serverAdaptive = obj.optBoolean("serverAdaptive", false),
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
    // Go-simulated & verified Pack v19 built directly into v1.3.8 (100% FIXED No-Boost, ranked #1 MILDEST -> #7 STRONGEST; Quick Dock IDs preserved!)
    val BUILT_IN: List<SimPreset> = listOf(
        SimPreset(
            id = "safe_shield_dtap",
            name = "1. Zero-Loss Full-Move Reverse (<=130B, 0% Drop)",
            shortTag = "REV 0% ALL",
            badgeColorHex = 0xFF10B981,
            plainEnglishDesc = "MILDEST / 0.0% PACKET LOSS EVERYWHERE (>130B gunfire +0ms, 100% FIXED): Holds <=130B movement for just 58ms and instant-reverses every 130ms (0ms tail) so ZERO bullets or reloads drop. Honest note: adds ~12-16ms avg ping since small packets are included.",
            config = ImpairmentConfig(
                enabled = true,
                blackout = false,
                bufferStall = true,
                flushReverse = true,
                flushTailDelayMs = 0,
                udpOnly = true,
                minPacketBytes = 0,
                maxPacketBytes = 130,
                direction = TrafficDirection.UPLOAD,
                preserveOrder = false,
                serverAdaptive = false,
                pulseOnMs = 58L,
                pulseOffMs = 130L,
                pulseJitterMs = 12L,
                presetId = "safe_shield_dtap",
                presetName = "ZeroLoss FullRev"
            )
        ),
        SimPreset(
            id = "smooth_desync_light",
            name = "2. Benchmark: Pack v18 #7 Split Morph (Bug-Fixed)",
            shortTag = "v18 #7 FIX",
            badgeColorHex = 0xFF38BDF8,
            plainEnglishDesc = "6TH / CLEAN BENCHMARK OF PACK v18 #7 (~28% loss, 0% bullet loss, 100% FIXED): Exact Pack v18 #7 timings running on v1.3.8 with the +262ms trapped-packet race bug fixed and Double-Tap tail capped at 24ms for fair side-by-side testing.",
            config = ImpairmentConfig(
                enabled = true,
                blackout = true,
                flushReverse = true,
                flushTailDelayMs = 34,
                splitHoldMinBytes = 85,
                splitFirstFast = false,
                udpOnly = true,
                maxPacketBytes = 130,
                direction = TrafficDirection.UPLOAD,
                preserveOrder = false,
                morphMode = true,
                morphStyle = "split_morph",
                morphMinSec = 6,
                morphMaxSec = 10,
                serverAdaptive = false,
                presetId = "smooth_desync_light",
                presetName = "Ref v18 #7 Fix"
            )
        ),
        SimPreset(
            id = "smooth_desync_med",
            name = "3. Tight Pure-0ms Morph (<=130B, Strict +0ms/0ms)",
            shortTag = "PURE0 TIGHT",
            badgeColorHex = 0xFF06B6D4,
            plainEnglishDesc = "5TH / STRICT +0ms ZERO-JITTER SHORT-GAP MORPH (+0ms avg / +0ms pk, ~31-33% loss, >130B bullets clean, 100% FIXED): 10% tighter clean gaps than Pack v18 #5 with random 5-9s shifts while staying safely below the 35% bullet-eating cliff.",
            config = ImpairmentConfig(
                enabled = true,
                blackout = true,
                udpOnly = true,
                maxPacketBytes = 130,
                direction = TrafficDirection.UPLOAD,
                preserveOrder = false,
                morphMode = true,
                morphStyle = "pure0ms_fixed",
                morphOnScalePct = 100,
                morphOffScalePct = 90,
                morphMinSec = 5,
                morphMaxSec = 9,
                serverAdaptive = false,
                presetId = "smooth_desync_med",
                presetName = "Tight Pure0 Morph"
            )
        ),
        SimPreset(
            id = "fast_micro_hitch",
            name = "4. Heavy Solid Split 96/120 (0% Bullet Drop, 0ms Tail)",
            shortTag = "SPLIT 96 ★",
            badgeColorHex = 0xFFF59E0B,
            plainEnglishDesc = "4TH / CONSTANT MAX-PUNCH SOLID HOLES (~29% loss, 0% bullet loss on 85-130B & >130B, 0ms tail, 100% FIXED): Heavy 77-116ms solid movement holes with tiny 120ms gaps and instant reverse flush (no +34ms tail).",
            config = ImpairmentConfig(
                enabled = true,
                blackout = true,
                flushReverse = true,
                flushTailDelayMs = 0,
                splitHoldMinBytes = 85,
                splitFirstFast = false,
                udpOnly = true,
                maxPacketBytes = 130,
                direction = TrafficDirection.UPLOAD,
                preserveOrder = false,
                serverAdaptive = false,
                pulseOnMs = 96L,
                pulseOffMs = 120L,
                pulseJitterMs = 20L,
                presetId = "fast_micro_hitch",
                presetName = "Heavy Split 96/120"
            )
        ),
        SimPreset(
            id = "jiggle_clump",
            name = "5. First-Shot Fast Split Morph ★ (1st +0ms A/B Test)",
            shortTag = "1ST-SHOT ★",
            badgeColorHex = 0xFFF97316,
            plainEnglishDesc = "3RD / FIRST-SHOT +0ms A/B TEST (~28% loss, 0% bullet loss, +0-1ms avg delay, 100% FIXED): Lets your very first 85-130B bullet in every drop fly out instantly at +0ms (softer movement hole, faster trigger pull vs #7/#6).",
            config = ImpairmentConfig(
                enabled = true,
                blackout = true,
                flushReverse = true,
                flushTailDelayMs = 0,
                splitHoldMinBytes = 85,
                splitFirstFast = true,
                udpOnly = true,
                maxPacketBytes = 130,
                direction = TrafficDirection.UPLOAD,
                preserveOrder = false,
                morphMode = true,
                morphStyle = "split_morph",
                morphMinSec = 5,
                morphMaxSec = 9,
                serverAdaptive = false,
                presetId = "jiggle_clump",
                presetName = "1st-Shot Split ★"
            )
        ),
        SimPreset(
            id = "strong_ooo_0loss",
            name = "6. Wave-Loss Anti-Fade Morph ★ (19–30% Shift)",
            shortTag = "WAVE FADE ★",
            badgeColorHex = 0xFFA855F7,
            plainEnglishDesc = "2ND / VARYING-LOSS + ZERO-JITTER ANTI-FADE MORPH (Random 5-9s, solid 0ms-tail holes, 100% FIXED): Shifts BOTH loss rate (19% Light Breaker <-> 30% Heavy Split) AND arrival jitter (+0ms Pure reset <-> Split) so the server never sees a flat 28% line!",
            config = ImpairmentConfig(
                enabled = true,
                blackout = true,
                flushReverse = true,
                flushTailDelayMs = 0,
                splitHoldMinBytes = 85,
                splitFirstFast = false,
                udpOnly = true,
                maxPacketBytes = 130,
                direction = TrafficDirection.UPLOAD,
                preserveOrder = false,
                morphMode = true,
                morphStyle = "anti_fade_pulse",
                morphMinSec = 5,
                morphMaxSec = 9,
                serverAdaptive = false,
                presetId = "strong_ooo_0loss",
                presetName = "Wave Anti-Fade ★"
            )
        ),
        SimPreset(
            id = "all_traffic_195",
            name = "7. Anti-Fade 3-Sig Morph ★ (Solid 0ms-Tail)",
            shortTag = "ANTI-FADE ★",
            badgeColorHex = 0xFFEF4444,
            plainEnglishDesc = "STRONGEST / ANTI-FADE 3-SIGNATURE MORPH (Random 5-9s, solid 0ms-tail holes, 100% FIXED): Rotates Solid Split Shield (92/118, 0% bullet loss, 0ms tail), Strict +0ms/0ms Pure Knockout (90/165 — shrinks server jitter buffer!), and Solid Split Double-Tap (76/52/86/155) with ZERO +262ms trap spikes!",
            config = ImpairmentConfig(
                enabled = true,
                blackout = true,
                flushReverse = true,
                flushTailDelayMs = 0,
                splitHoldMinBytes = 85,
                splitFirstFast = false,
                udpOnly = true,
                maxPacketBytes = 130,
                direction = TrafficDirection.UPLOAD,
                preserveOrder = false,
                morphMode = true,
                morphStyle = "anti_fade_morph",
                morphMinSec = 5,
                morphMaxSec = 9,
                serverAdaptive = false,
                presetId = "all_traffic_195",
                presetName = "Anti-Fade Morph ★"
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
    val combatGear: Int = 0,
    val serverScalePct: Int = 100,
    val schedLagPeakMs: Int = 0,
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
    val udpSizeMicro: Long = 0L,
    val udpSizeSub52: Long = 0L,
    val udpSizeSub60: Long = 0L,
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
            combatGear = obj.optInt("combatGear", 0),
            serverScalePct = obj.optInt("serverScalePct", 100),
            schedLagPeakMs = obj.optInt("schedLagPeakMs", 0),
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
            udpSizeMicro = obj.optLong("udpSizeMicro", 0L),
            udpSizeSub52 = obj.optLong("udpSizeSub52", 0L),
            udpSizeSub60 = obj.optLong("udpSizeSub60", 0L),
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
