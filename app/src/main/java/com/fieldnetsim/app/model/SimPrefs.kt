package com.fieldnetsim.app.model

import android.content.Context
import com.fieldnetsim.app.BuildConfig
import org.json.JSONObject

class SimPrefs(context: Context) {
    private val prefs = context.getSharedPreferences("gamenetqa_prefs", Context.MODE_PRIVATE)

    fun getSelectedPresetId(): String =
        prefs.getString(KEY_PRESET_ID, "all_traffic_195") ?: "all_traffic_195"

    fun setSelectedPresetId(id: String) {
        prefs.edit().putString(KEY_PRESET_ID, id).apply()
    }

    fun getCustomConfig(): ImpairmentConfig {
        val raw = prefs.getString(KEY_CUSTOM_CONFIG, null) ?: return defaultCustomConfig()
        return runCatching {
            ImpairmentConfig.fromJson(JSONObject(raw))
        }.getOrElse { defaultCustomConfig() }
    }

    fun saveCustomConfig(config: ImpairmentConfig) {
        prefs.edit().putString(KEY_CUSTOM_CONFIG, config.toJson().toString()).apply()
    }

    fun getCloudProfilePack(): AiProfilePack? {
        val raw = prefs.getString(KEY_CLOUD_PACK_JSON, null) ?: return null
        val savedVer = prefs.getInt(KEY_CLOUD_PACK_VERSION_CODE, 0)
        if (savedVer < BuildConfig.VERSION_CODE) {
            // Auto-clear stale cloud packs pulled on an older APK so upgrading activates the new built-in pack immediately!
            clearCloudProfilePack()
            return null
        }
        return runCatching { AiProfilePack.fromJson(raw) }.getOrNull()
    }

    fun saveCloudProfilePack(pack: AiProfilePack) {
        prefs.edit()
            .putString(KEY_CLOUD_PACK_JSON, pack.toJson().toString())
            .putInt(KEY_CLOUD_PACK_VERSION_CODE, BuildConfig.VERSION_CODE)
            .apply()
    }

    fun clearCloudProfilePack() {
        prefs.edit()
            .remove(KEY_CLOUD_PACK_JSON)
            .remove(KEY_CLOUD_PACK_VERSION_CODE)
            .apply()
    }

    fun getOverlayStyle(): OverlayStyle =
        OverlayStyle.fromId(prefs.getString(KEY_OVERLAY_STYLE, OverlayStyle.FIELD_PILL.id))

    fun setOverlayStyle(style: OverlayStyle) {
        prefs.edit().putString(KEY_OVERLAY_STYLE, style.id).apply()
    }

    fun isOverlayEnabled(): Boolean = prefs.getBoolean(KEY_OVERLAY_ENABLED, true)

    fun setOverlayEnabled(enabled: Boolean) {
        prefs.edit().putBoolean(KEY_OVERLAY_ENABLED, enabled).apply()
    }

    fun isOverlayLocked(): Boolean = prefs.getBoolean(KEY_OVERLAY_LOCKED, false)

    fun setOverlayLocked(locked: Boolean) {
        prefs.edit().putBoolean(KEY_OVERLAY_LOCKED, locked).apply()
    }

    fun getOverlayX(defaultX: Int): Int = prefs.getInt(KEY_OVERLAY_X, defaultX)
    fun getOverlayY(defaultY: Int): Int = prefs.getInt(KEY_OVERLAY_Y, defaultY)

    fun saveOverlayPosition(x: Int, y: Int) {
        prefs.edit().putInt(KEY_OVERLAY_X, x).putInt(KEY_OVERLAY_Y, y).apply()
    }

    fun getOverlayAlpha(): Float = prefs.getFloat(KEY_OVERLAY_ALPHA, 0.90f).coerceIn(0.25f, 1.0f)

    fun setOverlayAlpha(alpha: Float) {
        prefs.edit().putFloat(KEY_OVERLAY_ALPHA, alpha.coerceIn(0.25f, 1.0f)).apply()
    }

    fun getOverlayScale(): Float = prefs.getFloat(KEY_OVERLAY_SCALE, 1.0f).coerceIn(0.85f, 1.35f)

    fun setOverlayScale(scale: Float) {
        prefs.edit().putFloat(KEY_OVERLAY_SCALE, scale.coerceIn(0.85f, 1.35f)).apply()
    }

    fun isComboClickThroughEnabled(): Boolean = prefs.getBoolean(KEY_COMBO_ENABLED, false)

    fun setComboClickThroughEnabled(enabled: Boolean) {
        prefs.edit().putBoolean(KEY_COMBO_ENABLED, enabled).apply()
    }

    fun isComboBehindFirst(): Boolean = prefs.getBoolean(KEY_COMBO_BEHIND_FIRST, true)

    fun setComboBehindFirst(behindFirst: Boolean) {
        prefs.edit().putBoolean(KEY_COMBO_BEHIND_FIRST, behindFirst).apply()
    }

    fun getComboDelayMs(): Long = prefs.getLong(KEY_COMBO_DELAY_MS, 10L).coerceIn(0L, 500L)

    fun setComboDelayMs(delayMs: Long) {
        prefs.edit().putLong(KEY_COMBO_DELAY_MS, delayMs.coerceIn(0L, 500L)).apply()
    }

    fun isHoldToTrigger(): Boolean = prefs.getBoolean(KEY_HOLD_TO_TRIGGER, false)

    fun setHoldToTrigger(enabled: Boolean) {
        prefs.edit().putBoolean(KEY_HOLD_TO_TRIGGER, enabled).apply()
    }

    fun getTargetPackages(): Set<String> =
        prefs.getStringSet(KEY_TARGET_PACKAGES, emptySet())?.toSet() ?: emptySet()

    fun setTargetPackages(packages: Set<String>) {
        prefs.edit().putStringSet(KEY_TARGET_PACKAGES, packages.toSet()).apply()
    }

    fun getSessionRecords(): List<PresetTelemetryRecord> =
        QaSessionRecorder.decodeRecords(prefs.getString(KEY_SESSION_RECORDS_JSON, null))

    fun saveSessionRecords(records: List<PresetTelemetryRecord>) {
        prefs.edit().putString(KEY_SESSION_RECORDS_JSON, QaSessionRecorder.encodeRecords(records)).apply()
    }

    fun getSessionTimeline(): List<SwitchTimelineEvent> =
        QaSessionRecorder.decodeTimeline(prefs.getString(KEY_SESSION_TIMELINE_JSON, null))

    fun saveSessionTimeline(events: List<SwitchTimelineEvent>) {
        prefs.edit().putString(KEY_SESSION_TIMELINE_JSON, QaSessionRecorder.encodeTimeline(events)).apply()
    }

    fun getForensicLog(): List<ForensicEntry> =
        QaSessionRecorder.decodeForensics(prefs.getString(KEY_FORENSIC_LOG_JSON, null))

    fun saveForensicLog(entries: List<ForensicEntry>) {
        prefs.edit().putString(KEY_FORENSIC_LOG_JSON, QaSessionRecorder.encodeForensics(entries)).apply()
    }

    fun clearSessionRecords() {
        prefs.edit()
            .remove(KEY_SESSION_RECORDS_JSON)
            .remove(KEY_SESSION_TIMELINE_JSON)
            .remove(KEY_FORENSIC_LOG_JSON)
            .apply()
    }

    fun getAiUploadToken(): String = prefs.getString(KEY_AI_UPLOAD_TOKEN, "") ?: ""

    fun setAiUploadToken(token: String) {
        val cleaned = token.trim()
        val edit = prefs.edit().putString(KEY_AI_UPLOAD_TOKEN, cleaned)
        if (cleaned.isNotEmpty()) {
            edit.putBoolean(KEY_AUTO_SEND_MATCH_END, true)
        }
        edit.apply()
    }

    fun isAutoSendOnMatchEnd(): Boolean = prefs.getBoolean(KEY_AUTO_SEND_MATCH_END, true)

    fun setAutoSendOnMatchEnd(enabled: Boolean) {
        prefs.edit().putBoolean(KEY_AUTO_SEND_MATCH_END, enabled).apply()
    }

    fun getActiveConfigForSelectedPreset(): ImpairmentConfig {
        val id = getSelectedPresetId()
        if (id == "custom") {
            return getCustomConfig().copy(enabled = true, presetId = "custom", presetName = "Custom Lab")
        }
        return SimPresets.byId(id)?.config ?: SimPresets.ALL.first().config
    }

    companion object {
        private const val KEY_PRESET_ID = "selected_preset_id"
        private const val KEY_CUSTOM_CONFIG = "custom_config_json"
        private const val KEY_CLOUD_PACK_JSON = "cloud_ai_pack_json"
        private const val KEY_CLOUD_PACK_VERSION_CODE = "cloud_ai_pack_version_code"
        private const val KEY_SESSION_RECORDS_JSON = "qa_session_records_json"
        private const val KEY_SESSION_TIMELINE_JSON = "qa_session_timeline_json"
        private const val KEY_FORENSIC_LOG_JSON = "qa_forensic_log_json"
        private const val KEY_AI_UPLOAD_TOKEN = "ai_direct_upload_token"
        private const val KEY_AUTO_SEND_MATCH_END = "ai_auto_send_match_end"
        private const val KEY_OVERLAY_STYLE = "overlay_style"
        private const val KEY_OVERLAY_ENABLED = "overlay_enabled"
        private const val KEY_OVERLAY_LOCKED = "overlay_locked"
        private const val KEY_OVERLAY_X = "overlay_x"
        private const val KEY_OVERLAY_Y = "overlay_y"
        private const val KEY_OVERLAY_ALPHA = "overlay_alpha"
        private const val KEY_OVERLAY_SCALE = "overlay_scale"
        private const val KEY_COMBO_ENABLED = "combo_click_through_enabled"
        private const val KEY_COMBO_BEHIND_FIRST = "combo_behind_first"
        private const val KEY_COMBO_DELAY_MS = "combo_delay_ms"
        private const val KEY_HOLD_TO_TRIGGER = "hold_to_trigger_mode"
        private const val KEY_TARGET_PACKAGES = "target_packages"

        fun defaultCustomConfig(): ImpairmentConfig = ImpairmentConfig(
            enabled = true,
            blackout = false,
            bufferStall = false,
            udpOnly = true,
            latencyMs = 85,
            jitterMs = 65,
            lossPercent = 6.0,
            burstCorrelation = 45.0,
            downBandwidthKbps = 0,
            upBandwidthKbps = 0,
            direction = TrafficDirection.UPLOAD,
            preserveOrder = true,
            autoRecoverMs = 0L,
            presetId = "custom",
            presetName = "Custom Lab"
        )
    }
}
