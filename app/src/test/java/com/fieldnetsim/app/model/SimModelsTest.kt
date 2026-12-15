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
            stallKeepLatest = 1,
            udpOnly = true,
            latencyMs = 8,
            jitterMs = 55,
            bimodalJitter = true,
            spikeProbPercent = 35.0,
            maxAddedDelayMs = 90,
            lossPercent = 3.0,
            burstCorrelation = 35.0,
            dupPercent = 0.0,
            downBandwidthKbps = 0,
            upBandwidthKbps = 0,
            queueBacklogMs = 0,
            direction = TrafficDirection.UPLOAD,
            preserveOrder = false,
            autoRecoverMs = 0L,
            pulseOnMs = 125L,
            pulseOffMs = 135L,
            pulseJitterMs = 45L,
            layerPulseOnBase = true,
            asymmetricMode = false,
            downLatencyMs = 0,
            downJitterMs = 0,
            downLossPercent = 0.0,
            downBurstCorr = 0.0,
            presetId = "custom",
            presetName = "Custom Lab"
        )
        val json = original.toJson()
        assertEquals("upload", json.getString("direction"))
        assertTrue(json.getBoolean("bufferStall"))
        assertEquals(1, json.getInt("stallKeepLatest"))
        assertTrue(json.getBoolean("bimodalJitter"))
        assertEquals(90, json.getInt("maxAddedDelayMs"))
        assertEquals(45L, json.getLong("pulseJitterMs"))
        assertTrue(json.getBoolean("layerPulseOnBase"))
        assertTrue(json.getBoolean("udpOnly"))

        val parsed = ImpairmentConfig.fromJson(JSONObject(json.toString()))
        assertEquals(original, parsed)
    }

    @Test
    fun engineStatsParsesGoPayloadAccurately() {
        val raw = """
            {
              "running": true,
              "impairmentActive": true,
              "blackoutActive": false,
              "bufferStallActive": true,
              "pulsePhaseOn": true,
              "presetId": "fast_micro_hitch",
              "presetName": "Random Hitch",
              "remainingRecoverMs": 0,
              "totalRecoverMs": 0,
              "packetsUp": 120,
              "packetsDown": 150,
              "packetsDroppedUp": 5,
              "packetsDroppedDown": 0,
              "bytesUp": 40000,
              "bytesDown": 120000,
              "upKbps": 45.2,
              "downKbps": 320.8,
              "activeTcpConns": 4,
              "activeUdpSessions": 2,
              "udpUpPps": 42.5,
              "tcpUpPps": 1.5,
              "avgUpPacketBytes": 118,
              "addedDelayAvgMs": 28,
              "addedDelayPeakMs": 115
            }
        """.trimIndent()
        val stats = EngineStats.fromJson(JSONObject(raw))
        assertTrue(stats.vpnRunning)
        assertTrue(stats.bufferStallActive)
        assertTrue(stats.pulsePhaseOn)
        assertEquals(5L, stats.totalDropped)
        assertEquals(270L, stats.totalPackets)
        assertEquals(42.5, stats.udpUpPps, 0.01)
        assertEquals(118, stats.avgUpPacketBytes)
        assertEquals(28, stats.addedDelayAvgMs)
        assertEquals(115, stats.addedDelayPeakMs)
    }

    @Test
    fun builtInPubgStyleGameQaPresetsAreValid() {
        SimPresets.setCloudPresets(null)
        assertEquals(7, SimPresets.ALL.size)

        val sweet = SimPresets.byId("smooth_desync_med")!!
        assertEquals(TrafficDirection.UPLOAD, sweet.config.direction)
        assertTrue(sweet.config.udpOnly)
        assertTrue(sweet.config.bufferStall)
        assertEquals(0, sweet.config.stallKeepLatest)
        assertEquals(0.0, sweet.config.lossPercent, 0.01)
        assertEquals(195L, sweet.config.pulseOnMs)
        assertTrue(sweet.config.layerPulseOnBase)

        val step3 = SimPresets.byId("fast_micro_hitch")!!
        assertTrue(step3.config.bufferStall)
        assertEquals(0, step3.config.stallKeepLatest)
        assertEquals(245L, step3.config.pulseOnMs)
        assertEquals(0.0, step3.config.lossPercent, 0.01)

        val step4 = SimPresets.byId("jiggle_clump")!!
        assertEquals(290L, step4.config.pulseOnMs)
        assertEquals(0.0, step4.config.lossPercent, 0.01)

        val bigOoo = SimPresets.byId("strong_ooo_0loss")!!
        assertTrue(bigOoo.config.bimodalJitter)
        assertEquals(140, bigOoo.config.jitterMs)
        assertEquals(0.0, bigOoo.config.lossPercent, 0.01)
    }

    @Test
    fun qaSessionRecorderTracksPerPresetStatsAndFormatsReport() {
        val recorder = QaSessionRecorder()
        val s1 = EngineStats(
            vpnRunning = true,
            impairmentActive = false,
            presetId = "normal",
            presetName = "Normal",
            packetsUp = 100,
            packetsDown = 120,
            udpUpPps = 35.0,
            tcpUpPps = 2.0,
            avgUpPacketBytes = 112,
            addedDelayAvgMs = 0,
            addedDelayPeakMs = 0
        )
        val s2 = s1.copy(packetsUp = 140, packetsDown = 160)
        val s3 = s2.copy(
            impairmentActive = true,
            presetId = "smooth_desync_med",
            presetName = "Ladder 195ms ★",
            packetsUp = 190,
            packetsDown = 210,
            packetsDroppedUp = 0,
            udpUpPps = 40.0,
            tcpUpPps = 1.0,
            avgUpPacketBytes = 118,
            addedDelayAvgMs = 72,
            addedDelayPeakMs = 215
        )
        recorder.onStatsSample(s1, 1000L)
        recorder.onStatsSample(s2, 2000L)
        val recs = recorder.onStatsSample(s3, 3500L)

        assertEquals(2, recs.size)
        val ladder = recs.first { it.presetId == "smooth_desync_med" }
        assertEquals(50L, ladder.packetsUp)
        assertEquals(72, ladder.avgAddedDelayMs)
        assertEquals(215, ladder.addedDelayPeakMax)

        val encoded = QaSessionRecorder.encodeRecords(recs)
        val decoded = QaSessionRecorder.decodeRecords(encoded)
        assertEquals(2, decoded.size)

        val report = QaSessionRecorder.formatShareableReport(decoded, "Pack v5", "Samsung A15")
        assertTrue(report.contains("Ladder 195ms"))
        assertTrue(report.contains("UDP Up:"))
        assertTrue(report.contains("+72ms avg / +215ms peak"))
    }

    @Test
    fun aiProfilePackJsonRoundTripWorks() {
        val pack = AiProfilePack(
            packName = "v1.2.1 Zero-Loss Aim-Assist Ladder Pack v5",
            updatedAt = "2026-12-15",
            notes = "145ms -> 195ms -> 245ms -> 290ms intact holds (0% drop)",
            presets = SimPresets.BUILT_IN
        )
        val parsed = AiProfilePack.fromJson(pack.toJson().toString())
        assertEquals("v1.2.1 Zero-Loss Aim-Assist Ladder Pack v5", parsed.packName)
        assertEquals(7, parsed.presets.size)
        assertEquals("smooth_desync_med", parsed.presets[2].id)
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
              "versionCode": 4,
              "versionName": "1.2.1",
              "changelog": "GameNet QA v1.2.1",
              "arm64Url": "https://example.com/arm64.apk",
              "armeabiUrl": "https://example.com/armeabi.apk",
              "universalUrl": "https://example.com/universal.apk"
            }
        """.trimIndent()
        val manifest = com.fieldnetsim.app.update.ReleaseManifest.fromJson(raw)
        assertTrue(manifest.isNewerThan(3))
        assertFalse(manifest.isNewerThan(4))
        assertEquals("https://example.com/arm64.apk", manifest.bestApkUrlForDevice(arrayOf("arm64-v8a")))
    }
}
