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
            latencyMs = 80,
            jitterMs = 75,
            lossPercent = 8.5,
            burstCorrelation = 50.0,
            dupPercent = 3.0,
            downBandwidthKbps = 0,
            upBandwidthKbps = 50,
            queueBacklogMs = 450,
            direction = TrafficDirection.UPLOAD,
            preserveOrder = false,
            autoRecoverMs = 0L,
            pulseOnMs = 320L,
            pulseOffMs = 1400L,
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
        assertEquals(320L, json.getLong("pulseOnMs"))
        assertEquals(1400L, json.getLong("pulseOffMs"))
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
              "presetId": "hold_dump_loop",
              "presetName": "Hold & Dump",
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
    fun builtInGameQaPresetsAreValid() {
        assertEquals(7, SimPresets.ALL.size)
        val choppy = SimPresets.byId("choppy_upload")!!
        assertEquals(TrafficDirection.UPLOAD, choppy.config.direction)
        assertTrue(choppy.config.udpOnly)
        assertEquals(0L, choppy.config.autoRecoverMs)

        val hitch = SimPresets.byId("hold_dump_loop")!!
        assertTrue(hitch.config.bufferStall)
        assertEquals(320L, hitch.config.pulseOnMs)
        assertEquals(1400L, hitch.config.pulseOffMs)

        val squeezed = SimPresets.byId("choked_upload")!!
        assertEquals(50, squeezed.config.upBandwidthKbps)
        assertFalse(squeezed.config.blackout)
    }

    @Test
    fun formatMsProducesReadableLabels() {
        assertEquals("Stays ON", formatMs(0))
        assertEquals("320ms", formatMs(320))
        assertEquals("2s", formatMs(2000))
        assertEquals("1.40s", formatMs(1400))
    }

    @Test
    fun releaseManifestSelectsMatchingAbiAndDetectsNewerVersion() {
        val raw = """
            {
              "versionCode": 2,
              "versionName": "1.1.0",
              "changelog": "GameNet QA update",
              "arm64Url": "https://example.com/arm64.apk",
              "armeabiUrl": "https://example.com/armeabi.apk",
              "universalUrl": "https://example.com/universal.apk"
            }
        """.trimIndent()
        val manifest = com.fieldnetsim.app.update.ReleaseManifest.fromJson(raw)
        assertTrue(manifest.isNewerThan(1))
        assertFalse(manifest.isNewerThan(2))
        assertEquals("https://example.com/arm64.apk", manifest.bestApkUrlForDevice(arrayOf("arm64-v8a", "armeabi-v7a")))
        assertEquals("https://example.com/armeabi.apk", manifest.bestApkUrlForDevice(arrayOf("armeabi-v7a")))
        assertEquals("https://example.com/universal.apk", manifest.bestApkUrlForDevice(arrayOf("x86_64")))
    }
}
