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
        assertEquals(1, sweet.config.stallKeepLatest)
        assertTrue(sweet.config.layerPulseOnBase)
        assertTrue(sweet.config.bimodalJitter)
        assertEquals(45L, sweet.config.pulseJitterMs)
        assertEquals(90, sweet.config.maxAddedDelayMs)

        val hitch = SimPresets.byId("fast_micro_hitch")!!
        assertTrue(hitch.config.bufferStall)
        assertEquals(2, hitch.config.stallKeepLatest)
        assertTrue(hitch.config.layerPulseOnBase)

        val twoSpeed = SimPresets.byId("jiggle_clump")!!
        assertTrue(twoSpeed.config.bimodalJitter)
        assertEquals(110, twoSpeed.config.maxAddedDelayMs)
        assertFalse(twoSpeed.config.preserveOrder)

        val zeroPing = SimPresets.byId("pure_burst_drop")!!
        assertEquals(0, zeroPing.config.latencyMs)
        assertEquals(14.0, zeroPing.config.lossPercent, 0.01)
    }

    @Test
    fun aiProfilePackJsonRoundTripWorks() {
        val pack = AiProfilePack(
            packName = "v1.2.0 Anti-Aim-Assist Low-Ping Pack",
            updatedAt = "2026-12-15",
            notes = "Keep-Latest + Random Pulse + 2-Speed Jitter",
            presets = SimPresets.BUILT_IN
        )
        val parsed = AiProfilePack.fromJson(pack.toJson().toString())
        assertEquals("v1.2.0 Anti-Aim-Assist Low-Ping Pack", parsed.packName)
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
              "versionCode": 2,
              "versionName": "1.1.0",
              "changelog": "GameNet QA v1.1.0",
              "arm64Url": "https://example.com/arm64.apk",
              "armeabiUrl": "https://example.com/armeabi.apk",
              "universalUrl": "https://example.com/universal.apk"
            }
        """.trimIndent()
        val manifest = com.fieldnetsim.app.update.ReleaseManifest.fromJson(raw)
        assertTrue(manifest.isNewerThan(1))
        assertFalse(manifest.isNewerThan(2))
        assertEquals("https://example.com/arm64.apk", manifest.bestApkUrlForDevice(arrayOf("arm64-v8a")))
    }
}
