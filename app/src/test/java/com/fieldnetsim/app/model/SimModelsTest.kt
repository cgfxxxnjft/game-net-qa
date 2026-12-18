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
            udpOnly = true,
            minPacketBytes = 60,
            maxPacketBytes = 100,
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
            direction = TrafficDirection.UPLOAD,
            preserveOrder = false,
            autoRecoverMs = 0L,
            pulseOnMs = 145L,
            pulseOffMs = 650L,
            pulseJitterMs = 45L,
            layerPulseOnBase = false,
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
        assertTrue(json.getBoolean("flushReverse"))
        assertEquals(60, json.getInt("minPacketBytes"))
        assertEquals(100, json.getInt("maxPacketBytes"))
        assertEquals(310, json.getInt("wavePeriodMs"))
        assertEquals(115, json.getInt("wavePeakMs"))
        assertEquals("sawtooth", json.getString("waveShape"))
        assertTrue(json.getBoolean("udpOnly"))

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
              "presetId": "smooth_desync_med",
              "presetName": "Wave 115ms ★",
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
              "udpSizeTiny": 12,
              "udpSizeSmall": 180,
              "udpSizeMed": 25,
              "udpSizeLarge": 3,
              "topUdpPort": 10012,
              "topUdpPortPkts": 215,
              "downUdpPps": 44.2,
              "topUdpServer": "18.156.10.22:10494"
            }
        """.trimIndent()
        val stats = EngineStats.fromJson(JSONObject(raw))
        assertTrue(stats.vpnRunning)
        assertEquals(0L, stats.totalDropped)
        assertEquals(270L, stats.totalPackets)
        assertEquals(58.5, stats.udpUpPps, 0.01)
        assertEquals(44.2, stats.downUdpPps, 0.01)
        assertEquals("18.156.10.22:10494", stats.topUdpServer)
        assertEquals(76, stats.avgUpPacketBytes)
        assertEquals(64, stats.avgTcpPacketBytes)
        assertEquals(48, stats.addedDelayAvgMs)
        assertEquals(128, stats.addedDelayPeakMs)
        assertEquals(180L, stats.udpSizeSmall)
        assertEquals(10012, stats.topUdpPort)
    }

    @Test
    fun builtInPackV6LowMsPresetsAreValid() {
        SimPresets.setCloudPresets(null)
        assertEquals(7, SimPresets.ALL.size)

        val waveMed = SimPresets.byId("smooth_desync_med")!!
        assertEquals(TrafficDirection.UPLOAD, waveMed.config.direction)
        assertTrue(waveMed.config.udpOnly)
        assertEquals(310, waveMed.config.wavePeriodMs)
        assertEquals(115, waveMed.config.wavePeakMs)
        assertEquals("sawtooth", waveMed.config.waveShape)
        assertEquals(0.0, waveMed.config.lossPercent, 0.01)

        val ambush = SimPresets.byId("fast_micro_hitch")!!
        assertTrue(ambush.config.bufferStall)
        assertTrue(ambush.config.flushReverse)
        assertEquals(145L, ambush.config.pulseOnMs)
        assertEquals(650L, ambush.config.pulseOffMs)
        assertEquals(0.0, ambush.config.lossPercent, 0.01)

        val pacer = SimPresets.byId("jiggle_clump")!!
        assertEquals(30, pacer.config.upBandwidthKbps)
        assertEquals(110, pacer.config.queueBacklogMs)
        assertEquals(0.0, pacer.config.lossPercent, 0.01)

        val heavyWave = SimPresets.byId("strong_ooo_0loss")!!
        assertEquals(155, heavyWave.config.wavePeakMs)
        assertEquals(0.0, heavyWave.config.lossPercent, 0.01)
    }

    @Test
    fun qaSessionRecorderTracksXRayAndSwitchTimeline() {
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
            presetName = "Wave 115ms ★",
            packetsUp = 220,
            packetsDown = 210,
            packetsDroppedUp = 0,
            udpUpPps = 59.0,
            downUdpPps = 46.0,
            tcpUpPps = 1.0,
            avgUpPacketBytes = 76,
            addedDelayAvgMs = 49,
            addedDelayPeakMs = 126,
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

        val wave = recs.first { it.presetId == "smooth_desync_med" }
        assertEquals(120L, wave.packetsUp)
        assertEquals(49, wave.avgAddedDelayMs)
        assertEquals(126, wave.addedDelayPeakMax)
        assertEquals(10012, wave.topUdpPort)

        val encodedTl = QaSessionRecorder.encodeTimeline(tl)
        val decodedTl = QaSessionRecorder.decodeTimeline(encodedTl)
        assertEquals(2, decodedTl.size)

        val report = QaSessionRecorder.formatShareableReport(recs, "Pack v6", "Samsung A15", decodedTl)
        assertTrue(report.contains("Wave 115ms"))
        assertTrue(report.contains("Traffic X-Ray:"))
        assertTrue(report.contains("Top UDP Port: 10012"))
        assertTrue(report.contains("Preset Switch Timeline"))
    }

    @Test
    fun qaSessionRecorderCapturesForensicSlicesAndMarkedEvents() {
        val recorder = QaSessionRecorder()
        val healthMatch1 = LiveDeviceHealth(localPingMs = 28, euPingMs = 114, tempC = 36.4)
        val healthMatch2 = LiveDeviceHealth(localPingMs = 31, euPingMs = 152, tempC = 41.8)

        val base = EngineStats(
            vpnRunning = true,
            impairmentActive = true,
            presetId = "all_traffic_195",
            presetName = "MAX Timed 75ms ALL",
            packetsUp = 100,
            packetsDown = 100,
            packetsDroppedUp = 30,
            downKbps = 52.0,
            udpUpPps = 60.0,
            downUdpPps = 48.0,
            addedDelayAvgMs = 0,
            rollingLoss30s = 24.0,
            rollingLoss60s = 19.0,
            autoGuardCooling = false,
            morphPhase = 2,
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
        assertEquals("18.156.10.22:10494", workedEntry.serverEndpoint)
        assertEquals(24.0, workedEntry.rollingLoss30s, 0.01)
        assertEquals(19.0, workedEntry.rollingLoss60s, 0.01)
        assertEquals(2, workedEntry.morphPhase)

        val match2Stats = base.copy(
            downUdpPps = 34.0,
            downKbps = 36.0,
            rollingLoss30s = 31.0,
            rollingLoss60s = 28.0,
            topUdpPort = 10279,
            topUdpServer = "35.158.99.41:10279"
        )
        val meltedEntry = recorder.recordMarker("MELTED", match2Stats, healthMatch2, 95_000L).last()
        assertEquals("MELTED", meltedEntry.kind)
        assertEquals(152, meltedEntry.euPingMs)

        val forensics = recorder.forensicSnapshot()
        assertTrue(forensics.size >= 4)
        assertTrue(forensics.any { it.kind == "SLICE" })
        assertTrue(forensics.any { it.kind == "WORKED" })
        assertTrue(forensics.any { it.kind == "MELTED" })

        val roundTripped = QaSessionRecorder.decodeForensics(QaSessionRecorder.encodeForensics(forensics))
        assertEquals(forensics.size, roundTripped.size)
        assertEquals("35.158.99.41:10279", roundTripped.last().serverEndpoint)
        assertEquals(28.0, roundTripped.last().rollingLoss60s, 0.01)
        assertEquals(2, roundTripped.last().morphPhase)

        val report = QaSessionRecorder.formatShareableReport(
            records = recorder.snapshot(),
            packLabel = "Pack v13",
            deviceLabel = "Samsung A15",
            timeline = recorder.timelineSnapshot(),
            forensics = roundTripped
        )
        assertTrue(report.contains("Forensic 10s Log & Marked Events"))
        assertTrue(report.contains("[10s]"))
        assertTrue(report.contains("[M2]"))
        assertTrue(report.contains("[COOL]"))
        assertTrue(report.contains("L30 24%/L60 19%"))
        assertTrue(report.contains("[★ WORKED]"))
        assertTrue(report.contains("[✗ MELTED 1ms]"))
        assertTrue(report.contains("ISP 28ms/EU 114ms"))
        assertTrue(report.contains("41.8C"))
        assertTrue(report.contains("Srv 35.158.99.41:10279"))
    }

    @Test
    fun aiProfilePackJsonRoundTripWorks() {
        val pack = AiProfilePack(
            packName = "v1.3.0 Low-MS 60Hz Aim-Assist Break Pack v6",
            updatedAt = "2026-12-15",
            notes = "Sawtooth wave pacing, Ambush reverse flush, 30K rate pacer",
            presets = SimPresets.BUILT_IN
        )
        val parsed = AiProfilePack.fromJson(pack.toJson().toString())
        assertEquals("v1.3.0 Low-MS 60Hz Aim-Assist Break Pack v6", parsed.packName)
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
