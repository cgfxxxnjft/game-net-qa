package com.fieldnetsim.app.model

import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.asStateFlow

/**
 * Shared in-process reactive state bus between FieldNetVpnService, FloatingOverlayManager, and Compose UI.
 */
object SimStateBus {
    private val _stats = MutableStateFlow(EngineStats())
    val stats: StateFlow<EngineStats> = _stats.asStateFlow()

    private val _armedConfig = MutableStateFlow(SimPresets.ALL[1].config)
    val armedConfig: StateFlow<ImpairmentConfig> = _armedConfig.asStateFlow()

    private val _overlayVisible = MutableStateFlow(false)
    val overlayVisible: StateFlow<Boolean> = _overlayVisible.asStateFlow()

    private val _lastError = MutableStateFlow<String?>(null)
    val lastError: StateFlow<String?> = _lastError.asStateFlow()

    private val _overlayPrefsRevision = MutableStateFlow(0L)
    val overlayPrefsRevision: StateFlow<Long> = _overlayPrefsRevision.asStateFlow()

    private val _sessionRecords = MutableStateFlow<List<PresetTelemetryRecord>>(emptyList())
    val sessionRecords: StateFlow<List<PresetTelemetryRecord>> = _sessionRecords.asStateFlow()

    private val _sessionTimeline = MutableStateFlow<List<SwitchTimelineEvent>>(emptyList())
    val sessionTimeline: StateFlow<List<SwitchTimelineEvent>> = _sessionTimeline.asStateFlow()

    private val _cloudSendStatus = MutableStateFlow<String?>(null)
    val cloudSendStatus: StateFlow<String?> = _cloudSendStatus.asStateFlow()

    fun updateStats(newStats: EngineStats) {
        _stats.value = newStats
    }

    fun updateArmedConfig(config: ImpairmentConfig) {
        _armedConfig.value = config
    }

    fun updateOverlayVisible(visible: Boolean) {
        _overlayVisible.value = visible
    }

    fun setError(message: String?) {
        _lastError.value = message
    }

    fun bumpOverlayPrefsRevision() {
        _overlayPrefsRevision.value = _overlayPrefsRevision.value + 1L
    }

    fun updateSessionRecords(records: List<PresetTelemetryRecord>, timeline: List<SwitchTimelineEvent>? = null) {
        _sessionRecords.value = records
        if (timeline != null) {
            _sessionTimeline.value = timeline
        }
    }

    fun setCloudSendStatus(status: String?) {
        _cloudSendStatus.value = status
    }
}
