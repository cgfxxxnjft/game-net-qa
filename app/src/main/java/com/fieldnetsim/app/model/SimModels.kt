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
    val bypassMinBytes: Int = 0,
    val bypassMaxBytes: Int = 0,
    val downMinPacketBytes: Int = 0,
    val downMaxPacketBytes: Int = 0,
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
    val renewalChaos: Boolean = false,
    val renewalBurstMinMs: Long = 0L,
    val renewalBurstMaxMs: Long = 0L,
    val renewalCleanMinMs: Long = 0L,
    val renewalCleanMaxMs: Long = 0L,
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
        put("bypassMinBytes", bypassMinBytes)
        put("bypassMaxBytes", bypassMaxBytes)
        put("downMinPacketBytes", downMinPacketBytes)
        put("downMaxPacketBytes", downMaxPacketBytes)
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
        put("renewalChaos", renewalChaos)
        put("renewalBurstMinMs", renewalBurstMinMs)
        put("renewalBurstMaxMs", renewalBurstMaxMs)
        put("renewalCleanMinMs", renewalCleanMinMs)
        put("renewalCleanMaxMs", renewalCleanMaxMs)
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
        val bypassTag = if (bypassMinBytes > 0 && bypassMaxBytes >= bypassMinBytes) {
            " • ${bypassMinBytes}–${bypassMaxBytes}B Ping +0ms"
        } else ""
        val downSizeTag = if (asymmetricMode && (downMinPacketBytes > 0 || downMaxPacketBytes > 0)) {
            val lo = if (downMinPacketBytes > 0) "${downMinPacketBytes}B" else "0B"
            val hi = if (downMaxPacketBytes > 0) "${downMaxPacketBytes}B" else "∞"
            " • ↓$lo–$hi ${downLatencyMs}±${downJitterMs}ms"
        } else if (asymmetricMode && (downLatencyMs > 0 || downJitterMs > 0 || downLossPercent > 0.0)) {
            " • ↓${downLatencyMs}±${downJitterMs}ms"
        } else ""
        val adaptTag = if (serverAdaptive) " • Auto 28/s Boost" else ""
        if (combatSurgeMode) return "2-Gear Combat-Surge Double-Tap (G1 ~15% Stealth -> G2 Gunfight Surge$sizeTag • +0ms Ping)"
        if (morphMode) {
            val secTag = if (morphMinSec > 0 && morphMaxSec > 0) "${morphMinSec}-${morphMaxSec}s" else if (morphStyle == "classic") "12-18s" else "8-13s"
            val splitLo = if (splitHoldMinBytes > 0) splitHoldMinBytes else 85
            val splitHi = if (maxPacketBytes > 0) "${maxPacketBytes}B" else "∞"
            val firstTag = if (splitFirstFast) " • 1st-Shot +0ms" else ""
            val tailTag = if (flushTailDelayMs > 0) " • +${flushTailDelayMs}ms Tail" else " • 0ms Tail"
            return when (morphStyle) {
                "bidir_drift" -> "BiDir Drift 3-Phase Morph (Random $secTag • Renewal ↔ Safe-DT ↔ Light Saw$sizeTag$downSizeTag)"
                "buffer_trap_hybrid" -> "Buffer-Trap Hybrid Morph (Bait 1.6-2.2s ↔ Ambush 3.8-5.0s • Drop <${splitLo}B + In-Order $splitLo–$splitHi$bypassTag)"
                "buffer_trap_clump" -> "0%-Loss Buffer-Trap Staccato (Bait 1.6-2.2s ↔ Ambush 3.8-5.0s • In-Order$sizeTag$bypassTag)"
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

        if (renewalChaos) {
            val bMin = if (renewalBurstMinMs > 0) renewalBurstMinMs else 68L
            val bMax = if (renewalBurstMaxMs > 0) renewalBurstMaxMs else 132L
            val cMin = if (renewalCleanMinMs > 0) renewalCleanMinMs else 155L
            val cMax = if (renewalCleanMaxMs > 0) renewalCleanMaxMs else 275L
            return "Bounded Renewal Chaos (${bMin}–${bMax}ms drop / ${cMin}–${cMax}ms clean • $scope$sizeTag$downSizeTag • +0ms Up)$timerTag"
        }
        if (bufferStall) {
            val mode = when {
                stallKeepLatest > 0 -> "Keep-Latest ($stallKeepLatest)"
                flushReverse && flushTailDelayMs > 0 -> "Split-Tick Reverse (+${flushTailDelayMs}ms tail)"
                flushReverse -> "Instant Reverse Hold"
                else -> "In-Order Hold & Dump"
            }
            return "$mode ($dirTag • $scope$sizeTag$bypassTag$downSizeTag$oooSwapTag)$loopTag$adaptTag$layerTag$guardTag$timerTag"
        }
        if (blackout) {
            val firstTag = if (splitFirstFast) " + 1st-Shot 0ms" else ""
            val splitTag = when {
                splitHoldMinBytes > 0 && splitOooDelayMs > 0 -> oooSwapTag
                splitHoldMinBytes > 0 && !flushReverse -> " • In-Order Split (<${splitHoldMinBytes}B Drop)"
                splitHoldMinBytes > 0 -> " • Split-Shield (<${splitHoldMinBytes}B Drop$firstTag)"
                else -> ""
            }
            return "Drop Stall ($dirTag • $scope$sizeTag$bypassTag$downSizeTag$splitTag)$loopTag$adaptTag$layerTag$guardTag$timerTag"
        }

        val parts = mutableListOf<String>()
        parts += dirTag
        if (asymmetricMode) {
            parts += "↑${latencyMs}ms ±${jitterMs}ms ${lossPercent.toInt()}%"
            val dnRange = if (downMinPacketBytes > 0 || downMaxPacketBytes > 0) {
                val lo = if (downMinPacketBytes > 0) "${downMinPacketBytes}B" else "0B"
                val hi = if (downMaxPacketBytes > 0) "${downMaxPacketBytes}B" else "∞"
                " ($lo–$hi)"
            } else ""
            parts += "↓${downLatencyMs}ms ±${downJitterMs}ms ${downLossPercent.toInt()}%$dnRange"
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
            if (bypassMinBytes > 0 && bypassMaxBytes >= bypassMinBytes) {
                parts += "${bypassMinBytes}–${bypassMaxBytes}B Ping +0ms"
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
            bypassMinBytes = obj.optInt("bypassMinBytes", 0),
            bypassMaxBytes = obj.optInt("bypassMaxBytes", 0),
            downMinPacketBytes = obj.optInt("downMinPacketBytes", 0),
            downMaxPacketBytes = obj.optInt("downMaxPacketBytes", 0),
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
            renewalChaos = obj.optBoolean("renewalChaos", false),
            renewalBurstMinMs = obj.optLong("renewalBurstMinMs", 0L),
            renewalBurstMaxMs = obj.optLong("renewalBurstMaxMs", 0L),
            renewalCleanMinMs = obj.optLong("renewalCleanMinMs", 0L),
            renewalCleanMaxMs = obj.optLong("renewalCleanMaxMs", 0L),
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
    // Go-simulated & verified Pack v31 (10 presets: Slots #1-#9 byte-identical to Pack v28/v30, keeping all 4 exact proven old winners #1-#4 + #8 Organic 30/76;
    // Surgical Slot #10 ONLY: ALL-UDP Zero-Timer Organic 30/78 +0ms closing #8's 7.5x 256+B recovery leak, ZERO hold, ZERO reverse, ZERO notification spam, ZERO CombatSurge!)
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
            id = "new_zero_loss_deep_165",
            name = "5. ★ CONTROL: Under-Trigger 23% Renewal (Upload ONLY, +0ms, Zero Down Touch)",
            shortTag = "#5 UpOnly-23%",
            badgeColorHex = 0xFF14B8A6,
            plainEnglishDesc = "PACK v35 #5 SCIENTIFIC CONTROL (+0ms ping, ZERO Download touch, hard-capped <=140ms holes): Exact twin of #10 (80-140ms drop / 290-430ms clean, ~23% loss) with Download ACK shaping OFF so v1.3.12 sensors prove whether 32-55B Download drops help or trigger server re-packing at 90s. Honest tradeoff: pure upload has historically struggled on fast servers.",
            config = ImpairmentConfig(
                enabled = true,
                blackout = false,
                bufferStall = false,
                flushReverse = false,
                flushTailDelayMs = 0,
                splitHoldMinBytes = 0,
                splitFirstFast = false,
                preserveOrder = false,
                udpOnly = true,
                direction = TrafficDirection.UPLOAD,
                minPacketBytes = 0,
                maxPacketBytes = 0,
                bypassMinBytes = 0,
                bypassMaxBytes = 0,
                bimodalJitter = false,
                spikeProbPercent = 35.0,
                wavePeriodMs = 0,
                wavePeakMs = 0,
                waveShape = "sawtooth",
                maxAddedDelayMs = 0,
                lossPercent = 0.0,
                burstCorrelation = 0.0,
                pulseOnMs = 0L,
                pulseOffMs = 0L,
                pulseJitterMs = 0L,
                symmetricOnJitter = false,
                layerPulseOnBase = false,
                doubleTapOn2Ms = 0L,
                doubleTapGapMs = 0L,
                renewalChaos = true,
                renewalBurstMinMs = 80L,
                renewalBurstMaxMs = 140L,
                renewalCleanMinMs = 290L,
                renewalCleanMaxMs = 430L,
                serverAdaptive = false,
                morphMode = false,
                morphStyle = "hybrid",
                morphMinSec = 0,
                morphMaxSec = 0,
                asymmetricMode = false,
                downMinPacketBytes = 0,
                downMaxPacketBytes = 0,
                downJitterMs = 0,
                downLossPercent = 0.0,
                downBurstCorr = 0.0,
                presetId = "new_zero_loss_deep_165",
                presetName = "UpOnly Renewal 23% ★"
            )
        ),
        SimPreset(
            id = "new_deep_wall_130_ctrl",
            name = "6. ★ NEW: Stealth 16% + Light Sawtooth (260/26ms) + Strict 32-55B BiDir",
            shortTag = "#6 Stealth-Saw",
            badgeColorHex = 0xFF6366F1,
            plainEnglishDesc = "PACK v35 #6 ULTRA-LOW LOSS + SPEED-WARP (strict 32-55B Download only, >=56B/256+B visuals 100% untouched): Stays at ultra-stealth ~16% upload drops (68/355 +/-24ms) to avoid tripping the server's 90s high-loss switch while warping packets continuously with light 260/26ms Sawtooth speed-snaps. Honest tradeoff: adds ~+11-13ms avg upload delay (about 1 frame at 60 FPS), unproven live.",
            config = ImpairmentConfig(
                enabled = true,
                blackout = true,
                bufferStall = false,
                flushReverse = false,
                flushTailDelayMs = 0,
                splitHoldMinBytes = 0,
                splitFirstFast = false,
                preserveOrder = false,
                udpOnly = true,
                direction = TrafficDirection.BOTH,
                minPacketBytes = 0,
                maxPacketBytes = 0,
                bypassMinBytes = 0,
                bypassMaxBytes = 0,
                bimodalJitter = true,
                spikeProbPercent = 45.0,
                wavePeriodMs = 260,
                wavePeakMs = 26,
                waveShape = "sawtooth",
                maxAddedDelayMs = 40,
                lossPercent = 0.0,
                burstCorrelation = 0.0,
                pulseOnMs = 68L,
                pulseOffMs = 355L,
                pulseJitterMs = 24L,
                symmetricOnJitter = true,
                layerPulseOnBase = true,
                doubleTapOn2Ms = 0L,
                doubleTapGapMs = 0L,
                renewalChaos = false,
                renewalBurstMinMs = 0L,
                renewalBurstMaxMs = 0L,
                renewalCleanMinMs = 0L,
                renewalCleanMaxMs = 0L,
                serverAdaptive = false,
                morphMode = false,
                morphStyle = "hybrid",
                morphMinSec = 0,
                morphMaxSec = 0,
                asymmetricMode = true,
                downMinPacketBytes = 32,
                downMaxPacketBytes = 55,
                downJitterMs = 50,
                downLossPercent = 34.0,
                downBurstCorr = 65.0,
                presetId = "new_deep_wall_130_ctrl",
                presetName = "Stealth16 + LightSaw ★"
            )
        ),
        SimPreset(
            id = "jiggle_clump",
            name = "7. ★ NEW: BiDir Drift 3-Phase Morph (6-10s) + Strict 32-55B BiDir",
            shortTag = "#7 BiDir-Drift",
            badgeColorHex = 0xFFA855F7,
            plainEnglishDesc = "PACK v35 #7 FRESH-START 3-PHASE MORPH (strict 32-55B Download preserved across all 3 phases, >=56B/256+B visuals 100% untouched): Rotates every 6-10s across Bounded Renewal, Safe 54ms Double-Tap, and Light 280/28ms Sawtooth — test from second 0 of a fresh match so we can read clean React Srv data. Honest tradeoff: M3 Sawtooth adds ~+13ms avg upload delay 1/3 of the time.",
            config = ImpairmentConfig(
                enabled = true,
                blackout = true,
                bufferStall = false,
                flushReverse = false,
                flushTailDelayMs = 0,
                splitHoldMinBytes = 0,
                splitFirstFast = false,
                preserveOrder = false,
                udpOnly = true,
                direction = TrafficDirection.BOTH,
                minPacketBytes = 0,
                maxPacketBytes = 0,
                bypassMinBytes = 0,
                bypassMaxBytes = 0,
                bimodalJitter = true,
                spikeProbPercent = 45.0,
                wavePeriodMs = 0,
                wavePeakMs = 0,
                waveShape = "sawtooth",
                maxAddedDelayMs = 0,
                lossPercent = 0.0,
                burstCorrelation = 0.0,
                pulseOnMs = 0L,
                pulseOffMs = 0L,
                pulseJitterMs = 0L,
                symmetricOnJitter = true,
                layerPulseOnBase = false,
                doubleTapOn2Ms = 0L,
                doubleTapGapMs = 0L,
                renewalChaos = false,
                renewalBurstMinMs = 70L,
                renewalBurstMaxMs = 130L,
                renewalCleanMinMs = 155L,
                renewalCleanMaxMs = 275L,
                serverAdaptive = false,
                morphMode = true,
                morphStyle = "bidir_drift",
                morphMinSec = 6,
                morphMaxSec = 10,
                asymmetricMode = true,
                downMinPacketBytes = 32,
                downMaxPacketBytes = 55,
                downJitterMs = 50,
                downLossPercent = 34.0,
                downBurstCorr = 65.0,
                presetId = "jiggle_clump",
                presetName = "BiDir Drift Morph ★"
            )
        ),
        SimPreset(
            id = "fast_micro_hitch",
            name = "8. Zero-Timer Deep Organic Chaos (30% / 76% Burst, <=255B, +0ms!)",
            shortTag = "#8 Org76%",
            badgeColorHex = 0xFFF97316,
            plainEnglishDesc = "ANTI-FADE ZERO-TIMER WEAPON (+0ms ping, ZERO hold, ZERO reverse, >=256B reloads clean, ZERO screen stutter): High-burstiness 76% Gilbert-Elliott chain creates unpredictable 100-220ms organic deep holes at ~30% loss with ZERO repeating rhythm so smoothers can never lock on or fade! Tradeoff: ~30% organic drops on <=255B.",
            config = ImpairmentConfig(
                enabled = true,
                blackout = false,
                bufferStall = false,
                flushReverse = false,
                flushTailDelayMs = 0,
                preserveOrder = false,
                udpOnly = true,
                direction = TrafficDirection.UPLOAD,
                minPacketBytes = 42,
                maxPacketBytes = 255,
                bypassMinBytes = 0,
                bypassMaxBytes = 0,
                latencyMs = 0,
                jitterMs = 0,
                lossPercent = 30.0,
                burstCorrelation = 76.0,
                pulseOnMs = 0L,
                pulseOffMs = 0L,
                pulseJitterMs = 0L,
                serverAdaptive = false,
                morphMode = false,
                presetId = "fast_micro_hitch",
                presetName = "Zero-Timer Organic 30/76"
            )
        ),
        SimPreset(
            id = "strong_ooo_0loss",
            name = "9. ★ NEW: Stealth Max-Punch 19% Renewal (100-148 / 430-610) + 32-55B BiDir (+0ms)",
            shortTag = "#9 Punch-19%",
            badgeColorHex = 0xFFEC4899,
            plainEnglishDesc = "PACK v35 #9 ULTRA-STEALTH MAX-PUNCH (+0ms upload ping, hard-capped <=148ms, zero aim-lag freezes, >=56B/256+B visuals 100% untouched): Fires sharp 100-148ms aim-breaking punches while keeping 60s upload loss ultra-low at ~19% to stay well below the server's 90s compensation trigger, plus strict 32-55B Download ACK shaping. Honest tradeoff: wider 430-610ms clean spacing between punches, unproven live.",
            config = ImpairmentConfig(
                enabled = true,
                blackout = false,
                bufferStall = false,
                flushReverse = false,
                flushTailDelayMs = 0,
                splitHoldMinBytes = 0,
                splitFirstFast = false,
                preserveOrder = false,
                udpOnly = true,
                direction = TrafficDirection.BOTH,
                minPacketBytes = 0,
                maxPacketBytes = 0,
                bypassMinBytes = 0,
                bypassMaxBytes = 0,
                bimodalJitter = true,
                spikeProbPercent = 45.0,
                wavePeriodMs = 0,
                wavePeakMs = 0,
                waveShape = "sawtooth",
                maxAddedDelayMs = 0,
                lossPercent = 0.0,
                burstCorrelation = 0.0,
                pulseOnMs = 0L,
                pulseOffMs = 0L,
                pulseJitterMs = 0L,
                symmetricOnJitter = false,
                layerPulseOnBase = false,
                doubleTapOn2Ms = 0L,
                doubleTapGapMs = 0L,
                renewalChaos = true,
                renewalBurstMinMs = 100L,
                renewalBurstMaxMs = 148L,
                renewalCleanMinMs = 430L,
                renewalCleanMaxMs = 610L,
                serverAdaptive = false,
                morphMode = false,
                morphStyle = "hybrid",
                morphMinSec = 0,
                morphMaxSec = 0,
                asymmetricMode = true,
                downMinPacketBytes = 32,
                downMaxPacketBytes = 55,
                downJitterMs = 50,
                downLossPercent = 34.0,
                downBurstCorr = 65.0,
                presetId = "strong_ooo_0loss",
                presetName = "MaxPunch19 + 32-55B ★"
            )
        ),
        SimPreset(
            id = "all_traffic_195",
            name = "10. ★ NEW: Under-Trigger 23% Renewal (80-140 / 290-430) + 32-55B BiDir (+0ms)",
            shortTag = "#10 Under-23%★",
            badgeColorHex = 0xFFEF4444,
            plainEnglishDesc = "PACK v35 #10 PRIMARY UNDER-TRIGGER WEAPON (+0ms upload ping, hard-capped <=140ms, zero aim-lag freezes, >=56B/256+B visuals 100% untouched): Targets the exact ~23% 60s loss zone where #168 WORKED (-40% server reaction) BEFORE the server flipped at 33-34% loss! Sharp 80-140ms bursts / 290-430ms clean + strict 32-55B Download ACK shaping. Honest tradeoff: occasional wider clean window vs 33% presets, unproven live.",
            config = ImpairmentConfig(
                enabled = true,
                blackout = false,
                bufferStall = false,
                flushReverse = false,
                flushTailDelayMs = 0,
                splitHoldMinBytes = 0,
                splitFirstFast = false,
                preserveOrder = false,
                udpOnly = true,
                direction = TrafficDirection.BOTH,
                minPacketBytes = 0,
                maxPacketBytes = 0,
                bypassMinBytes = 0,
                bypassMaxBytes = 0,
                bimodalJitter = true,
                spikeProbPercent = 45.0,
                wavePeriodMs = 0,
                wavePeakMs = 0,
                waveShape = "sawtooth",
                maxAddedDelayMs = 0,
                lossPercent = 0.0,
                burstCorrelation = 0.0,
                pulseOnMs = 0L,
                pulseOffMs = 0L,
                pulseJitterMs = 0L,
                symmetricOnJitter = false,
                layerPulseOnBase = false,
                doubleTapOn2Ms = 0L,
                doubleTapGapMs = 0L,
                renewalChaos = true,
                renewalBurstMinMs = 80L,
                renewalBurstMaxMs = 140L,
                renewalCleanMinMs = 290L,
                renewalCleanMaxMs = 430L,
                serverAdaptive = false,
                morphMode = false,
                morphStyle = "hybrid",
                morphMinSec = 0,
                morphMaxSec = 0,
                asymmetricMode = true,
                downMinPacketBytes = 32,
                downMaxPacketBytes = 55,
                downJitterMs = 50,
                downLossPercent = 34.0,
                downBurstCorr = 65.0,
                presetId = "all_traffic_195",
                presetName = "Under23 + 32-55B ★"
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
    val outUpGapP50Ms: Int = 0,
    val outUpGapP95Ms: Int = 0,
    val outUpMaxHoleMs: Int = 0,
    val outUpClumpPerSec: Double = 0.0,
    val topDownBytes10s: String = "",
    val topEchoBytes: String = "",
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
    val srvReactDeltaPct: Int = 0,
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
            outUpGapP50Ms = obj.optInt("outUpGapP50Ms", 0),
            outUpGapP95Ms = obj.optInt("outUpGapP95Ms", 0),
            outUpMaxHoleMs = obj.optInt("outUpMaxHoleMs", 0),
            outUpClumpPerSec = obj.optDouble("outUpClumpPerSec", 0.0),
            topDownBytes10s = obj.optString("topDownBytes10s", ""),
            topEchoBytes = obj.optString("topEchoBytes", ""),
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
            srvReactDeltaPct = obj.optInt("srvReactDeltaPct", 0),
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
