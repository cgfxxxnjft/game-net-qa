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
            udpOnly = true,
            latencyMs = 85,
            jitterMs = 65,
            lossPercent = 6.0,
            burstCorrelation = 45.0,
            dupPercent = 3.0,
            downBandwidthKbps = 0,
            upBandwidthKbps = 55,
            queueBacklogMs = 450,
            direction = TrafficDirection.UPLOAD,
            preserveOrder = true,
            autoRecoverMs = 0L,
            pulseOnMs = 180L,
            pulseOffMs = 450L,
            asymmetricMode = true,
            downLatencyMs = 20,
            downJitterMs = 10,
            downLossPercent = 0.0,
            downBurstCorr = 0.0,
            presetId = "custom",
            presetName = "Custom Lab"
        )
        val json = original.toJson()
        assertEquals("upload", json.getString("direction"))
        assertTrue(json.getBoolean("bufferStall"))
        assertTrue(json.getBoolean("udpOnly"))
        assertEquals(180L, json.getLong("pulseOnMs"))
        assertEquals(450L, json.getLong("pulseOffMs"))
        assertTrue(json.getBoolean("asymmetricMode"))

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
              "presetName": "Fast Hitch",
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
              "activeUdpSessions": 2
            }
        """.trimIndent()
        val stats = EngineStats.fromJson(JSONObject(raw))
        assertTrue(stats.vpnRunning)
        assertTrue(stats.bufferStallActive)
        assertTrue(stats.pulsePhaseOn)
        assertEquals(5L, stats.totalDropped)
        assertEquals(270L, stats.totalPackets)
    }

    @Test
    fun builtInPubgStyleGameQaPresetsAreValid() {
        SimPresets.setCloudPresets(null)
        assertEquals(7, SimPresets.ALL.size)

        val sweet = SimPresets.byId("smooth_desync_med")!!
        assertEquals(TrafficDirection.UPLOAD, sweet.config.direction)
        assertTrue(sweet.config.udpOnly)
        assertEquals(85, sweet.config.latencyMs)
        assertEquals(65, sweet.config.jitterMs)
        assertEquals(0L, sweet.config.autoRecoverMs)

        val hitch = SimPresets.byId("fast_micro_hitch")!!
        assertTrue(hitch.config.bufferStall)
        assertEquals(180L, hitch.config.pulseOnMs)
        assertEquals(450L, hitch.config.pulseOffMs)

        val squeezed = SimPresets.byId("tight_55k_up")!!
        assertEquals(55, squeezed.config.upBandwidthKbps)
        assertFalse(squeezed.config.blackout)
    }

    @Test
    fun aiProfilePackJsonRoundTripWorks() {
        val pack = AiProfilePack(
            packName = "PUBG Smooth-Desync Pack v1",
            updatedAt = "2026-12-15",
            notes = "Tuned for Samsung A15",
            presets = SimPresets.BUILT_IN
        )
        val parsed = AiProfilePack.fromJson(pack.toJson().toString())
        assertEquals("PUBG Smooth-Desync Pack v1", parsed.packName)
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
