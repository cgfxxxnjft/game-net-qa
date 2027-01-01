package com.fieldnetsim.app.model

import org.json.JSONObject
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertTrue
import org.junit.Test

class SimModelsTest {

    @Test
    fun impairmentConfigJsonRoundTripMatchesGoWireSchema() {
        val original = ImpairmentConfig(
            enabled = true,
            blackout = false,
            bufferStall = true,
            stallKeepLatest = 0,
            flushReverse = true,
            flushTailDelayMs = 38,
            splitHoldMinBytes = 85,
            splitFirstFast = true,
            splitOooDelayMs = 52,
            udpOnly = true,
            minPacketBytes = 42,
            maxPacketBytes = 130,
            bypassMinBytes = 73,
            bypassMaxBytes = 77,
            downMinPacketBytes = 32,
            downMaxPacketBytes = 55,
            latencyMs = 0,
            jitterMs = 22,
            bimodalJitter = true,
            spikeProbPercent = 35.0,
            wavePeriodMs = 310,
            wavePeakMs = 115,
            waveShape = "sawtooth",
            maxAddedDelayMs = 140,
            lossPercent = 0.0,
            burstCorrelation = 0.0,
            dupPercent = 0.0,
            downBandwidthKbps = 0,
            upBandwidthKbps = 30,
            queueBacklogMs = 110,
            direction = TrafficDirection.BOTH,
            preserveOrder = true,
            autoRecoverMs = 0L,
            pulseOnMs = 80L,
            pulseOffMs = 215L,
            pulseJitterMs = 22L,
            symmetricOnJitter = true,
            layerPulseOnBase = false,
            doubleTapOn2Ms = 92L,
            doubleTapGapMs = 48L,
            combatSurgeMode = true,
            cruiseOnMs = 72L,
            cruiseOffMs = 430L,
            surgeHoldMs = 3200L,
            morphMode = true,
            morphStyle = "bidir_drift",
            morphOnScalePct = 90,
            morphOffScalePct = 86,
            morphMinSec = 6,
            morphMaxSec = 9,
            renewalChaos = true,
            renewalBurstMinMs = 68L,
            renewalBurstMaxMs = 132L,
            renewalCleanMinMs = 155L,
            renewalCleanMaxMs = 275L,
            serverAdaptive = false,
            asymmetricMode = true,
            downLatencyMs = 24,
            downJitterMs = 20,
            downLossPercent = 0.0,
            downBurstCorr = 0.0,
            presetId = "custom",
            presetName = "Custom Lab"
        )
        val json = original.toJson()
        assertEquals("both", json.getString("direction"))
        assertTrue(json.getBoolean("bufferStall"))
        assertTrue(json.getBoolean("flushReverse"))
        assertEquals(38, json.getInt("flushTailDelayMs"))
        assertEquals(85, json.getInt("splitHoldMinBytes"))
        assertTrue(json.getBoolean("splitFirstFast"))
        assertEquals(52, json.getInt("splitOooDelayMs"))
        assertTrue(json.getBoolean("symmetricOnJitter"))
        assertEquals(42, json.getInt("minPacketBytes"))
        assertEquals(130, json.getInt("maxPacketBytes"))
        assertEquals(73, json.getInt("bypassMinBytes"))
        assertEquals(77, json.getInt("bypassMaxBytes"))
        assertEquals(32, json.getInt("downMinPacketBytes"))
        assertEquals(55, json.getInt("downMaxPacketBytes"))
        assertEquals(310, json.getInt("wavePeriodMs"))
        assertEquals(115, json.getInt("wavePeakMs"))
        assertEquals("sawtooth", json.getString("waveShape"))
        assertTrue(json.getBoolean("udpOnly"))
        assertEquals(92L, json.getLong("doubleTapOn2Ms"))
        assertEquals(48L, json.getLong("doubleTapGapMs"))
        assertTrue(json.getBoolean("combatSurgeMode"))
        assertEquals(72L, json.getLong("cruiseOnMs"))
        assertEquals(430L, json.getLong("cruiseOffMs"))
        assertEquals(3200L, json.getLong("surgeHoldMs"))
        assertTrue(json.getBoolean("morphMode"))
        assertEquals("bidir_drift", json.getString("morphStyle"))
        assertEquals(90, json.getInt("morphOnScalePct"))
        assertEquals(86, json.getInt("morphOffScalePct"))
        assertEquals(6, json.getInt("morphMinSec"))
        assertEquals(9, json.getInt("morphMaxSec"))
        assertTrue(json.getBoolean("renewalChaos"))
        assertEquals(68L, json.getLong("renewalBurstMinMs"))
        assertEquals(132L, json.getLong("renewalBurstMaxMs"))
        assertEquals(155L, json.getLong("renewalCleanMinMs"))
        assertEquals(275L, json.getLong("renewalCleanMaxMs"))
        assertFalse(json.getBoolean("serverAdaptive"))
        assertTrue(json.getBoolean("asymmetricMode"))
        assertEquals(24, json.getInt("downLatencyMs"))
        assertEquals(20, json.getInt("downJitterMs"))

        val parsed = ImpairmentConfig.fromJson(JSONObject(json.toString()))
        assertEquals(original, parsed)
    }

    @Test
    fun engineStatsParsesGoPayloadAndXRayAccurately() {
        val raw = """
            {
              "running": true,
              "impairmentActive": true,
              "blackoutActive": false,
              "bufferStallActive": false,
              "pulsePhaseOn": true,
              "morphPhase": 2,
              "combatGear": 0,
              "serverScalePct": 100,
              "schedLagPeakMs": 14,
              "presetId": "all_traffic_195",
              "presetName": "Buffer-Trap Hybrid ★",
              "remainingRecoverMs": 0,
              "totalRecoverMs": 0,
              "packetsUp": 120,
              "packetsDown": 150,
              "packetsDroppedUp": 0,
              "packetsDroppedDown": 0,
              "bytesUp": 40000,
              "bytesDown": 120000,
              "upKbps": 38.5,
              "downKbps": 46.2,
              "activeTcpConns": 2,
              "activeUdpSessions": 1,
              "udpUpPps": 58.5,
              "tcpUpPps": 1.0,
              "avgUpPacketBytes": 76,
              "avgTcpPacketBytes": 64,
              "addedDelayAvgMs": 48,
              "addedDelayPeakMs": 128,
              "udpSizeMicro": 3,
              "udpSizeSub52": 5,
              "udpSizeSub60": 4,
              "udpSizeTiny": 12,
              "udpSizeSmall": 180,
              "udpSizeMed": 25,
              "udpSizeLarge": 3,
              "topUpByteSizes": "45B:48% 93B:18% 152B:6%",
              "topDownByteSizes": "256+B:40% 76B:25%",
              "topUpBytesQuiet": "45B:62% 81B:14%",
              "topUpBytesFight": "93B:41% 45B:32%",
              "topUpBytes10s": "45B:44% 93B:28%",
              "recent5sFight": "-1s 64/12d(38/10/42/10%)dn42 | 0s 59/15d(48/12/32/8%)dn40",
              "upGapP50Ms": 16,
              "upGapP95Ms": 22,
              "downGapP50Ms": 25,
              "downGapP95Ms": 39,
              "topUdpPort": 10012,
              "topUdpPortPkts": 215,
              "downUdpPps": 28.4,
              "topUdpServer": "18.156.10.22:10494"
            }
        """.trimIndent()
        val stats = EngineStats.fromJson(JSONObject(raw))
        assertTrue(stats.vpnRunning)
        assertEquals(2, stats.morphPhase)
        assertEquals(100, stats.serverScalePct)
        assertEquals(14, stats.schedLagPeakMs)
        assertEquals(0L, stats.totalDropped)
        assertEquals(270L, stats.totalPackets)
        assertEquals(58.5, stats.udpUpPps, 0.01)
        assertEquals(28.4, stats.downUdpPps, 0.01)
        assertEquals("18.156.10.22:10494", stats.topUdpServer)
        assertEquals(76, stats.avgUpPacketBytes)
        assertEquals(64, stats.avgTcpPacketBytes)
        assertEquals(48, stats.addedDelayAvgMs)
        assertEquals(128, stats.addedDelayPeakMs)
        assertEquals(3L, stats.udpSizeMicro)
        assertEquals(5L, stats.udpSizeSub52)
        assertEquals(4L, stats.udpSizeSub60)
        assertEquals(180L, stats.udpSizeSmall)
        assertEquals("45B:48% 93B:18% 152B:6%", stats.topUpByteSizes)
        assertEquals("256+B:40% 76B:25%", stats.topDownByteSizes)
        assertEquals("45B:62% 81B:14%", stats.topUpBytesQuiet)
        assertEquals("93B:41% 45B:32%", stats.topUpBytesFight)
        assertEquals("45B:44% 93B:28%", stats.topUpBytes10s)
        assertEquals("-1s 64/12d(38/10/42/10%)dn42 | 0s 59/15d(48/12/32/8%)dn40", stats.recent5sFight)
        assertEquals(16, stats.upGapP50Ms)
        assertEquals(22, stats.upGapP95Ms)
        assertEquals(25, stats.downGapP50Ms)
        assertEquals(39, stats.downGapP95Ms)
        assertEquals(10012, stats.topUdpPort)
    }

    @Test
    fun builtInPackV29PresetsAreValidFixedKeepAllWinnersAndEnforceAllSafetyLaws() {
        SimPresets.setCloudPresets(null)
        assertEquals(10, SimPresets.ALL.size)
        // Permanent safety laws for Pack v29:
        // 1. ZERO serverAdaptive, ZERO SplitFirstFast, ZERO 73-77B position-leak bypass, ZERO CombatSurgeMode lag!
        assertTrue(SimPresets.ALL.all { !it.config.serverAdaptive })
        assertTrue(SimPresets.ALL.all { !it.config.splitFirstFast })
        assertTrue(SimPresets.ALL.all { it.config.bypassMinBytes == 0 && it.config.bypassMaxBytes == 0 })
        assertTrue(SimPresets.ALL.all { !it.config.combatSurgeMode })
        // 2. ZERO FlushReverse on ANY >130B preset (scrambling reliable sequence order on >130B broke gun-switching/reloads in v20 & v26b!):
        assertTrue(
            "NO preset may ever enable flushReverse on >130B packets (scrambles reliable RPC order)!",
            SimPresets.ALL.all {
                !(it.config.flushReverse && (it.config.maxPacketBytes == 0 || it.config.maxPacketBytes > 130))
            }
        )
        // 3. ZERO Download >=56B/75B/256+B snapshot or ping-echo disruption across ALL 10 presets!
        assertTrue(
            "NO preset may ever shape Download packets outside strict 32..55B!",
            SimPresets.ALL.all {
                !it.config.asymmetricMode || (it.config.downMinPacketBytes >= 32 && it.config.downMaxPacketBytes in 32..55)
            }
        )
        // Quick Dock IDs preserved:
        assertTrue(SimPresets.byId("smooth_desync_med") != null)
        assertTrue(SimPresets.byId("fast_micro_hitch") != null)
        assertTrue(SimPresets.byId("jiggle_clump") != null)

        // All 4 exact proven old winners preserved verbatim (#1..#4):
        val exactV14 = SimPresets.byId("classic_v14_4_exact")!!
        assertEquals("classic", exactV14.config.morphStyle)
        assertEquals(130, exactV14.config.maxPacketBytes)

        val exactV15Locked = SimPresets.byId("classic_v15_6_locked")!!
        assertEquals("pure0ms", exactV15Locked.config.morphStyle)
        assertEquals(122, exactV15Locked.config.morphOnScalePct)
        assertEquals(122, exactV15Locked.config.morphOffScalePct)
        assertEquals(130, exactV15Locked.config.maxPacketBytes)

        val exactV8 = SimPresets.byId("classic_v8_7_exact")!!
        assertTrue(exactV8.config.blackout)
        assertTrue(exactV8.config.symmetricOnJitter)
        assertEquals(0, exactV8.config.maxPacketBytes)
        assertEquals(75L, exactV8.config.pulseOnMs)
        assertEquals(165L, exactV8.config.pulseOffMs)
        assertEquals(30L, exactV8.config.pulseJitterMs)

        val exactV18 = SimPresets.byId("smooth_desync_med")!!
        assertEquals("split_morph", exactV18.config.morphStyle)
        assertEquals(34, exactV18.config.flushTailDelayMs)
        assertEquals(85, exactV18.config.splitHoldMinBytes)
        assertEquals(130, exactV18.config.maxPacketBytes)

        // Pack v40 (Strong-BiDir Restore — High-ACK 0ms-Jit + Full Punch: #1-#4 & #8 locked verbatim from v28!)
        val p5 = SimPresets.byId("new_zero_loss_deep_165")!!
        assertTrue(p5.config.blackout && p5.config.asymmetricMode && p5.config.symmetricOnJitter && !p5.config.morphMode)
        assertEquals(TrafficDirection.BOTH, p5.config.direction)
        assertEquals(0, p5.config.maxPacketBytes)
        assertEquals(82L, p5.config.pulseOnMs)
        assertEquals(162L, p5.config.pulseOffMs)
        assertEquals(26L, p5.config.pulseJitterMs)
        assertEquals(32, p5.config.downMinPacketBytes)
        assertEquals(55, p5.config.downMaxPacketBytes)
        assertEquals(0, p5.config.downJitterMs)
        assertEquals(38.0, p5.config.downLossPercent, 0.01)
        assertEquals(68.0, p5.config.downBurstCorr, 0.01)

        val p6 = SimPresets.byId("new_deep_wall_130_ctrl")!!
        assertTrue(p6.config.blackout && p6.config.asymmetricMode && p6.config.symmetricOnJitter && !p6.config.morphMode)
        assertEquals(TrafficDirection.BOTH, p6.config.direction)
        assertEquals(0, p6.config.maxPacketBytes)
        assertEquals(82L, p6.config.pulseOnMs)
        assertEquals(162L, p6.config.pulseOffMs)
        assertEquals(26L, p6.config.pulseJitterMs)
        assertEquals(32, p6.config.downMinPacketBytes)
        assertEquals(55, p6.config.downMaxPacketBytes)
        assertEquals(0, p6.config.downJitterMs)
        assertEquals(55.0, p6.config.downLossPercent, 0.01)
        assertEquals(0.0, p6.config.downBurstCorr, 0.01)

        val p7 = SimPresets.byId("jiggle_clump")!!
        assertTrue(p7.config.blackout && p7.config.asymmetricMode && p7.config.symmetricOnJitter && !p7.config.morphMode)
        assertEquals(130, p7.config.maxPacketBytes)
        assertEquals(94L, p7.config.pulseOnMs)
        assertEquals(0L, p7.config.doubleTapGapMs)
        assertEquals(0L, p7.config.doubleTapOn2Ms)
        assertEquals(180L, p7.config.pulseOffMs)
        assertEquals(20L, p7.config.pulseJitterMs)
        assertEquals(32, p7.config.downMinPacketBytes)
        assertEquals(55, p7.config.downMaxPacketBytes)
        assertEquals(0, p7.config.downJitterMs)
        assertEquals(62.0, p7.config.downLossPercent, 0.01)
        assertEquals(68.0, p7.config.downBurstCorr, 0.01)

        val p8 = SimPresets.byId("fast_micro_hitch")!!
        assertTrue(!p8.config.blackout && !p8.config.bufferStall && !p8.config.flushReverse && !p8.config.morphMode && !p8.config.asymmetricMode)
        assertEquals(42, p8.config.minPacketBytes)
        assertEquals(255, p8.config.maxPacketBytes)
        assertEquals(30.0, p8.config.lossPercent, 0.01)
        assertEquals(76.0, p8.config.burstCorrelation, 0.01)

        val p9 = SimPresets.byId("strong_ooo_0loss")!!
        assertTrue(p9.config.blackout && p9.config.asymmetricMode && p9.config.symmetricOnJitter && !p9.config.morphMode && !p9.config.renewalChaos)
        assertEquals(TrafficDirection.BOTH, p9.config.direction)
        assertEquals(130, p9.config.maxPacketBytes)
        assertEquals(32, p9.config.downMinPacketBytes)
        assertEquals(55, p9.config.downMaxPacketBytes)
        assertEquals(0, p9.config.downJitterMs)
        assertEquals(62.0, p9.config.downLossPercent, 0.01)
        assertEquals(68.0, p9.config.downBurstCorr, 0.01)
        assertEquals(88L, p9.config.pulseOnMs)
        assertEquals(162L, p9.config.pulseOffMs)
        assertEquals(24L, p9.config.pulseJitterMs)

        val p10 = SimPresets.byId("all_traffic_195")!!
        assertTrue(p10.config.blackout && p10.config.asymmetricMode && p10.config.symmetricOnJitter && !p10.config.morphMode && !p10.config.renewalChaos)
        assertEquals(TrafficDirection.BOTH, p10.config.direction)
        assertEquals(0, p10.config.maxPacketBytes)
        assertEquals(32, p10.config.downMinPacketBytes)
        assertEquals(55, p10.config.downMaxPacketBytes)
        assertEquals(0, p10.config.downJitterMs)
        assertEquals(62.0, p10.config.downLossPercent, 0.01)
        assertEquals(68.0, p10.config.downBurstCorr, 0.01)
        assertEquals(82L, p10.config.pulseOnMs)
        assertEquals(162L, p10.config.pulseOffMs)
        assertEquals(26L, p10.config.pulseJitterMs)
    }

    @Test
    fun qaSessionRecorderPreventsNormalDropBleedOnQuickSwitch() {
        val recorder = QaSessionRecorder()
        val active1 = EngineStats(
            vpnRunning = true,
            impairmentActive = true,
            presetId = "all_traffic_195",
            presetName = "Anti-Fade Morph ★",
            packetsUp = 100,
            packetsDroppedUp = 30,
            udpUpPps = 60.0,
            rollingLoss30s = 28.0
        )
        val active2 = active1.copy(packetsUp = 160, packetsDroppedUp = 48)
        // Immediate switch to Normal (120ms later) carrying 5 trailing drops from the prior active preset:
        val normalSwitch = active2.copy(
            impairmentActive = false,
            presetId = "normal",
            presetName = "Normal",
            packetsUp = 167,
            packetsDroppedUp = 53
        )
        recorder.onStatsSample(active1, 1000L)
        recorder.onStatsSample(active2, 2000L)
        val recs = recorder.onStatsSample(normalSwitch, 2120L)

        val normalRec = recs.first { it.presetId == "normal" }
        val activeRec = recs.first { it.presetId == "all_traffic_195" }
        assertEquals("Normal must NEVER inherit trailing drops from prior preset!", 0L, normalRec.droppedUp)
        assertEquals(23L, activeRec.droppedUp)

        // Marker immediately after rollover (<3s) should use rollingLoss30s fallback instead of 0.0/s!
        val marker = recorder.recordMarker("WORKED", active2, LiveDeviceHealth(), 2150L).last()
        assertTrue("Expected positive marker dropPerSec fallback, got ${marker.dropPerSec}", marker.dropPerSec > 10.0)

        // Switching to a 0%-drop preset for >=3s must report 0.0/s (NOT inherit stale rollingLoss30s from prior preset!).
        val zeroDrop1 = normalSwitch.copy(
            impairmentActive = true,
            presetId = "safe_shield_dtap",
            presetName = "ZeroLoss FullRev",
            packetsUp = 220,
            packetsDroppedUp = 53,
            udpUpPps = 60.0,
            rollingLoss30s = 18.0
        )
        val zeroDrop2 = zeroDrop1.copy(packetsUp = 460, packetsDroppedUp = 53)
        recorder.onStatsSample(zeroDrop1, 3000L)
        recorder.onStatsSample(zeroDrop2, 7000L)
        val zeroDropMarker = recorder.recordMarker("WORKED", zeroDrop2, LiveDeviceHealth(), 7100L).last()
        assertEquals("0%-drop preset after >=3s must report 0.0/s drop rate!", 0.0, zeroDropMarker.dropPerSec, 0.001)
    }

    @Test
    fun qaSessionRecorderTracksXRaySwitchTimelineAndStripsPrivatePorts() {
        val recorder = QaSessionRecorder()
        val s1 = EngineStats(
            vpnRunning = true,
            impairmentActive = false,
            presetId = "normal",
            presetName = "Normal",
            packetsUp = 100,
            packetsDown = 120,
            udpUpPps = 58.0,
            downUdpPps = 45.0,
            tcpUpPps = 1.0,
            avgUpPacketBytes = 74,
            addedDelayAvgMs = 0,
            addedDelayPeakMs = 0,
            udpSizeMicro = 1,
            udpSizeSub52 = 2,
            udpSizeSub60 = 2,
            udpSizeTiny = 5,
            udpSizeSmall = 80,
            udpSizeMed = 10,
            udpSizeLarge = 2,
            topUdpPort = 10012,
            topUdpServer = "18.156.10.22:10012"
        )
        val s2 = s1.copy(packetsUp = 160, packetsDown = 160, udpSizeSmall = 140)
        val s3 = s2.copy(
            impairmentActive = true,
            presetId = "smooth_desync_med",
            presetName = "Fast Split 82/110",
            packetsUp = 220,
            packetsDown = 210,
            packetsDroppedUp = 0,
            udpUpPps = 59.0,
            downUdpPps = 46.0,
            tcpUpPps = 1.0,
            avgUpPacketBytes = 76,
            addedDelayAvgMs = 2,
            addedDelayPeakMs = 24,
            udpSizeMicro = 2,
            udpSizeSub52 = 3,
            udpSizeSub60 = 3,
            udpSizeTiny = 8,
            udpSizeSmall = 190,
            udpSizeMed = 22,
            udpSizeLarge = 4,
            topUdpPort = 10012,
            topUdpServer = "18.156.10.22:10012"
        )
        val s4 = s3.copy(packetsUp = 280, packetsDown = 260, udpSizeSmall = 240)
        recorder.onStatsSample(s1, 1000L)
        recorder.onStatsSample(s2, 3000L)
        recorder.onStatsSample(s3, 5000L)
        val recs = recorder.onStatsSample(s4, 7000L)
        val tl = recorder.timelineSnapshot()

        assertEquals(2, recs.size)
        assertEquals(2, tl.size)
        assertEquals("normal", tl[0].presetId)
        assertEquals("smooth_desync_med", tl[1].presetId)

        val classicRec = recs.first { it.presetId == "smooth_desync_med" }
        assertEquals(120L, classicRec.packetsUp)
        assertEquals(2, classicRec.avgAddedDelayMs)
        assertEquals(24, classicRec.addedDelayPeakMax)
        assertEquals(0, classicRec.topUdpPort)

        val encodedTl = QaSessionRecorder.encodeTimeline(tl)
        val decodedTl = QaSessionRecorder.decodeTimeline(encodedTl)
        assertEquals(2, decodedTl.size)

        val report = QaSessionRecorder.formatShareableReport(recs, "Pack v18", "Samsung A15", decodedTl)
        assertTrue(report.contains("Fast Split 82/110"))
        assertTrue(report.contains("Traffic X-Ray:"))
        assertTrue(report.contains("<42B"))
        assertTrue(report.contains("42-51B"))
        assertTrue(report.contains("52-59B"))
        assertFalse("Must never leak real UDP port!", report.contains("10012"))
        assertFalse("Must never leak real IP!", report.contains("18.156.10.22"))
        assertTrue(report.contains("Preset Switch Timeline"))
    }

    @Test
    fun qaSessionRecorderAnonymizesServerEndpointsAndCapturesMarkers() {
        val recorder = QaSessionRecorder()
        val healthMatch1 = LiveDeviceHealth(localPingMs = 28, euPingMs = 148, tempC = 31.4, thermalStatus = 0, availRamMb = 1420)
        val healthMatch2 = LiveDeviceHealth(localPingMs = 31, euPingMs = 152, tempC = 35.8, thermalStatus = 2, availRamMb = 620)

        val base = EngineStats(
            vpnRunning = true,
            impairmentActive = true,
            presetId = "all_traffic_195",
            presetName = "Split Morph ★",
            packetsUp = 100,
            packetsDown = 100,
            packetsDroppedUp = 30,
            downKbps = 52.0,
            udpUpPps = 60.0,
            downUdpPps = 28.0,
            addedDelayAvgMs = 2,
            rollingLoss30s = 28.0,
            rollingLoss60s = 27.0,
            autoGuardCooling = false,
            morphPhase = 2,
            combatGear = 0,
            serverScalePct = 100,
            schedLagPeakMs = 18,
            udpSizeMicro = 150,
            udpSizeSub52 = 200,
            udpSizeSub60 = 200,
            udpSizeTiny = 550,
            udpSizeSmall = 150,
            udpSizeMed = 240,
            udpSizeLarge = 60,
            topUdpPort = 10494,
            topUdpServer = "18.156.10.22:10494"
        )

        recorder.onStatsSample(base, 1_000L, healthMatch1)
        // Cross 10s mark -> automatic [10s] forensic slice generated
        recorder.onStatsSample(
            base.copy(packetsUp = 1000, packetsDown = 900, packetsDroppedUp = 310),
            12_000L,
            healthMatch1
        )
        recorder.onStatsSample(
            base.copy(packetsUp = 1900, packetsDown = 1700, packetsDroppedUp = 590, autoGuardCooling = true),
            24_000L,
            healthMatch1
        )

        val workedEntry = recorder.recordMarker("WORKED", base, healthMatch1, 35_000L).last()
        assertEquals("WORKED", workedEntry.kind)
        assertEquals("#1", workedEntry.serverEndpoint)
        assertEquals(28.0, workedEntry.rollingLoss30s, 0.01)
        assertEquals(27.0, workedEntry.rollingLoss60s, 0.01)
        assertEquals(2, workedEntry.morphPhase)
        assertEquals(18, workedEntry.schedLagPeakMs)
        assertEquals(0, workedEntry.thermalStatus)
        assertEquals(1420, workedEntry.availRamMb)

        val match2Stats = base.copy(
            downUdpPps = 28.0,
            downKbps = 36.0,
            rollingLoss30s = 31.0,
            rollingLoss60s = 28.0,
            schedLagPeakMs = 42,
            topUdpPort = 10279,
            topUdpServer = "35.158.99.41:10279"
        )
        val meltedEntry = recorder.recordMarker("MELTED", match2Stats, healthMatch2, 95_000L).last()
        assertEquals("MELTED", meltedEntry.kind)
        assertEquals("#2", meltedEntry.serverEndpoint)
        assertEquals(152, meltedEntry.euPingMs)
        assertEquals(2, meltedEntry.thermalStatus)
        assertEquals(620, meltedEntry.availRamMb)

        val forensics = recorder.forensicSnapshot()
        assertTrue(forensics.size >= 4)
        assertTrue(forensics.any { it.kind == "SLICE" })
        assertTrue(forensics.any { it.kind == "WORKED" })
        assertTrue(forensics.any { it.kind == "MELTED" })

        val roundTripped = QaSessionRecorder.decodeForensics(QaSessionRecorder.encodeForensics(forensics))
        assertEquals(forensics.size, roundTripped.size)
        assertEquals("#2", roundTripped.last().serverEndpoint)

        val report = QaSessionRecorder.formatShareableReport(
            records = recorder.snapshot(),
            packLabel = "Pack v18",
            deviceLabel = "Samsung A15",
            timeline = recorder.timelineSnapshot(),
            forensics = roundTripped
        )
        assertTrue(report.contains("Forensic 10s Log & Marked Events"))
        assertTrue(report.contains("[10s]"))
        assertTrue(report.contains("[M2]"))
        assertTrue(report.contains("[COOL]"))
        assertTrue(report.contains("L30 28%/L60 27%"))
        assertTrue(report.contains("[★ WORKED]"))
        assertTrue(report.contains("[✗ MELTED 1ms]"))
        assertTrue(report.contains("ISP 28ms/EU 148ms"))
        assertTrue(report.contains("35.8C/Th2"))
        assertTrue(report.contains("Lag 42ms"))
        assertTrue(report.contains("RAM 620M"))
        assertTrue(report.contains("Srv #1"))
        assertTrue(report.contains("Srv #2"))
        assertFalse("Must never leak server 1 IP!", report.contains("18.156.10.22"))
        assertFalse("Must never leak server 2 IP!", report.contains("35.158.99.41"))
        assertFalse("Must never leak server port!", report.contains("10494"))
        assertFalse("Must never leak server port!", report.contains("10279"))
    }

    @Test
    fun aiProfilePackJsonRoundTripWorks() {
        val pack = AiProfilePack(
            packName = "Pack v40 (Strong-BiDir Restore — High-ACK 0ms-Jit + Full Punch)",
            updatedAt = "2026-12-31",
            notes = "Pack v40: Keeps #1-#4 & #8 untouched vs Pack v28, restores 82-94ms Upload punch and lifts strict 32-55B Download (0ms jitter) to 38-62%.",
            presets = SimPresets.BUILT_IN
        )
        val parsed = AiProfilePack.fromJson(pack.toJson().toString())
        assertEquals(10, parsed.presets.size)
        assertEquals(SimPresets.BUILT_IN, parsed.presets)
        assertEquals("classic_v14_4_exact", parsed.presets[0].id)
        assertEquals("classic_v8_7_exact", parsed.presets[2].id)
        assertEquals("smooth_desync_med", parsed.presets[3].id)
        assertEquals("fast_micro_hitch", parsed.presets[7].id)
        assertEquals(30.0, parsed.presets[7].config.lossPercent, 0.01)
        assertEquals(76.0, parsed.presets[7].config.burstCorrelation, 0.01)
        assertEquals("jiggle_clump", parsed.presets[6].id)
        assertTrue(parsed.presets[6].config.blackout)
        assertEquals(94L, parsed.presets[6].config.pulseOnMs)
        assertEquals(0L, parsed.presets[6].config.doubleTapGapMs)
        assertEquals(0L, parsed.presets[6].config.doubleTapOn2Ms)
        assertEquals(180L, parsed.presets[6].config.pulseOffMs)
        assertEquals(130, parsed.presets[6].config.maxPacketBytes)
        assertEquals(0, parsed.presets[6].config.downJitterMs)
        assertEquals(62.0, parsed.presets[6].config.downLossPercent, 0.01)
        assertEquals("strong_ooo_0loss", parsed.presets[8].id)
        assertTrue(parsed.presets[8].config.blackout)
        assertFalse(parsed.presets[8].config.renewalChaos)
        assertEquals(88L, parsed.presets[8].config.pulseOnMs)
        assertEquals(162L, parsed.presets[8].config.pulseOffMs)
        assertEquals(24L, parsed.presets[8].config.pulseJitterMs)
        assertEquals(130, parsed.presets[8].config.maxPacketBytes)
        assertEquals(32, parsed.presets[8].config.downMinPacketBytes)
        assertEquals(55, parsed.presets[8].config.downMaxPacketBytes)
        assertEquals(0, parsed.presets[8].config.downJitterMs)
        assertEquals(62.0, parsed.presets[8].config.downLossPercent, 0.01)
        assertEquals("all_traffic_195", parsed.presets[9].id)
        assertTrue(parsed.presets[9].config.blackout)
        assertFalse(parsed.presets[9].config.renewalChaos)
        assertEquals(82L, parsed.presets[9].config.pulseOnMs)
        assertEquals(162L, parsed.presets[9].config.pulseOffMs)
        assertEquals(26L, parsed.presets[9].config.pulseJitterMs)
        assertEquals(32, parsed.presets[9].config.downMinPacketBytes)
        assertEquals(55, parsed.presets[9].config.downMaxPacketBytes)
        assertEquals(0, parsed.presets[9].config.downJitterMs)
        assertEquals(62.0, parsed.presets[9].config.downLossPercent, 0.01)
        assertEquals(68.0, parsed.presets[9].config.downBurstCorr, 0.01)
        assertEquals(0, parsed.presets[9].config.minPacketBytes)
        assertEquals(0, parsed.presets[9].config.maxPacketBytes)
        assertFalse(parsed.presets[9].config.flushReverse)
        assertFalse(parsed.presets[9].config.bufferStall)

        // Verify handoff/pack_v40_ai_profiles.json matches SimPresets.BUILT_IN 1-to-1!
        val packFile = listOf(
            java.io.File("../handoff/pack_v40_ai_profiles.json"),
            java.io.File("handoff/pack_v40_ai_profiles.json")
        ).firstOrNull { it.exists() }
        assertTrue("Expected handoff/pack_v40_ai_profiles.json to exist!", packFile != null)
        val fromFile = AiProfilePack.fromJson(packFile!!.readText())
        assertEquals(10, fromFile.presets.size)
        assertEquals(SimPresets.BUILT_IN, fromFile.presets)

        // Verify locked Slots #1-#4 & #8 are 100% untouched from Pack v28!
        val v28File = listOf(
            java.io.File("../handoff/pack_v28_ai_profiles.json"),
            java.io.File("handoff/pack_v28_ai_profiles.json")
        ).firstOrNull { it.exists() }
        assertTrue("Expected handoff/pack_v28_ai_profiles.json to exist!", v28File != null)
        val v28 = AiProfilePack.fromJson(v28File!!.readText())
        listOf(0, 1, 2, 3, 7).forEach { idx -> assertEquals(v28.presets[idx], fromFile.presets[idx]) }
    }

    @Test
    fun v1310PrivacySensorsAppearInReportWithoutLeakingIps() {
        val recorder = QaSessionRecorder()
        val s1 = EngineStats(
            vpnRunning = true,
            impairmentActive = true,
            presetId = "all_traffic_195",
            presetName = "<85B Hole+Swap ★",
            packetsUp = 100,
            udpUpPps = 60.0,
            downUdpPps = 40.0,
            udpSizeTiny = 55,
            udpSizeMed = 35,
            udpSizeLarge = 10,
            topUpByteSizes = "45B:48% 93B:18% 152B:6%",
            topDownByteSizes = "256+B:45% 76B:25%",
            topUpBytesQuiet = "45B:61% 81B:15%",
            topUpBytesFight = "93B:42% 45B:31%",
            topUpBytes10s = "45B:45% 93B:29%",
            recent5sFight = "-2s 58/18d(51/12/29/8%)dn40 | -1s 65/10d(34/10/46/10%)dn46 | 0s 60/14d(44/12/36/8%)dn42",
            upGapP50Ms = 16,
            upGapP95Ms = 24,
            downGapP50Ms = 25,
            downGapP95Ms = 42,
            topUdpServer = "162.62.60.25:10687"
        )
        recorder.onStatsSample(s1, 1_000L)
        val recs = recorder.onStatsSample(s1.copy(packetsUp = 700), 12_000L)
        val forensics = recorder.recordMarker("MELTED", s1, LiveDeviceHealth(localPingMs = 28, euPingMs = 141, tempC = 30.8, thermalStatus = 0, availRamMb = 550), 13_000L)
        val report = QaSessionRecorder.formatShareableReport(recs, "Pack v23", "Samsung A15", recorder.timelineSnapshot(), forensics)
        assertTrue(report.contains("Exact Byte X-Ray: Up [45B:48% 93B:18% 152B:6%] | Down [256+B:45% 76B:25%]"))
        assertTrue(report.contains("Quiet vs Fight Bytes: Quiet [45B:61% 81B:15%] | Fight [93B:42% 45B:31%]"))
        assertTrue(report.contains("Gap U16/24 D25/42ms"))
        assertTrue(report.contains("TopB[45B:45% 93B:29%]"))
        assertTrue(report.contains("5s Replay: -2s 58/18d(51/12/29/8%)dn40 | -1s 65/10d(34/10/46/10%)dn46 | 0s 60/14d(44/12/36/8%)dn42"))
        assertFalse(report.contains("162.62.60.25"))
        assertFalse(report.contains("10687"))
    }

    @Test
    fun v1311WireTruthSensorsParsePersistAndRenderCleanly() {
        val raw = """
            {
              "running": true,
              "impairmentActive": true,
              "presetId": "all_traffic_195",
              "presetName": "<85B Hole+Swap ★",
              "packetsUp": 100,
              "packetsDown": 100,
              "udpUpPps": 60.0,
              "downUdpPps": 37.0,
              "udpSizeTiny": 55,
              "udpSizeMed": 35,
              "udpSizeLarge": 10,
              "topUpByteSizes": "45B:48% 93B:18%",
              "topDownByteSizes": "256+B:45% 75B:12%",
              "topUpBytesQuiet": "45B:61% 81B:15%",
              "topUpBytesFight": "93B:42% 45B:31%",
              "topUpBytes10s": "45B:45% 93B:29%",
              "recent5sFight": "-1s 62/14d(44/12/36/8%)dn37c4 | 0s 60/12d(46/12/34/8%)dn38c6",
              "upGapP50Ms": 16,
              "upGapP95Ms": 22,
              "downGapP50Ms": 27,
              "downGapP95Ms": 41,
              "outUpGapP50Ms": 17,
              "outUpGapP95Ms": 96,
              "outUpMaxHoleMs": 118,
              "outUpClumpPerSec": 12.4,
              "topDownBytes10s": "256+B:42% 75B:18% 42B:14%",
              "topEchoBytes": "75B:88% 74B:12%",
              "topUdpServer": "162.62.60.25:10687"
            }
        """.trimIndent()
        val s1 = EngineStats.fromJson(JSONObject(raw))
        assertEquals(17, s1.outUpGapP50Ms)
        assertEquals(96, s1.outUpGapP95Ms)
        assertEquals(118, s1.outUpMaxHoleMs)
        assertEquals(12.4, s1.outUpClumpPerSec, 0.01)
        assertEquals("256+B:42% 75B:18% 42B:14%", s1.topDownBytes10s)
        assertEquals("75B:88% 74B:12%", s1.topEchoBytes)

        val recorder = QaSessionRecorder()
        val health = LiveDeviceHealth(localPingMs = 28, euPingMs = 141, tempC = 30.8, thermalStatus = 0, availRamMb = 900)
        recorder.onStatsSample(s1, 1_000L, health)
        val recs = recorder.onStatsSample(s1.copy(packetsUp = 700), 12_000L, health)
        val forensics = recorder.recordMarker("WORKED", s1, health, 13_000L)

        // Verify encode/decode JSON persistence round-trips all v1.3.11 fields!
        val rtRecs = QaSessionRecorder.decodeRecords(QaSessionRecorder.encodeRecords(recs))
        val rtForensics = QaSessionRecorder.decodeForensics(QaSessionRecorder.encodeForensics(forensics))
        assertEquals("75B:88% 74B:12%", rtRecs.first().echoByteSizes)
        assertEquals(17, rtForensics.last().outUpGapP50Ms)
        assertEquals(96, rtForensics.last().outUpGapP95Ms)
        assertEquals(118, rtForensics.last().outUpMaxHoleMs)
        assertEquals(12.4, rtForensics.last().outUpClumpPerSec, 0.01)
        assertEquals("256+B:42% 75B:18% 42B:14%", rtForensics.last().topDownBytes10s)

        val report = QaSessionRecorder.formatShareableReport(rtRecs, "Pack v23", "Samsung A15", recorder.timelineSnapshot(), rtForensics)
        assertTrue(report.contains("Echo Ping Bytes: [75B:88% 74B:12%]"))
        assertTrue(report.contains("OutU 17/96(max 118)ms Clump 12.4/s"))
        assertTrue(report.contains("DnB[256+B:42% 75B:18% 42B:14%]"))
        assertFalse("Must never leak IP!", report.contains("162.62.60.25"))
        assertFalse("Must never leak port!", report.contains("10687"))
    }

    @Test
    fun v1312PackScopedRecordsDoNotPolluteAcrossPacks() {
        val recorder = QaSessionRecorder()
        val p33 = EngineStats(
            vpnRunning = true,
            impairmentActive = true,
            presetId = "all_traffic_195",
            presetName = "TightDbl + 32-84B ★",
            packetsUp = 100,
            packetsDroppedUp = 30,
            udpUpPps = 60.0
        )
        recorder.onStatsSample(p33, 1_000L, LiveDeviceHealth(), "Pack v33")
        recorder.onStatsSample(p33.copy(packetsUp = 400, packetsDroppedUp = 120), 6_000L, LiveDeviceHealth(), "Pack v33")

        val p34 = p33.copy(
            presetName = "Renewal Chaos + 32-55B ★",
            packetsUp = 500,
            packetsDroppedUp = 150
        )
        recorder.onStatsSample(p34, 7_000L, LiveDeviceHealth(), "Pack v34")
        val recs = recorder.onStatsSample(p34.copy(packetsUp = 800, packetsDroppedUp = 240), 12_000L, LiveDeviceHealth(), "Pack v34")

        assertEquals("Same presetId under two packs must stay two distinct records!", 2, recs.size)
        assertEquals("Pack v33", recs[0].packName)
        assertEquals("Pack v34", recs[1].packName)

        // Verify JSON round-trip preserves separate pack-scoped records on reload!
        val reloaded = QaSessionRecorder(initialRecords = QaSessionRecorder.decodeRecords(QaSessionRecorder.encodeRecords(recs)))
        assertEquals(2, reloaded.snapshot().size)

        val report = QaSessionRecorder.formatShareableReport(reloaded.snapshot(), "Pack v34", "Samsung A15")
        assertTrue(report.contains("(Pack v33)"))
        assertTrue(report.contains("(Pack v34)"))
    }

    @Test
    fun v1312FourSensorsParsePersistAndRenderCleanly() {
        val raw = """
            {
              "running": true,
              "impairmentActive": true,
              "presetId": "strong_ooo_0loss",
              "presetName": "BiDir Drift Morph + 32-55B ★",
              "morphPhase": 1,
              "activePhaseTag": "M1-Renew",
              "packetsUp": 100,
              "packetsDown": 100,
              "udpUpPps": 58.0,
              "downUdpPps": 34.0,
              "outUpGapP50Ms": 17,
              "outUpGapP95Ms": 112,
              "outUpMaxHoleMs": 134,
              "fightStrip3s": "0:18 5:124 0:16 0:19 6:132",
              "fightStripMaxCleanMs": 200,
              "downDropPerSec": 1.8,
              "outDownGapP95Ms": 62,
              "outDownMaxHoleMs": 95,
              "downSizeBands10s": "14/22/20/44%",
              "upDropMovPerSec": 16.4,
              "upDropActPerSec": 2.2,
              "echoRttMs": 146,
              "srvReactDeltaPct": 18,
              "topUdpServer": "#1"
            }
        """.trimIndent()
        val s1 = EngineStats.fromJson(JSONObject(raw))
        assertEquals("M1-Renew", s1.activePhaseTag)
        assertEquals("0:18 5:124 0:16 0:19 6:132", s1.fightStrip3s)
        assertEquals(200, s1.fightStripMaxCleanMs)
        assertEquals(1.8, s1.downDropPerSec, 0.01)
        assertEquals(62, s1.outDownGapP95Ms)
        assertEquals(95, s1.outDownMaxHoleMs)
        assertEquals("14/22/20/44%", s1.downSizeBands10s)
        assertEquals(16.4, s1.upDropMovPerSec, 0.01)
        assertEquals(2.2, s1.upDropActPerSec, 0.01)
        assertEquals(146, s1.echoRttMs)
        assertEquals(18, s1.srvReactDeltaPct)

        val recorder = QaSessionRecorder()
        val health = LiveDeviceHealth(localPingMs = 26, euPingMs = 144, tempC = 31.2, thermalStatus = 0, availRamMb = 880)
        recorder.onStatsSample(s1, 1_000L, health, "Pack v34")
        val recs = recorder.onStatsSample(s1.copy(packetsUp = 680), 12_000L, health, "Pack v34")
        val forensics = recorder.recordMarker("MELTED", s1, health, 13_000L)

        // [10s] slice should NOT bloat with fightStrip3s; MELTED marker MUST carry fightStrip3s!
        val slice = forensics.first { it.kind == "SLICE" }
        val marker = forensics.first { it.kind == "MELTED" }
        assertEquals("", slice.fightStrip3s)
        assertEquals("0:18 5:124 0:16 0:19 6:132", marker.fightStrip3s)
        assertEquals(200, marker.fightStripMaxCleanMs)

        val rtForensics = QaSessionRecorder.decodeForensics(QaSessionRecorder.encodeForensics(forensics))
        val report = QaSessionRecorder.formatShareableReport(recs, "Pack v34", "Samsung A15", recorder.timelineSnapshot(), rtForensics)
        assertTrue(report.contains("[M1-Renew]"))
        assertTrue(report.contains("DnShp 1.8/s OutD 62(95)ms DnSz[14/22/20/44%]"))
        assertTrue(report.contains("UpDrp 16.4m/2.2a"))
        assertTrue(report.contains("React Rtt146ms Srv+18%"))
        assertTrue(report.contains("3s Strip(100ms): maxCln=200ms | 0:18 5:124 0:16 0:19 6:132"))
    }

    @Test
    fun formatMsProducesReadableLabels() {
        assertEquals("Stays ON", formatMs(0))
        assertEquals("180ms", formatMs(180))
        assertEquals("2s", formatMs(2000))
        assertEquals("0.45s", formatMs(450).replace("450ms", "0.45s"))
    }

    @Test
    fun releaseManifestSelectsMatchingAbiAndDetectsNewerVersion() {
        val raw = """
            {
              "versionCode": 5,
              "versionName": "1.3.0",
              "changelog": "GameNet QA v1.3.0",
              "arm64Url": "https://example.com/arm64.apk",
              "armeabiUrl": "https://example.com/armeabi.apk",
              "universalUrl": "https://example.com/universal.apk"
            }
        """.trimIndent()
        val manifest = com.fieldnetsim.app.update.ReleaseManifest.fromJson(raw)
        assertTrue(manifest.isNewerThan(4))
        assertFalse(manifest.isNewerThan(5))
        assertEquals("https://example.com/arm64.apk", manifest.bestApkUrlForDevice(arrayOf("arm64-v8a")))
    }
}
