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
    val splitOooDelayMs: Int = 0,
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
    val symmetricOnJitter: Boolean = false,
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
        put("splitOooDelayMs", splitOooDelayMs)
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
        put("symmetricOnJitter", symmetricOnJitter)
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
                "v8_v15_fusion" -> "V8+V15 Fusion Morph (Random $secTag • TRUE v8 #7 75/165 <-> Tight 70/158 <-> DT$sizeTag • +0ms Ping)"
                "anti_fade_morph" -> "Anti-Fade 3-Sig Morph (Random $secTag • Fast-First Split <-> Pure-0ms Reset <-> Split DT • $splitLo–$splitHi Shield)"
                "anti_fade_pulse" -> "Wave-Loss Anti-Fade Morph (Random $secTag • 19%–30% Shift • Heavy Split <-> Light Breaker <-> Pure-0ms)"
                "split_morph" -> "Split-Size Morph Shield (Random $secTag • Drop <${splitLo}B + Rev $splitLo–$splitHi$firstTag$tailTag)"
                "pure0ms_fixed" -> "Fixed Pure-0ms Heavy Morph (Random $secTag • Tight DT/Wild/Heavy$sizeTag • +0ms Ping)"
                "pure0ms_max" -> "MAX Pure-0ms Morph (Random $secTag Heavy DT/Wild/Tight$adaptTag$sizeTag • +0ms Ping)"
                "pure0ms" -> "Pure-0ms Morph (Random $secTag DT/Wild/Rapid ${morphOnScalePct}%$adaptTag$sizeTag • +0ms Ping)"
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
        val symTag = if (symmetricOnJitter) " Sym" else ""
        val randTag = if (pulseJitterMs > 0) " ±${pulseJitterMs}ms$symTag" else ""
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
        val oooSwapTag = if (splitHoldMinBytes > 0 && splitOooDelayMs > 0) {
            " • Always-On >=${splitHoldMinBytes}B ${splitOooDelayMs}ms OOO Swap (0% Bullet Drop)"
        } else ""

        if (bufferStall) {
            val mode = when {
                stallKeepLatest > 0 -> "Keep-Latest ($stallKeepLatest)"
                flushReverse && flushTailDelayMs > 0 -> "Split-Tick Reverse (+${flushTailDelayMs}ms tail)"
                flushReverse -> "Instant Reverse Hold"
                else -> "Hold & Dump"
            }
            return "$mode ($dirTag • $scope$sizeTag$oooSwapTag)$loopTag$adaptTag$layerTag$guardTag$timerTag"
        }
        if (blackout) {
            val firstTag = if (splitFirstFast) " + 1st-Shot 0ms" else ""
            val splitTag = when {
                splitHoldMinBytes > 0 && splitOooDelayMs > 0 -> oooSwapTag
                splitHoldMinBytes > 0 -> " • Split-Shield (<${splitHoldMinBytes}B Drop$firstTag)"
                else -> ""
            }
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
            if (splitHoldMinBytes > 0 && splitOooDelayMs > 0) {
                parts += ">=${splitHoldMinBytes}B ${splitOooDelayMs}ms OOO Swap"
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
            splitOooDelayMs = obj.optInt("splitOooDelayMs", 0),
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
            symmetricOnJitter = obj.optBoolean("symmetricOnJitter", false),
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
    // Go-simulated & verified Pack v23 built into v1.3.10 (10 presets: 5 NEW root-cause presets attacking scoped-in 85-130B & ON/OFF gap luck + v22 #8 Ref + ALL 4 exact proven old winners!)
    val BUILT_IN: List<SimPreset> = listOf(
        SimPreset(
            id = "classic_v14_4_exact",
            name = "1. ★ OLD WINNER: Pack v14 #4 Classic Morph (<=130B, +2ms)",
            shortTag = "#1 v14 #4 ★",
            badgeColorHex = 0xFF06B6D4,
            plainEnglishDesc = "10TH / OLD WINNER (Longest consistent early baseline, +2ms avg, >130B reloads clean +0ms): Exact original Pack v14 #4 12-18s 3-phase morph kept permanently for A/B checks.",
            config = ImpairmentConfig(
                enabled = true,
                blackout = true,
                udpOnly = true,
                maxPacketBytes = 130,
                direction = TrafficDirection.UPLOAD,
                preserveOrder = false,
                serverAdaptive = false,
                morphMode = true,
                morphStyle = "classic",
                presetId = "classic_v14_4_exact",
                presetName = "OLD v14 #4 Morph ★"
            )
        ),
        SimPreset(
            id = "classic_v15_6_locked",
            name = "2. ★ OLD WINNER: Pack v15 #6 Locked 1.22x (<=130B, +0ms)",
            shortTag = "#2 v15 1.22x",
            badgeColorHex = 0xFF38BDF8,
            plainEnglishDesc = "9TH / OLD WINNER (+0ms ping, >130B reloads clean): Exact Pack v15 #6 Pure-0ms morph locked at its winning 1.22x punch size so fast 40/s servers can never shrink it.",
            config = ImpairmentConfig(
                enabled = true,
                blackout = true,
                udpOnly = true,
                maxPacketBytes = 130,
                direction = TrafficDirection.UPLOAD,
                preserveOrder = false,
                serverAdaptive = false,
                morphMode = true,
                morphStyle = "pure0ms",
                morphOnScalePct = 122,
                morphOffScalePct = 122,
                presetId = "classic_v15_6_locked",
                presetName = "OLD v15 #6 1.22x ★"
            )
        ),
        SimPreset(
            id = "classic_v8_7_exact",
            name = "3. ★ OLD WINNER: Exact Pack v8 #7 (75/165 ALL, +0ms)",
            shortTag = "#3 v8 #7 ★",
            badgeColorHex = 0xFF0EA5E9,
            plainEnglishDesc = "8TH / OLD WINNER (+0ms ping, ALL UDP): 1-to-1 exact original Pack v8 #7 (75/165 +/-30ms true symmetric timing) kept permanently for comparison.",
            config = ImpairmentConfig(
                enabled = true,
                blackout = true,
                udpOnly = true,
                maxPacketBytes = 0,
                direction = TrafficDirection.UPLOAD,
                preserveOrder = false,
                serverAdaptive = false,
                symmetricOnJitter = true,
                pulseOnMs = 75L,
                pulseOffMs = 165L,
                pulseJitterMs = 30L,
                presetId = "classic_v8_7_exact",
                presetName = "OLD v8 #7 75/165 ★"
            )
        ),
        SimPreset(
            id = "smooth_desync_med",
            name = "4. ★ OLD WINNER: Pack v18 #7 Split Morph (<=130B, 34ms)",
            shortTag = "#4 v18 #7 ★",
            badgeColorHex = 0xFF10B981,
            plainEnglishDesc = "7TH / OLD WINNER (0% bullet & reload drop, >130B untouched +0ms): Exact Pack v18 #7 Split Morph (drops <85B, holds+reverses 85-130B with 34ms tail).",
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
                serverAdaptive = false,
                morphMode = true,
                morphStyle = "split_morph",
                morphMinSec = 6,
                morphMaxSec = 10,
                presetId = "smooth_desync_med",
                presetName = "OLD v18 #7 Split ★"
            )
        ),
        SimPreset(
            id = "new_84b_140_ref",
            name = "5. REF: Pack v22 #8 <85B Big 140ms (+0ms Benchmark)",
            shortTag = "#5 REF v22#8",
            badgeColorHex = 0xFF84CC16,
            plainEnglishDesc = "6TH / PACK v22 BENCHMARK (+0ms ping, 0% bullet/reload drop): Best preset from Pack v22 kept here so you can compare it directly against #6-#10 in the same match.",
            config = ImpairmentConfig(
                enabled = true,
                blackout = true,
                udpOnly = true,
                minPacketBytes = 42,
                maxPacketBytes = 84,
                direction = TrafficDirection.UPLOAD,
                preserveOrder = false,
                serverAdaptive = false,
                symmetricOnJitter = true,
                pulseOnMs = 140L,
                pulseOffMs = 145L,
                pulseJitterMs = 20L,
                presetId = "new_84b_140_ref",
                presetName = "Ref v22 #8 <85B 140"
            )
        ),
        SimPreset(
            id = "new_zero_loss_ooo_all",
            name = "6. NEW: 0%-Loss Always-On 42-130B OOO Chaos (No Timer)",
            shortTag = "#6 0% OOO ★",
            badgeColorHex = 0xFFEAB308,
            plainEnglishDesc = "5TH / BRAND-NEW ZERO-LOSS TEST (0% drop, NO ON/OFF timer, >130B reloads +0ms): Drops ZERO packets so server loss compensation never kicks in — flips every 2nd 42-130B move+shoot packet backwards by +52ms continuously (+22ms avg).",
            config = ImpairmentConfig(
                enabled = true,
                bimodalJitter = true,
                jitterMs = 52,
                spikeProbPercent = 48.0,
                maxAddedDelayMs = 60,
                udpOnly = true,
                minPacketBytes = 42,
                maxPacketBytes = 130,
                direction = TrafficDirection.UPLOAD,
                preserveOrder = false,
                serverAdaptive = false,
                presetId = "new_zero_loss_ooo_all",
                presetName = "0%-Loss OOO Chaos ★"
            )
        ),
        SimPreset(
            id = "jiggle_clump",
            name = "7. NEW: <85B Double-Tap 100/44/105 + Always-On 48ms Swap ★",
            shortTag = "#7 DT+SWAP ★",
            badgeColorHex = 0xFFF59E0B,
            plainEnglishDesc = "4TH / DOUBLE-TAP + SCOPED-IN SWAP (0% bullet/reload drop, >130B +0ms): 1-2 false-recovery drop on <85B movement PLUS always-on 48ms out-of-order swap on 85-130B scoped-in shooting (zero 135ms bullet hold, ~+10ms avg).",
            config = ImpairmentConfig(
                enabled = true,
                blackout = true,
                udpOnly = true,
                minPacketBytes = 42,
                maxPacketBytes = 130,
                splitHoldMinBytes = 85,
                splitOooDelayMs = 48,
                direction = TrafficDirection.UPLOAD,
                preserveOrder = false,
                serverAdaptive = false,
                symmetricOnJitter = true,
                pulseOnMs = 100L,
                doubleTapGapMs = 44L,
                doubleTapOn2Ms = 105L,
                pulseOffMs = 160L,
                pulseJitterMs = 16L,
                presetId = "jiggle_clump",
                presetName = "<85B DTap+Swap ★"
            )
        ),
        SimPreset(
            id = "fast_micro_hitch",
            name = "8. NEW: Zero-Timer <85B Burst + Always-On 52ms Swap ★",
            shortTag = "#8 BURST+SW",
            badgeColorHex = 0xFFF97316,
            plainEnglishDesc = "3RD / ZERO ON/OFF TIMER (0% bullet/reload drop, >130B +0ms): Deletes the fixed ON/OFF timer completely! Random <85B micro-bursts (+0ms ping) PLUS always-on 52ms out-of-order swap on 85-130B scoped-in shooting (~+11ms avg).",
            config = ImpairmentConfig(
                enabled = true,
                lossPercent = 48.0,
                burstCorrelation = 62.0,
                udpOnly = true,
                minPacketBytes = 42,
                maxPacketBytes = 130,
                splitHoldMinBytes = 85,
                splitOooDelayMs = 52,
                direction = TrafficDirection.UPLOAD,
                preserveOrder = false,
                serverAdaptive = false,
                presetId = "fast_micro_hitch",
                presetName = "Zero-Timer Burst+Swap ★"
            )
        ),
        SimPreset(
            id = "strong_ooo_0loss",
            name = "9. NEW: <85B KL-Snap 135/92 + Always-On 52ms Swap ★",
            shortTag = "#9 KL+SWAP ★",
            badgeColorHex = 0xFFEC4899,
            plainEnglishDesc = "2ND / UPGRADED v22 #8+#9 + SCOPED-IN FIX (0% bullet/reload drop, >130B +0ms): Keep-Latest 135ms snap on <85B movement with tiny 92ms gap PLUS always-on 52ms out-of-order swap on 85-130B scoped-in shooting (~+12ms avg, zero 135ms bullet hold!).",
            config = ImpairmentConfig(
                enabled = true,
                bufferStall = true,
                stallKeepLatest = 1,
                udpOnly = true,
                minPacketBytes = 42,
                maxPacketBytes = 130,
                splitHoldMinBytes = 85,
                splitOooDelayMs = 52,
                direction = TrafficDirection.UPLOAD,
                preserveOrder = false,
                serverAdaptive = false,
                symmetricOnJitter = true,
                pulseOnMs = 135L,
                pulseOffMs = 92L,
                pulseJitterMs = 18L,
                presetId = "strong_ooo_0loss",
                presetName = "<85B KL-Snap+Swap ★"
            )
        ),
        SimPreset(
            id = "all_traffic_195",
            name = "10. NEW: <85B Hole 115/115 + Always-On 52ms Swap ★",
            shortTag = "#10 HOLE+SW",
            badgeColorHex = 0xFFEF4444,
            plainEnglishDesc = "1ST / STRONGEST SCOPED-IN + SHORT-GAP (0% bullet/reload drop, >130B +0ms): Tight 115/115ms drop holes on <85B movement (+0ms) PLUS always-on 52ms out-of-order swap on 85-130B scoped-in shooting so gunfights NEVER hit a clean smooth gap (~+11ms avg).",
            config = ImpairmentConfig(
                enabled = true,
                blackout = true,
                udpOnly = true,
                minPacketBytes = 42,
                maxPacketBytes = 130,
                splitHoldMinBytes = 85,
                splitOooDelayMs = 52,
                direction = TrafficDirection.UPLOAD,
                preserveOrder = false,
                serverAdaptive = false,
                symmetricOnJitter = true,
                pulseOnMs = 115L,
                pulseOffMs = 115L,
                pulseJitterMs = 18L,
                presetId = "all_traffic_195",
                presetName = "<85B Hole+Swap ★"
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

data class TimingStats(
    val samples: Long = 0,
    val p50Us: Long = 0,
    val p95Us: Long = 0,
    val p99Us: Long = 0,
    val maxUs: Long = 0
) {
    fun summary() = if (samples == 0L) "—" else "$p50Us/$p95Us/$p99Us"
    fun toJson(): JSONObject = JSONObject().apply {
        put("samples", samples)
        put("p50Us", p50Us)
        put("p95Us", p95Us)
        put("p99Us", p99Us)
        put("maxUs", maxUs)
    }

    companion object {
        fun fromJson(obj: JSONObject?) = TimingStats(
            samples = obj?.optLong("samples") ?: 0,
            p50Us = obj?.optLong("p50Us") ?: 0,
            p95Us = obj?.optLong("p95Us") ?: 0,
            p99Us = obj?.optLong("p99Us") ?: 0,
            maxUs = obj?.optLong("maxUs") ?: 0
        )
    }
}

data class DirectionStats(
    val preGap: TimingStats = TimingStats(),
    val postGap: TimingStats = TimingStats(),
    val releaseLag: TimingStats = TimingStats(),
    val inputs: Long = 0,
    val originals: Long = 0,
    val duplicates: Long = 0,
    val dropped: Long = 0,
    val overflow: Long = 0,
    val pending: Long = 0,
    val writeErrors: Long = 0
) {
    fun summary() = "UDP gap pre ${preGap.summary()} post ${postGap.summary()} • release lag ${releaseLag.summary()} µs" +
        " • in $inputs out $originals dup $duplicates drop $dropped overflow $overflow pending $pending write errors $writeErrors"

    fun toJson(): JSONObject = JSONObject().apply {
        put("preGap", preGap.toJson())
        put("postGap", postGap.toJson())
        put("releaseLag", releaseLag.toJson())
        put("inputs", inputs)
        put("originals", originals)
        put("duplicates", duplicates)
        put("dropped", dropped)
        put("overflow", overflow)
        put("pending", pending)
        put("writeErrors", writeErrors)
    }

    companion object {
        fun fromJson(obj: JSONObject?) = DirectionStats(
            preGap = TimingStats.fromJson(obj?.optJSONObject("preGap")),
            postGap = TimingStats.fromJson(obj?.optJSONObject("postGap")),
            releaseLag = TimingStats.fromJson(obj?.optJSONObject("releaseLag")),
            inputs = obj?.optLong("inputs") ?: 0,
            originals = obj?.optLong("originals") ?: 0,
            duplicates = obj?.optLong("duplicates") ?: 0,
            dropped = obj?.optLong("dropped") ?: 0,
            overflow = obj?.optLong("overflow") ?: 0,
            pending = obj?.optLong("pending") ?: 0,
            writeErrors = obj?.optLong("writeErrors") ?: 0
        )
    }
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
    val topUpByteSizes: String = "",
    val topDownByteSizes: String = "",
    val topUpBytesQuiet: String = "",
    val topUpBytesFight: String = "",
    val topUpBytes10s: String = "",
    val recent5sFight: String = "",
    val upGapP50Ms: Int = 0,
    val upGapP95Ms: Int = 0,
    val downGapP50Ms: Int = 0,
    val downGapP95Ms: Int = 0,
    val uploadTelemetry: DirectionStats = DirectionStats(),
    val downloadTelemetry: DirectionStats = DirectionStats(),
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
            topUpByteSizes = obj.optString("topUpByteSizes", ""),
            topDownByteSizes = obj.optString("topDownByteSizes", ""),
            topUpBytesQuiet = obj.optString("topUpBytesQuiet", ""),
            topUpBytesFight = obj.optString("topUpBytesFight", ""),
            topUpBytes10s = obj.optString("topUpBytes10s", ""),
            recent5sFight = obj.optString("recent5sFight", ""),
            upGapP50Ms = obj.optInt("upGapP50Ms", 0),
            upGapP95Ms = obj.optInt("upGapP95Ms", 0),
            downGapP50Ms = obj.optInt("downGapP50Ms", 0),
            downGapP95Ms = obj.optInt("downGapP95Ms", 0),
            uploadTelemetry = DirectionStats.fromJson(obj.optJSONObject("uploadTelemetry")),
            downloadTelemetry = DirectionStats.fromJson(obj.optJSONObject("downloadTelemetry")),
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
