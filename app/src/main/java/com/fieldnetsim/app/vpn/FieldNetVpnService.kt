package com.fieldnetsim.app.vpn

import android.app.ActivityManager
import android.app.Notification
import android.app.NotificationChannel
import android.app.NotificationManager
import android.app.PendingIntent
import android.content.ClipData
import android.content.ClipboardManager
import android.content.Context
import android.content.Intent
import android.content.pm.ServiceInfo
import android.content.IntentFilter
import android.net.LocalServerSocket
import android.net.LocalSocket
import android.net.LocalSocketAddress
import android.net.VpnService
import android.os.BatteryManager
import android.os.Build
import android.os.Handler
import android.os.Looper
import android.os.ParcelFileDescriptor
import android.os.PowerManager
import android.os.Process
import android.provider.Settings
import android.system.Os
import android.util.Log
import android.widget.Toast
import androidx.core.app.NotificationCompat
import com.fieldnetsim.app.MainActivity
import com.fieldnetsim.app.model.EngineStats
import com.fieldnetsim.app.model.ImpairmentConfig
import com.fieldnetsim.app.model.LiveDeviceHealth
import com.fieldnetsim.app.model.QaSessionRecorder
import com.fieldnetsim.app.model.SimPrefs
import com.fieldnetsim.app.model.SimPresets
import com.fieldnetsim.app.model.SimStateBus
import com.fieldnetsim.app.model.formatMs
import com.fieldnetsim.app.overlay.FloatingOverlayManager
import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.Job
import kotlinx.coroutines.SupervisorJob
import kotlinx.coroutines.cancel
import kotlinx.coroutines.delay
import kotlinx.coroutines.isActive
import kotlinx.coroutines.launch
import org.json.JSONObject
import java.io.BufferedReader
import java.io.BufferedWriter
import java.io.File
import java.io.InputStreamReader
import java.io.OutputStreamWriter
import java.net.InetSocketAddress
import java.net.Socket
import java.util.concurrent.Executors
import java.util.concurrent.atomic.AtomicBoolean

class FieldNetVpnService : VpnService() {

    private val scope = CoroutineScope(SupervisorJob() + Dispatchers.IO)
    private val fastCmdExecutor = Executors.newSingleThreadExecutor { r ->
        Thread(r, "FieldNetFastCmd").apply { priority = Thread.MAX_PRIORITY }
    }
    private val mainHandler = Handler(Looper.getMainLooper())
    private lateinit var prefs: SimPrefs
    private lateinit var sessionRecorder: QaSessionRecorder
    private var lastReportSaveMs = 0L
    private var overlayManager: FloatingOverlayManager? = null

    private val running = AtomicBoolean(false)
    private val startGen = java.util.concurrent.atomic.AtomicLong(0L)
    private val sockSeq = java.util.concurrent.atomic.AtomicLong(0L)
    private val clearGen = java.util.concurrent.atomic.AtomicLong(0L)
    private val lifecycleLock = Any()
    @Volatile
    private var lastAutoSendAtMs = 0L
    @Volatile
    private var activeTunSockPath: String? = null
    @Volatile
    private var activeCtrlSockPath: String? = null
    private var tunPfd: ParcelFileDescriptor? = null
    private var engineProcess: java.lang.Process? = null
    private var protectServer: LocalServerSocket? = null
    private var controlSocket: LocalSocket? = null
    private var controlWriter: BufferedWriter? = null
    private val controlWriteLock = Any()

    private var protectJob: Job? = null
    private var controlReadJob: Job? = null
    private var stderrJob: Job? = null
    private var diagProbeJob: Job? = null

    @Volatile
    private var currentHealth = LiveDeviceHealth()

    override fun onCreate() {
        super.onCreate()
        prefs = SimPrefs(this)
        val savedRecords = prefs.getSessionRecords()
        val savedTimeline = prefs.getSessionTimeline()
        val savedForensics = prefs.getForensicLog()
        sessionRecorder = QaSessionRecorder(savedRecords, savedTimeline, savedForensics)
        SimStateBus.updateSessionRecords(savedRecords, savedTimeline, savedForensics)
        ensureNotificationChannel()
        overlayManager = FloatingOverlayManager(
            context = this,
            onToggleArmed = { toggleArmedPreset() },
            onApplyConfig = { cfg -> applyConfig(cfg) },
            onRestoreNormal = {
                applyConfig(ImpairmentConfig.normal())
            },
            onOverlayPrefsChanged = { SimStateBus.bumpOverlayPrefsRevision() },
            onMarkEvent = { kind -> recordForensicMarker(kind) }
        )
    }

    override fun onStartCommand(intent: Intent?, flags: Int, startId: Int): Int {
        when (intent?.action) {
            ACTION_START -> startVpnEngine()
            ACTION_STOP -> stopVpnEngine()
            ACTION_RESTORE_NORMAL -> {
                applyConfig(ImpairmentConfig.normal())
            }
            ACTION_TOGGLE_ARMED -> toggleArmedPreset()
            ACTION_APPLY_CONFIG -> {
                val json = intent.getStringExtra(EXTRA_CONFIG_JSON)
                if (!json.isNullOrBlank()) {
                    runCatching { ImpairmentConfig.fromJson(JSONObject(json)) }
                        .onSuccess { applyConfig(it) }
                }
            }
            ACTION_UPDATE_OVERLAY -> {
                refreshOverlay()
                if (running.get()) {
                    updateNotification(SimStateBus.stats.value)
                }
            }
            ACTION_COPY_REPORT -> copySessionReportToClipboard()
            ACTION_SEND_REPORT -> sendSessionReportToAi(silentIfEmpty = false)
            ACTION_MARK_EVENT -> {
                val kind = intent.getStringExtra(EXTRA_MARK_KIND) ?: "MELTED"
                recordForensicMarker(kind)
            }
            ACTION_CLEAR_REPORT -> {
                clearGen.incrementAndGet()
                val cleared = sessionRecorder.clearAll()
                prefs.clearSessionRecords()
                SimStateBus.updateSessionRecords(cleared, emptyList(), emptyList())
                SimStateBus.setCloudSendStatus(null)
            }
        }
        return START_STICKY
    }

    override fun onRevoke() {
        stopVpnEngine()
        super.onRevoke()
    }

    override fun onDestroy() {
        stopVpnEngine()
        fastCmdExecutor.shutdownNow()
        scope.cancel()
        super.onDestroy()
    }

    private fun startVpnEngine() {
        if (!running.compareAndSet(false, true)) {
            refreshOverlay()
            return
        }
        val myStartGen = startGen.incrementAndGet()

        SimStateBus.setError(null)
        prefs.getCloudProfilePack()?.let { SimPresets.setCloudPresets(it.presets) }
        SimStateBus.updateArmedConfig(prefs.getActiveConfigForSelectedPreset())
        startForegroundCompat(buildNotification(SimStateBus.stats.value))

        scope.launch {
            try {
                val binary = File(applicationInfo.nativeLibraryDir, "libnetengine.so")
                if (!binary.exists()) {
                    throw IllegalStateException("Engine binary missing at ${binary.absolutePath}")
                }

                // 1. Build TUN interface
                val builder = Builder()
                    .setSession("GameNet QA")
                    .setMtu(1500)
                    .addAddress("10.215.174.1", 32)
                    .addRoute("0.0.0.0", 0)
                    .addAddress("fd00:215:174::1", 128)
                    .addRoute("::", 0)
                    .addDnsServer("8.8.8.8")
                    .addDnsServer("1.1.1.1")
                    .setBlocking(true)

                val targets = prefs.getTargetPackages()
                if (targets.isNotEmpty()) {
                    var added = 0
                    for (pkg in targets) {
                        if (pkg == packageName) continue
                        runCatching {
                            builder.addAllowedApplication(pkg)
                            added++
                        }
                    }
                    if (added == 0) {
                        builder.addDisallowedApplication(packageName)
                    }
                } else {
                    builder.addDisallowedApplication(packageName)
                }

                val pfd = builder.establish()
                    ?: throw IllegalStateException("VPN permission not granted or revoked by Android")
                synchronized(lifecycleLock) {
                    if (!running.get() || startGen.get() != myStartGen) {
                        runCatching { pfd.close() }
                        return@launch
                    }
                    tunPfd = pfd
                }

                // 2. Start VpnService.protect(fd) abstract LocalServerSocket
                val suffix = "${Process.myPid()}_${System.currentTimeMillis()}_${sockSeq.incrementAndGet()}"
                val protectName = "gamenetqa_protect_$suffix"
                val server = LocalServerSocket(protectName)
                synchronized(lifecycleLock) {
                    if (!running.get() || startGen.get() != myStartGen) {
                        runCatching { server.close() }
                        return@launch
                    }
                    protectServer = server
                }
                protectJob = launch { runProtectServer(server) }

                // 3. Prepare cache socket paths for TUN handoff & JSON control
                val tunSockPath = File(cacheDir, "tun_$suffix.sock").absolutePath
                val controlSockPath = File(cacheDir, "ctrl_$suffix.sock").absolutePath
                activeTunSockPath = tunSockPath
                activeCtrlSockPath = controlSockPath
                File(tunSockPath).delete()
                File(controlSockPath).delete()

                // 4. Launch native Go netstack + impairment engine
                val pb = ProcessBuilder(
                    binary.absolutePath,
                    "-protect-sock=@$protectName",
                    "-tun-sock=$tunSockPath",
                    "-control-sock=$controlSockPath",
                    "-mtu=1500"
                )
                pb.redirectErrorStream(false)
                val proc = pb.start()
                synchronized(lifecycleLock) {
                    if (!running.get() || startGen.get() != myStartGen) {
                        runCatching { proc.destroy() }
                        return@launch
                    }
                    engineProcess = proc
                }

                stderrJob = launch {
                    runCatching {
                        BufferedReader(InputStreamReader(proc.errorStream)).use { br ->
                            var line: String?
                            while (br.readLine().also { line = it } != null) {
                                Log.w(TAG, "netengine: $line")
                            }
                        }
                    }
                }

                // 5. Wait for TUN_READY, send TUN fd via SCM_RIGHTS, wait for ENGINE_READY
                val stdoutReader = BufferedReader(InputStreamReader(proc.inputStream))
                waitForToken(stdoutReader, "TUN_READY", 6000L, proc)
                if (!running.get() || startGen.get() != myStartGen) return@launch
                sendTunFdOverUnixSocket(tunSockPath, pfd)
                waitForToken(stdoutReader, "ENGINE_READY", 6000L, proc)
                if (!running.get() || startGen.get() != myStartGen) return@launch

                // 6. Connect JSON control channel
                connectControlSocket(controlSockPath, myStartGen)
                if (!running.get() || startGen.get() != myStartGen) return@launch
                startDiagnosticProbeLoop()

                // Ensure clean normal initial state
                sendConfigToEngine(ImpairmentConfig.normal())
                SimStateBus.updateStats(
                    SimStateBus.stats.value.copy(
                        vpnRunning = true,
                        impairmentActive = false,
                        blackoutActive = false,
                        presetId = "normal",
                        presetName = "Normal",
                        statusMessage = "Connected — Normal full speed"
                    )
                )

                refreshOverlay()
                updateNotification(SimStateBus.stats.value)
            } catch (e: Exception) {
                Log.e(TAG, "Failed to start FieldNet VPN engine", e)
                if (running.get() && startGen.get() == myStartGen) {
                    SimStateBus.setError(e.message ?: "Failed to start VPN engine")
                    stopVpnEngine()
                }
            }
        }
    }

    private fun waitForToken(
        reader: BufferedReader,
        token: String,
        timeoutMs: Long,
        proc: java.lang.Process
    ) {
        val result = java.util.concurrent.CompletableFuture<Boolean>()
        val waiter = Thread({
            try {
                while (!result.isDone) {
                    val line = reader.readLine()
                    if (line == null) {
                        result.completeExceptionally(IllegalStateException("Engine exited before $token"))
                        return@Thread
                    }
                    if (line.trim() == token) {
                        result.complete(true)
                        return@Thread
                    }
                }
            } catch (e: Exception) {
                result.completeExceptionally(e)
            }
        }, "WaitToken-$token").apply { isDaemon = true }
        waiter.start()
        try {
            result.get(timeoutMs, java.util.concurrent.TimeUnit.MILLISECONDS)
        } catch (_: java.util.concurrent.TimeoutException) {
            result.cancel(true)
            runCatching { proc.destroy() }
            throw IllegalStateException("Timed out waiting for $token")
        } catch (e: java.util.concurrent.ExecutionException) {
            throw (e.cause as? Exception) ?: IllegalStateException("Engine failed before $token", e)
        }
    }

    private fun sendTunFdOverUnixSocket(sockPath: String, pfd: ParcelFileDescriptor) {
        var lastErr: Exception? = null
        repeat(20) {
            try {
                LocalSocket().use { sock ->
                    sock.connect(LocalSocketAddress(sockPath, LocalSocketAddress.Namespace.FILESYSTEM))
                    sock.setFileDescriptorsForSend(arrayOf(pfd.fileDescriptor))
                    sock.outputStream.write(byteArrayOf(1))
                    sock.outputStream.flush()
                    val ack = sock.inputStream.read()
                    if (ack != 1) {
                        throw IllegalStateException("Unexpected TUN handoff ack: $ack")
                    }
                }
                return
            } catch (e: Exception) {
                lastErr = e
                Thread.sleep(60)
            }
        }
        throw lastErr ?: IllegalStateException("Could not hand off TUN fd")
    }

    private fun runProtectServer(server: LocalServerSocket) {
        while (running.get()) {
            val client = try {
                server.accept()
            } catch (_: Exception) {
                break
            }
            try {
                client.use { sock ->
                    sock.soTimeout = 1500
                    // Must read payload byte before reading ancillaryFileDescriptors on Android
                    val b = sock.inputStream.read()
                    if (b < 0) return@use
                    val fds = sock.ancillaryFileDescriptors
                    var ok = false
                    if (fds != null && fds.isNotEmpty()) {
                        for (fd in fds) {
                            try {
                                ParcelFileDescriptor.dup(fd).use { dupPfd ->
                                    if (protect(dupPfd.fd)) {
                                        ok = true
                                    }
                                }
                            } catch (e: Exception) {
                                Log.w(TAG, "protect(fd) error", e)
                            } finally {
                                runCatching { Os.close(fd) }
                            }
                        }
                    }
                    sock.outputStream.write(if (ok) 1 else 0)
                    sock.outputStream.flush()
                }
            } catch (_: Exception) {
                // Individual socket timeout/close — keep server running
            }
        }
    }

    private fun connectControlSocket(sockPath: String, expectedGen: Long) {
        val sock = LocalSocket()
        var connected = false
        repeat(20) {
            if (!running.get() || startGen.get() != expectedGen) {
                runCatching { sock.close() }
                return
            }
            try {
                sock.connect(LocalSocketAddress(sockPath, LocalSocketAddress.Namespace.FILESYSTEM))
                connected = true
                return@repeat
            } catch (_: Exception) {
                Thread.sleep(50)
            }
        }
        if (!connected) {
            sock.close()
            throw IllegalStateException("Could not connect to engine control socket")
        }

        synchronized(lifecycleLock) {
            if (!running.get() || startGen.get() != expectedGen) {
                runCatching { sock.close() }
                return
            }
            controlSocket = sock
            synchronized(controlWriteLock) {
                controlWriter = BufferedWriter(OutputStreamWriter(sock.outputStream))
            }
        }

        controlReadJob = scope.launch {
            try {
                BufferedReader(InputStreamReader(sock.inputStream)).use { reader ->
                    var line: String? = null
                    var lastNotifActive: Boolean? = null
                    var lastNotifPresetId: String? = null
                    var activeMatchAccumMs = 0L
                    var lobbyIdleAccumMs = 0L
                    var lastLoopMs = System.currentTimeMillis()
                    while (running.get() && reader.readLine().also { line = it } != null) {
                        val raw = line ?: continue
                        runCatching {
                            val genBefore = clearGen.get()
                            val stats = EngineStats.fromJson(JSONObject(raw))
                            SimStateBus.updateStats(stats)
                            val nowMs = System.currentTimeMillis()
                            val stepMs = (nowMs - lastLoopMs).coerceIn(0L, 1500L)
                            lastLoopMs = nowMs

                            // Smart Match-End Auto-Send: fires ONCE after returning to lobby (Up < 15/s for 25s)
                            // following real gameplay (Up >= 35/s for 45s+). Never spams on quick Tap-OFF rests!
                            if (stats.udpUpPps >= 35.0) {
                                activeMatchAccumMs += stepMs
                                lobbyIdleAccumMs = 0L
                            } else if (stats.udpUpPps < 15.0 && activeMatchAccumMs >= 45_000L) {
                                lobbyIdleAccumMs += stepMs
                                if (lobbyIdleAccumMs >= 25_000L &&
                                    nowMs - lastAutoSendAtMs >= 120_000L &&
                                    prefs.isAutoSendOnMatchEnd() &&
                                    prefs.getAiUploadToken().isNotBlank()
                                ) {
                                    lastAutoSendAtMs = nowMs
                                    activeMatchAccumMs = 0L
                                    lobbyIdleAccumMs = 0L
                                    sendSessionReportToAi(silentIfEmpty = true)
                                }
                            } else {
                                lobbyIdleAccumMs = 0L
                            }

                            val packName = activePackLabel()
                            val recs = sessionRecorder.onStatsSample(stats, nowMs, currentHealth, packName)
                            val tl = sessionRecorder.timelineSnapshot()
                            val fl = sessionRecorder.forensicSnapshot()
                            val presetChanged = (lastNotifActive != stats.impairmentActive || lastNotifPresetId != stats.presetId)
                            // Never overwrite a fresh ACTION_CLEAR_REPORT with stale pre-clear snapshots!
                            if (clearGen.get() == genBefore) {
                                SimStateBus.updateSessionRecords(recs, tl, fl)
                                // v1.3.12 Fix: debounce SimPrefs XML writes to 15s (plus immediate flush on preset switch)
                                // instead of rewriting full XML every 2s during active gunfights!
                                if (presetChanged || nowMs - lastReportSaveMs >= 15_000L) {
                                    lastReportSaveMs = nowMs
                                    prefs.saveSessionRecords(recs)
                                    prefs.saveSessionTimeline(tl)
                                    prefs.saveForensicLog(fl)
                                }
                            }
                            overlayManager?.updateStats(stats)
                            // v1.3.12 Fix: NEVER re-post notification on pulse blackoutActive flips (kills 2-4x/s Binder IPC!).
                            if (presetChanged) {
                                lastNotifActive = stats.impairmentActive
                                lastNotifPresetId = stats.presetId
                                updateNotification(stats)
                            }
                        }
                    }
                }
            } catch (_: Exception) {
                // Socket closed on shutdown
            }
        }
    }

    private fun activePackLabel(): String =
        prefs.getCloudProfilePack()?.packName
            ?: "Built-in Pack v41 (v${com.fieldnetsim.app.BuildConfig.VERSION_NAME})"

    private fun startDiagnosticProbeLoop() {
        diagProbeJob?.cancel()
        diagProbeJob = scope.launch {
            while (isActive && running.get()) {
                val tempC = readBatteryTempC()
                val thermal = readThermalStatus()
                val ramMb = readAvailRamMb()
                val localMs = measureTcpConnectMs("1.1.1.1", 443)
                val euMs = measureTcpConnectMs("ec2.eu-central-1.amazonaws.com", 443)
                val next = LiveDeviceHealth(
                    localPingMs = if (localMs >= 0) localMs else currentHealth.localPingMs,
                    euPingMs = if (euMs >= 0) euMs else currentHealth.euPingMs,
                    tempC = if (tempC > 0.0) tempC else currentHealth.tempC,
                    thermalStatus = if (thermal >= 0) thermal else currentHealth.thermalStatus,
                    availRamMb = if (ramMb >= 0) ramMb else currentHealth.availRamMb
                )
                currentHealth = next
                SimStateBus.updateDeviceHealth(next)
                delay(12_000L)
            }
        }
    }

    private fun readBatteryTempC(): Double {
        return runCatching {
            val intent = registerReceiver(null, IntentFilter(Intent.ACTION_BATTERY_CHANGED))
            val tenths = intent?.getIntExtra(BatteryManager.EXTRA_TEMPERATURE, 0) ?: 0
            if (tenths > 0) tenths / 10.0 else 0.0
        }.getOrDefault(0.0)
    }

    private fun readThermalStatus(): Int {
        return runCatching {
            if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.Q) {
                val pm = getSystemService(Context.POWER_SERVICE) as? PowerManager
                pm?.currentThermalStatus ?: -1
            } else {
                -1
            }
        }.getOrDefault(-1)
    }

    private fun readAvailRamMb(): Int {
        return runCatching {
            val am = getSystemService(Context.ACTIVITY_SERVICE) as? ActivityManager ?: return -1
            val info = ActivityManager.MemoryInfo()
            am.getMemoryInfo(info)
            (info.availMem / (1024L * 1024L)).toInt().coerceAtLeast(0)
        }.getOrDefault(-1)
    }

    @Volatile
    private var cachedProbeHosts = mutableMapOf<String, Pair<java.net.InetAddress, Long>>()

    private fun measureTcpConnectMs(host: String, port: Int): Int {
        return runCatching {
            val nowMs = System.currentTimeMillis()
            val cached = synchronized(cachedProbeHosts) { cachedProbeHosts[host] }
            val addr = if (cached != null && nowMs - cached.second < 300_000L) {
                cached.first
            } else {
                val resolved = java.net.InetAddress.getByName(host)
                synchronized(cachedProbeHosts) { cachedProbeHosts[host] = resolved to nowMs }
                resolved
            }
            // Start timer AFTER DNS resolution so EU ping shows true transatlantic RTT (zero fake DNS TTL spikes!)
            val startNs = System.nanoTime()
            Socket().use { sock ->
                sock.connect(InetSocketAddress(addr, port), 2500)
            }
            ((System.nanoTime() - startNs) / 1_000_000L).toInt().coerceIn(1, 5000)
        }.getOrDefault(-1)
    }

    private fun recordForensicMarker(kind: String) {
        // v1.3.12 Fix: capture stats timestamp immediately, then run battery/thermal/RAM/XML off the UI thread!
        val stats = SimStateBus.stats.value
        val markTimeMs = System.currentTimeMillis()
        scope.launch(Dispatchers.IO) {
            val tempC = readBatteryTempC()
            val thermal = readThermalStatus()
            val ramMb = readAvailRamMb()
            val health = currentHealth.copy(
                tempC = if (tempC > 0.0) tempC else currentHealth.tempC,
                thermalStatus = if (thermal >= 0) thermal else currentHealth.thermalStatus,
                availRamMb = if (ramMb >= 0) ramMb else currentHealth.availRamMb
            )
            currentHealth = health
            SimStateBus.updateDeviceHealth(health)

            val fl = sessionRecorder.recordMarker(kind, stats, health, markTimeMs)
            val recs = sessionRecorder.snapshot()
            val tl = sessionRecorder.timelineSnapshot()
            prefs.saveForensicLog(fl)
            SimStateBus.updateSessionRecords(recs, tl, fl)

            val label = if (kind.equals("WORKED", ignoreCase = true)) {
                "Marked: WORKED ✓ (saved to report!)"
            } else {
                "Marked: MELTED 1ms ✗ (saved to report!)"
            }
            SimStateBus.setCloudSendStatus(label)
            mainHandler.post {
                Toast.makeText(applicationContext, label, Toast.LENGTH_SHORT).show()
            }
        }
    }

    private fun applyConfig(config: ImpairmentConfig) {
        if (config.enabled) {
            SimStateBus.updateArmedConfig(config)
        }
        if (!running.get()) return
        fastCmdExecutor.execute {
            sendConfigToEngine(config)
        }
    }

    private fun toggleArmedPreset() {
        val current = SimStateBus.stats.value
        if (current.impairmentActive) {
            applyConfig(ImpairmentConfig.normal())
        } else {
            val armed = prefs.getActiveConfigForSelectedPreset()
            applyConfig(armed.copy(enabled = true))
        }
    }

    private fun sendConfigToEngine(config: ImpairmentConfig) {
        val payload = JSONObject().apply {
            put("cmd", "set_config")
            put("config", config.toJson())
        }.toString()

        synchronized(controlWriteLock) {
            runCatching {
                controlWriter?.apply {
                    write(payload)
                    newLine()
                    flush()
                }
            }.onFailure {
                Log.w(TAG, "Failed writing config to engine", it)
            }
        }
    }

    private fun refreshOverlay() {
        val shouldShow = running.get() && prefs.isOverlayEnabled() && Settings.canDrawOverlays(this)
        if (shouldShow) {
            overlayManager?.show(prefs.getOverlayStyle(), SimStateBus.stats.value)
        } else {
            overlayManager?.hide()
        }
    }

    private fun stopVpnEngine() {
        val sockToClose: LocalSocket?
        val serverToClose: LocalServerSocket?
        val procToDestroy: java.lang.Process?
        val pfdToClose: ParcelFileDescriptor?
        synchronized(lifecycleLock) {
            running.set(false)
            startGen.incrementAndGet()
            sockToClose = controlSocket
            controlSocket = null
            serverToClose = protectServer
            protectServer = null
            procToDestroy = engineProcess
            engineProcess = null
            pfdToClose = tunPfd
            tunPfd = null
        }

        overlayManager?.hide()
        sessionRecorder.resetTrackingAnchor()
        val finalRecs = sessionRecorder.snapshot()
        val finalTimeline = sessionRecorder.timelineSnapshot()
        val finalForensics = sessionRecorder.forensicSnapshot()
        prefs.saveSessionRecords(finalRecs)
        prefs.saveSessionTimeline(finalTimeline)
        prefs.saveForensicLog(finalForensics)
        SimStateBus.updateSessionRecords(finalRecs, finalTimeline, finalForensics)

        // Optional Auto-Send when stopping engine after a match (skip if lobby Auto-Send JUST uploaded <60s ago!).
        val stopNowMs = System.currentTimeMillis()
        if (finalRecs.isNotEmpty() && prefs.isAutoSendOnMatchEnd() && (stopNowMs - lastAutoSendAtMs >= 60_000L)) {
            val token = prefs.getAiUploadToken()
            if (token.isNotBlank()) {
                lastAutoSendAtMs = stopNowMs
                val reportText = QaSessionRecorder.formatShareableReport(
                    records = finalRecs,
                    packLabel = activePackLabel(),
                    timeline = finalTimeline,
                    forensics = finalForensics
                )
                Thread {
                    val res = com.fieldnetsim.app.update.CloudReportUploader.uploadReportToGitHub(reportText, token)
                    SimStateBus.setCloudSendStatus(res.message)
                    mainHandler.post {
                        Toast.makeText(applicationContext, res.message, Toast.LENGTH_SHORT).show()
                    }
                }.start()
            }
        }

        synchronized(controlWriteLock) {
            runCatching {
                controlWriter?.apply {
                    write("{\"cmd\":\"stop\"}")
                    newLine()
                    flush()
                }
            }
            runCatching { controlWriter?.close() }
            controlWriter = null
        }
        runCatching { sockToClose?.close() }

        controlReadJob?.cancel()
        protectJob?.cancel()
        stderrJob?.cancel()
        diagProbeJob?.cancel()

        runCatching { serverToClose?.close() }
        runCatching { procToDestroy?.destroy() }
        runCatching { pfdToClose?.close() }

        activeTunSockPath?.let { runCatching { File(it).delete() } }
        activeCtrlSockPath?.let { runCatching { File(it).delete() } }
        activeTunSockPath = null
        activeCtrlSockPath = null

        SimStateBus.updateStats(
            EngineStats(
                vpnRunning = false,
                statusMessage = "Engine stopped — normal device network"
            )
        )

        stopForeground(STOP_FOREGROUND_REMOVE)
        stopSelf()
    }

    private fun buildFormattedReport(): Pair<Int, String> {
        val recs = sessionRecorder.snapshot().ifEmpty { prefs.getSessionRecords() }
        val tl = sessionRecorder.timelineSnapshot().ifEmpty { prefs.getSessionTimeline() }
        val fl = sessionRecorder.forensicSnapshot().ifEmpty { prefs.getForensicLog() }
        prefs.saveSessionRecords(recs)
        prefs.saveSessionTimeline(tl)
        prefs.saveForensicLog(fl)
        val packLabel = activePackLabel()
        val report = QaSessionRecorder.formatShareableReport(
            records = recs,
            packLabel = packLabel,
            timeline = tl,
            forensics = fl
        )
        return recs.size to report
    }

    private fun copySessionReportToClipboard() {
        val (count, report) = buildFormattedReport()
        mainHandler.post {
            runCatching {
                val cm = getSystemService(Context.CLIPBOARD_SERVICE) as ClipboardManager
                cm.setPrimaryClip(ClipData.newPlainText("GameNet QA Report", report))
                Toast.makeText(
                    applicationContext,
                    if (count == 0) "No tests recorded yet — run a preset first"
                    else "QA Report copied ($count presets) — paste in AI chat!",
                    Toast.LENGTH_SHORT
                ).show()
            }
        }
    }

    private fun sendSessionReportToAi(silentIfEmpty: Boolean) {
        val (count, report) = buildFormattedReport()
        if (count == 0) {
            if (!silentIfEmpty) {
                mainHandler.post {
                    Toast.makeText(applicationContext, "No tests recorded yet — run a preset first", Toast.LENGTH_SHORT).show()
                }
            }
            return
        }

        // Always copy to clipboard as instant backup too!
        mainHandler.post {
            runCatching {
                val cm = getSystemService(Context.CLIPBOARD_SERVICE) as ClipboardManager
                cm.setPrimaryClip(ClipData.newPlainText("GameNet QA Report", report))
            }
        }

        val token = prefs.getAiUploadToken()
        if (token.isBlank()) {
            val msg = "Copied report ($count presets) ✓ — add GitHub token in app for 1-tap Send to AI"
            SimStateBus.setCloudSendStatus(msg)
            mainHandler.post {
                Toast.makeText(applicationContext, msg, Toast.LENGTH_LONG).show()
            }
            return
        }

        SimStateBus.setCloudSendStatus("Sending report to AI...")
        scope.launch {
            val res = com.fieldnetsim.app.update.CloudReportUploader.uploadReportToGitHub(report, token)
            SimStateBus.setCloudSendStatus(res.message)
            mainHandler.post {
                Toast.makeText(applicationContext, res.message, Toast.LENGTH_LONG).show()
            }
        }
    }

    private fun ensureNotificationChannel() {
        val nm = getSystemService(NotificationManager::class.java) ?: return
        val channel = NotificationChannel(
            CHANNEL_ID,
            "GameNet QA Engine",
            NotificationManager.IMPORTANCE_LOW
        ).apply {
            description = "Keeps the local game network QA simulator and floating button active"
            setShowBadge(false)
        }
        nm.createNotificationChannel(channel)
    }

    private fun startForegroundCompat(notification: Notification) {
        if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.UPSIDE_DOWN_CAKE) {
            startForeground(
                NOTIFICATION_ID,
                notification,
                ServiceInfo.FOREGROUND_SERVICE_TYPE_SPECIAL_USE
            )
        } else {
            startForeground(NOTIFICATION_ID, notification)
        }
    }

    private fun updateNotification(stats: EngineStats) {
        val nm = getSystemService(NotificationManager::class.java) ?: return
        nm.notify(NOTIFICATION_ID, buildNotification(stats))
    }

    private fun buildNotification(stats: EngineStats): Notification {
        val hasDirectToken = prefs.getAiUploadToken().isNotBlank()
        val openIntent = PendingIntent.getActivity(
            this,
            1,
            Intent(this, MainActivity::class.java),
            PendingIntent.FLAG_IMMUTABLE or PendingIntent.FLAG_UPDATE_CURRENT
        )
        val restoreIntent = PendingIntent.getService(
            this,
            2,
            Intent(this, FieldNetVpnService::class.java).setAction(ACTION_RESTORE_NORMAL),
            PendingIntent.FLAG_IMMUTABLE or PendingIntent.FLAG_UPDATE_CURRENT
        )
        val reportActionIntent = PendingIntent.getService(
            this,
            if (hasDirectToken) 5 else 4,
            Intent(this, FieldNetVpnService::class.java).setAction(
                if (hasDirectToken) ACTION_SEND_REPORT else ACTION_COPY_REPORT
            ),
            PendingIntent.FLAG_IMMUTABLE or PendingIntent.FLAG_UPDATE_CURRENT
        )
        val stopIntent = PendingIntent.getService(
            this,
            3,
            Intent(this, FieldNetVpnService::class.java).setAction(ACTION_STOP),
            PendingIntent.FLAG_IMMUTABLE or PendingIntent.FLAG_UPDATE_CURRENT
        )

        val title = if (stats.impairmentActive) {
            "GAME QA: ${stats.presetName}"
        } else {
            "GameNet QA — Normal (Fast UDP)"
        }
        val reportLabel = if (hasDirectToken) "Send to AI" else "Copy Report"
        val text = if (hasDirectToken) {
            "Recording 10s forensics + thermal/RAM/ping. Auto-Send ON + tap Send to AI anytime."
        } else {
            "Recording 10s forensics + thermal/RAM/ping. Add GitHub token in app for Auto-Send."
        }

        return NotificationCompat.Builder(this, CHANNEL_ID)
            .setSmallIcon(android.R.drawable.stat_sys_warning)
            .setContentTitle(title)
            .setContentText(text)
            .setOngoing(true)
            .setContentIntent(openIntent)
            .addAction(0, "Normal", restoreIntent)
            .addAction(0, reportLabel, reportActionIntent)
            .addAction(0, "Stop", stopIntent)
            .build()
    }

    companion object {
        private const val TAG = "GameNetQaVpn"
        private const val CHANNEL_ID = "gamenetqa_engine"
        private const val NOTIFICATION_ID = 4202

        const val ACTION_START = "com.gamenetqa.app.action.START"
        const val ACTION_STOP = "com.gamenetqa.app.action.STOP"
        const val ACTION_APPLY_CONFIG = "com.gamenetqa.app.action.APPLY_CONFIG"
        const val ACTION_RESTORE_NORMAL = "com.gamenetqa.app.action.RESTORE_NORMAL"
        const val ACTION_TOGGLE_ARMED = "com.gamenetqa.app.action.TOGGLE_ARMED"
        const val ACTION_UPDATE_OVERLAY = "com.gamenetqa.app.action.UPDATE_OVERLAY"
        const val ACTION_COPY_REPORT = "com.gamenetqa.app.action.COPY_REPORT"
        const val ACTION_SEND_REPORT = "com.gamenetqa.app.action.SEND_REPORT"
        const val ACTION_MARK_EVENT = "com.gamenetqa.app.action.MARK_EVENT"
        const val ACTION_CLEAR_REPORT = "com.gamenetqa.app.action.CLEAR_REPORT"
        const val EXTRA_CONFIG_JSON = "extra_config_json"
        const val EXTRA_MARK_KIND = "extra_mark_kind"

        fun sendStart(context: Context) {
            val intent = Intent(context, FieldNetVpnService::class.java).setAction(ACTION_START)
            context.startForegroundService(intent)
        }

        fun sendStop(context: Context) {
            val intent = Intent(context, FieldNetVpnService::class.java).setAction(ACTION_STOP)
            context.startService(intent)
        }

        fun sendApplyConfig(context: Context, config: ImpairmentConfig) {
            val intent = Intent(context, FieldNetVpnService::class.java).apply {
                action = ACTION_APPLY_CONFIG
                putExtra(EXTRA_CONFIG_JSON, config.toJson().toString())
            }
            context.startService(intent)
        }

        fun sendRestoreNormal(context: Context) {
            val intent = Intent(context, FieldNetVpnService::class.java).setAction(ACTION_RESTORE_NORMAL)
            context.startService(intent)
        }

        fun sendUpdateOverlay(context: Context) {
            val intent = Intent(context, FieldNetVpnService::class.java).setAction(ACTION_UPDATE_OVERLAY)
            context.startService(intent)
        }

        fun sendClearReport(context: Context) {
            val intent = Intent(context, FieldNetVpnService::class.java).setAction(ACTION_CLEAR_REPORT)
            context.startService(intent)
        }

        fun sendReportToAi(context: Context) {
            val intent = Intent(context, FieldNetVpnService::class.java).setAction(ACTION_SEND_REPORT)
            context.startService(intent)
        }

        fun sendMarkEvent(context: Context, kind: String) {
            val intent = Intent(context, FieldNetVpnService::class.java).apply {
                action = ACTION_MARK_EVENT
                putExtra(EXTRA_MARK_KIND, kind)
            }
            context.startService(intent)
        }
    }
}
