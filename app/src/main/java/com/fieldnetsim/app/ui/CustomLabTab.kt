package com.fieldnetsim.app.ui

import androidx.compose.foundation.BorderStroke
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.ExperimentalLayoutApi
import androidx.compose.foundation.layout.FlowRow
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.foundation.text.KeyboardOptions
import androidx.compose.material3.Button
import androidx.compose.material3.ButtonDefaults
import androidx.compose.material3.Card
import androidx.compose.material3.CardDefaults
import androidx.compose.material3.FilterChip
import androidx.compose.material3.FilterChipDefaults
import androidx.compose.material3.OutlinedButton
import androidx.compose.material3.OutlinedTextField
import androidx.compose.material3.Slider
import androidx.compose.material3.SliderDefaults
import androidx.compose.material3.Switch
import androidx.compose.material3.SwitchDefaults
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.collectAsState
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.input.KeyboardType
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import com.fieldnetsim.app.model.TrafficDirection
import com.fieldnetsim.app.model.formatMs
import com.fieldnetsim.app.ui.theme.AccentAmber
import com.fieldnetsim.app.ui.theme.AccentBlue
import com.fieldnetsim.app.ui.theme.AccentGreen
import com.fieldnetsim.app.ui.theme.AccentPurple
import com.fieldnetsim.app.ui.theme.AccentRed
import com.fieldnetsim.app.ui.theme.BorderSubtle
import com.fieldnetsim.app.ui.theme.CardDark
import com.fieldnetsim.app.ui.theme.CardElevated
import com.fieldnetsim.app.ui.theme.TextMuted
import com.fieldnetsim.app.ui.theme.TextPrimary
import kotlin.math.roundToInt

@OptIn(ExperimentalLayoutApi::class)
@Composable
fun CustomLabTab(vm: MainViewModel) {
    val cfg by vm.customConfig.collectAsState()
    val stats by vm.stats.collectAsState()
    var customMsInput by remember(cfg.autoRecoverMs) {
        mutableStateOf(if (cfg.autoRecoverMs > 0) cfg.autoRecoverMs.toString() else "")
    }
    var pasteJsonInput by remember { mutableStateOf("") }
    var importFeedback by remember { mutableStateOf<String?>(null) }

    val quickTimers = listOf(0L, 250L, 450L, 750L, 1000L, 1500L, 3000L, 5000L)
    val isStallMode = cfg.blackout || cfg.bufferStall

    LazyColumn(
        modifier = Modifier
            .fillMaxSize()
            .padding(horizontal = 16.dp),
        verticalArrangement = Arrangement.spacedBy(12.dp)
    ) {
        item {
            Spacer(Modifier.height(4.dp))
            Text(
                text = "Custom Game QA Lab",
                color = TextPrimary,
                fontSize = 22.sp,
                fontWeight = FontWeight.Bold
            )
            Text(
                text = "Build any test manually, or paste an AI setting code below to import it in 1 tap.",
                color = TextMuted,
                fontSize = 13.sp
            )
        }

        // 0. Quick Paste & Import AI Setting Box
        item {
            Card(
                modifier = Modifier.fillMaxWidth(),
                shape = RoundedCornerShape(16.dp),
                colors = CardDefaults.cardColors(containerColor = CardDark),
                border = BorderStroke(1.dp, AccentPurple.copy(alpha = 0.55f))
            ) {
                Column(modifier = Modifier.padding(14.dp)) {
                    Text(
                        text = "Paste & Import AI Setting",
                        color = AccentPurple,
                        fontSize = 15.sp,
                        fontWeight = FontWeight.Bold
                    )
                    Text(
                        text = "Copy any JSON test setting from AI chat, paste here, and tap Import.",
                        color = TextMuted,
                        fontSize = 12.sp
                    )
                    Spacer(Modifier.height(8.dp))
                    OutlinedTextField(
                        value = pasteJsonInput,
                        onValueChange = { pasteJsonInput = it },
                        label = { Text("Paste AI JSON setting here", fontSize = 12.sp) },
                        maxLines = 3,
                        modifier = Modifier.fillMaxWidth()
                    )
                    if (!importFeedback.isNullOrBlank()) {
                        Spacer(Modifier.height(6.dp))
                        Text(
                            text = importFeedback!!,
                            color = if (importFeedback!!.startsWith("Imported:")) AccentGreen else AccentRed,
                            fontSize = 12.sp,
                            fontWeight = FontWeight.SemiBold
                        )
                    }
                    Spacer(Modifier.height(8.dp))
                    Row(
                        modifier = Modifier.fillMaxWidth(),
                        horizontalArrangement = Arrangement.spacedBy(8.dp)
                    ) {
                        OutlinedButton(
                            onClick = {
                                val res = vm.importCustomConfigJson(pasteJsonInput, triggerImmediately = false)
                                importFeedback = res.fold(
                                    onSuccess = { pasteJsonInput = ""; "$it ✓ (Armed on Pill)" },
                                    onFailure = { "Error: ${it.message ?: "Invalid JSON"}" }
                                )
                            },
                            modifier = Modifier.weight(1f),
                            shape = RoundedCornerShape(10.dp),
                            border = BorderStroke(1.dp, AccentPurple)
                        ) {
                            Text("Import & Arm", color = AccentPurple, fontWeight = FontWeight.Bold, fontSize = 12.sp)
                        }
                        Button(
                            onClick = {
                                val res = vm.importCustomConfigJson(pasteJsonInput, triggerImmediately = true)
                                importFeedback = res.fold(
                                    onSuccess = { pasteJsonInput = ""; "$it ✓ (Live Now)" },
                                    onFailure = { "Error: ${it.message ?: "Invalid JSON"}" }
                                )
                            },
                            enabled = stats.vpnRunning,
                            modifier = Modifier.weight(1f),
                            shape = RoundedCornerShape(10.dp),
                            colors = ButtonDefaults.buttonColors(
                                containerColor = AccentPurple,
                                contentColor = Color.White
                            )
                        ) {
                            Text("Import & Run", fontWeight = FontWeight.Bold, fontSize = 12.sp)
                        }
                    }
                }
            }
        }

        // 1. Test Mode Picker: Shaper vs Hold & Dump vs Silent Drop
        item {
            Card(
                modifier = Modifier.fillMaxWidth(),
                shape = RoundedCornerShape(16.dp),
                colors = CardDefaults.cardColors(
                    containerColor = when {
                        cfg.bufferStall -> AccentAmber.copy(alpha = 0.14f)
                        cfg.blackout -> AccentRed.copy(alpha = 0.14f)
                        else -> CardDark
                    }
                ),
                border = BorderStroke(
                    1.dp,
                    when {
                        cfg.bufferStall -> AccentAmber
                        cfg.blackout -> AccentRed
                        else -> BorderSubtle
                    }
                )
            ) {
                Column(modifier = Modifier.padding(14.dp)) {
                    Text(
                        text = "Test Style",
                        color = TextPrimary,
                        fontSize = 15.sp,
                        fontWeight = FontWeight.Bold
                    )
                    Text(
                        text = when {
                            cfg.bufferStall -> "Hold & Dump: Freezes data for a split second, then dumps all held packets in one clump (like bad Wi-Fi / 5G)."
                            cfg.blackout -> "Silent Drop: Deletes 100% of data during the stall while Wi-Fi / 5G stays connected."
                            else -> "Normal Shaper: Uses your exact delay, wobble, loss, and upload speed limits below."
                        },
                        color = TextMuted,
                        fontSize = 12.sp,
                        lineHeight = 16.sp
                    )
                    Spacer(Modifier.height(8.dp))
                    Row(
                        modifier = Modifier.fillMaxWidth(),
                        horizontalArrangement = Arrangement.spacedBy(6.dp)
                    ) {
                        FilterChip(
                            selected = !cfg.blackout && !cfg.bufferStall,
                            onClick = { vm.updateCustomConfig(cfg.copy(blackout = false, bufferStall = false)) },
                            label = { Text("Shaper", fontSize = 11.sp) },
                            modifier = Modifier.weight(1f)
                        )
                        FilterChip(
                            selected = cfg.bufferStall,
                            onClick = { vm.updateCustomConfig(cfg.copy(bufferStall = true, blackout = false)) },
                            label = { Text("Hold & Dump", fontSize = 11.sp, fontWeight = FontWeight.Bold) },
                            modifier = Modifier.weight(1f),
                            colors = FilterChipDefaults.filterChipColors(
                                selectedContainerColor = AccentAmber.copy(alpha = 0.25f),
                                selectedLabelColor = AccentAmber
                            )
                        )
                        FilterChip(
                            selected = cfg.blackout && !cfg.bufferStall,
                            onClick = { vm.updateCustomConfig(cfg.copy(blackout = true, bufferStall = false)) },
                            label = { Text("Silent Drop", fontSize = 11.sp, fontWeight = FontWeight.Bold) },
                            modifier = Modifier.weight(1f),
                            colors = FilterChipDefaults.filterChipColors(
                                selectedContainerColor = AccentRed.copy(alpha = 0.25f),
                                selectedLabelColor = AccentRed
                            )
                        )
                    }
                }
            }
        }

        // 2. Game Traffic Only (UDP Filter) Switch
        item {
            Card(
                modifier = Modifier.fillMaxWidth(),
                shape = RoundedCornerShape(16.dp),
                colors = CardDefaults.cardColors(
                    containerColor = if (cfg.udpOnly) AccentGreen.copy(alpha = 0.12f) else CardDark
                ),
                border = BorderStroke(1.dp, if (cfg.udpOnly) AccentGreen.copy(alpha = 0.6f) else BorderSubtle)
            ) {
                Row(
                    modifier = Modifier
                        .fillMaxWidth()
                        .padding(14.dp),
                    horizontalArrangement = Arrangement.SpaceBetween,
                    verticalAlignment = Alignment.CenterVertically
                ) {
                    Column(modifier = Modifier.weight(1f)) {
                        Text(
                            text = "Game Traffic Only (UDP Filter)",
                            color = if (cfg.udpOnly) AccentGreen else TextPrimary,
                            fontSize = 15.sp,
                            fontWeight = FontWeight.Bold
                        )
                        Text(
                            text = "ON = Only tests live movement & combat packets (UDP). Keeps login & match heartbeat (TCP) clean so Team B stays in the match.",
                            color = TextMuted,
                            fontSize = 12.sp,
                            lineHeight = 16.sp
                        )
                    }
                    Switch(
                        checked = cfg.udpOnly,
                        onCheckedChange = { vm.updateCustomConfig(cfg.copy(udpOnly = it)) },
                        colors = SwitchDefaults.colors(checkedTrackColor = AccentGreen)
                    )
                }
            }
        }

        // 3. Auto-Repeating Mini-Freeze Loop (Hands-Free Pulse!)
        item {
            val loopOn = cfg.pulseOnMs > 0 && cfg.pulseOffMs > 0
            Card(
                modifier = Modifier.fillMaxWidth(),
                shape = RoundedCornerShape(16.dp),
                colors = CardDefaults.cardColors(containerColor = CardDark),
                border = BorderStroke(1.dp, if (loopOn) AccentAmber.copy(alpha = 0.6f) else BorderSubtle)
            ) {
                Column(modifier = Modifier.padding(14.dp)) {
                    Row(
                        modifier = Modifier.fillMaxWidth(),
                        horizontalArrangement = Arrangement.SpaceBetween,
                        verticalAlignment = Alignment.CenterVertically
                    ) {
                        Text(
                            text = "Auto-Repeating Hitch Loop",
                            color = AccentAmber,
                            fontSize = 15.sp,
                            fontWeight = FontWeight.Bold
                        )
                        Text(
                            text = if (loopOn) "${cfg.pulseOnMs}ms ON / ${cfg.pulseOffMs}ms OFF" else "OFF (Steady)",
                            color = TextPrimary,
                            fontSize = 12.sp,
                            fontWeight = FontWeight.ExtraBold
                        )
                    }
                    Text(
                        text = "Turns the bad signal ON and OFF automatically during a 1v1 fight so you don't have to keep tapping.",
                        color = TextMuted,
                        fontSize = 12.sp
                    )
                    Spacer(Modifier.height(8.dp))

                    FlowRow(
                        horizontalArrangement = Arrangement.spacedBy(6.dp),
                        verticalArrangement = Arrangement.spacedBy(4.dp)
                    ) {
                        listOf(
                            Triple("OFF (Steady)", 0L, 0L),
                            Triple("180ms / 450ms", 180L, 450L),
                            Triple("220ms / 500ms", 220L, 500L),
                            Triple("300ms / 550ms", 300L, 550L),
                            Triple("450ms / 900ms", 450L, 900L)
                        ).forEach { (label, onMs, offMs) ->
                            val selected = cfg.pulseOnMs == onMs && cfg.pulseOffMs == offMs
                            FilterChip(
                                selected = selected,
                                onClick = { vm.updateCustomConfig(cfg.copy(pulseOnMs = onMs, pulseOffMs = offMs)) },
                                label = { Text(label, fontSize = 11.sp) },
                                colors = FilterChipDefaults.filterChipColors(
                                    selectedContainerColor = AccentAmber.copy(alpha = 0.25f),
                                    selectedLabelColor = AccentAmber
                                )
                            )
                        }
                    }

                    if (loopOn) {
                        Spacer(Modifier.height(8.dp))
                        LabeledSlider(
                            title = "Hitch ON Time",
                            valueText = "${cfg.pulseOnMs} ms",
                            helper = "How long each mini-freeze lasts.",
                            value = cfg.pulseOnMs.toFloat(),
                            range = 100f..1500f,
                            accent = AccentAmber,
                            onChange = {
                                val snapped = (it / 25f).roundToInt() * 25L
                                vm.updateCustomConfig(cfg.copy(pulseOnMs = snapped.coerceAtLeast(100L)))
                            }
                        )
                        Spacer(Modifier.height(6.dp))
                        LabeledSlider(
                            title = "Normal Gap Time",
                            valueText = "${cfg.pulseOffMs} ms",
                            helper = "How long normal internet runs between hitches.",
                            value = cfg.pulseOffMs.toFloat(),
                            range = 250f..4000f,
                            accent = AccentGreen,
                            onChange = {
                                val snapped = (it / 50f).roundToInt() * 50L
                                vm.updateCustomConfig(cfg.copy(pulseOffMs = snapped.coerceAtLeast(250L)))
                            }
                        )
                    }
                }
            }
        }

        // 4. Auto-Recovery Timer (0 = Stays Running like a Template)
        item {
            Card(
                modifier = Modifier.fillMaxWidth(),
                shape = RoundedCornerShape(16.dp),
                colors = CardDefaults.cardColors(containerColor = CardDark),
                border = BorderStroke(1.dp, BorderSubtle)
            ) {
                Column(modifier = Modifier.padding(14.dp)) {
                    Row(
                        modifier = Modifier.fillMaxWidth(),
                        horizontalArrangement = Arrangement.SpaceBetween,
                        verticalAlignment = Alignment.CenterVertically
                    ) {
                        Text(
                            text = "Auto-Stop Timer (Optional)",
                            color = AccentBlue,
                            fontSize = 15.sp,
                            fontWeight = FontWeight.Bold
                        )
                        Text(
                            text = if (cfg.autoRecoverMs > 0) "${cfg.autoRecoverMs} ms" else "Stays ON (Manual)",
                            color = TextPrimary,
                            fontSize = 13.sp,
                            fontWeight = FontWeight.ExtraBold
                        )
                    }
                    Text(
                        text = "Leave on Stays ON so it keeps running until you tap stop (or release finger in Push-to-Hold). Or set exact ms for a 1-shot burst.",
                        color = TextMuted,
                        fontSize = 12.sp
                    )
                    Spacer(Modifier.height(8.dp))

                    FlowRow(
                        horizontalArrangement = Arrangement.spacedBy(6.dp),
                        verticalArrangement = Arrangement.spacedBy(4.dp)
                    ) {
                        quickTimers.forEach { ms ->
                            val selected = cfg.autoRecoverMs == ms
                            FilterChip(
                                selected = selected,
                                onClick = {
                                    customMsInput = if (ms > 0) ms.toString() else ""
                                    vm.updateCustomConfig(cfg.copy(autoRecoverMs = ms))
                                },
                                label = { Text(formatMs(ms), fontSize = 11.sp) },
                                colors = FilterChipDefaults.filterChipColors(
                                    selectedContainerColor = AccentBlue.copy(alpha = 0.25f),
                                    selectedLabelColor = AccentBlue
                                )
                            )
                        }
                    }

                    Spacer(Modifier.height(8.dp))
                    OutlinedTextField(
                        value = customMsInput,
                        onValueChange = { raw ->
                            val digits = raw.filter { it.isDigit() }.take(5)
                            customMsInput = digits
                            val parsed = digits.toLongOrNull()?.coerceIn(0L, 60000L) ?: 0L
                            vm.updateCustomConfig(cfg.copy(autoRecoverMs = parsed))
                        },
                        label = { Text("Exact custom ms (blank or 0 = Stays ON)", fontSize = 12.sp) },
                        singleLine = true,
                        keyboardOptions = KeyboardOptions(keyboardType = KeyboardType.Number),
                        modifier = Modifier.fillMaxWidth()
                    )
                }
            }
        }

        // 5. Traffic Direction & Independent Separate Up/Down Controls
        item {
            Card(
                modifier = Modifier.fillMaxWidth(),
                shape = RoundedCornerShape(16.dp),
                colors = CardDefaults.cardColors(containerColor = CardDark),
                border = BorderStroke(1.dp, BorderSubtle)
            ) {
                Column(modifier = Modifier.padding(14.dp)) {
                    Text(
                        text = "Traffic Direction",
                        color = TextPrimary,
                        fontSize = 15.sp,
                        fontWeight = FontWeight.Bold
                    )
                    Text(
                        text = "Upload Only is best for aim-assist testing: Team B's outgoing movement gets choppy while Team B still receives shots smoothly.",
                        color = TextMuted,
                        fontSize = 12.sp
                    )
                    Spacer(Modifier.height(8.dp))

                    if (!isStallMode) {
                        Row(
                            modifier = Modifier.fillMaxWidth(),
                            horizontalArrangement = Arrangement.SpaceBetween,
                            verticalAlignment = Alignment.CenterVertically
                        ) {
                            Column(modifier = Modifier.weight(1f)) {
                                Text(
                                    text = "Separate Upload & Download Sliders",
                                    color = AccentPurple,
                                    fontSize = 13.sp,
                                    fontWeight = FontWeight.Bold
                                )
                                Text(
                                    text = "Set Upload bad and Download clean (or different) at the same time.",
                                    color = TextMuted,
                                    fontSize = 11.sp
                                )
                            }
                            Switch(
                                checked = cfg.asymmetricMode,
                                onCheckedChange = { vm.updateCustomConfig(cfg.copy(asymmetricMode = it)) },
                                colors = SwitchDefaults.colors(checkedTrackColor = AccentPurple)
                            )
                        }
                        Spacer(Modifier.height(8.dp))
                    }

                    if (!cfg.asymmetricMode || isStallMode) {
                        Row(
                            modifier = Modifier.fillMaxWidth(),
                            horizontalArrangement = Arrangement.spacedBy(6.dp)
                        ) {
                            TrafficDirection.entries.forEach { dir ->
                                FilterChip(
                                    selected = cfg.direction == dir,
                                    onClick = { vm.updateCustomConfig(cfg.copy(direction = dir)) },
                                    label = { Text(dir.label, fontSize = 11.sp) },
                                    modifier = Modifier.weight(1f)
                                )
                            }
                        }
                    }
                }
            }
        }

        // 6. Latency, Jitter, Loss & Burst (Upload / Primary)
        if (!isStallMode) {
            item {
                Card(
                    modifier = Modifier.fillMaxWidth(),
                    shape = RoundedCornerShape(16.dp),
                    colors = CardDefaults.cardColors(containerColor = CardDark),
                    border = BorderStroke(1.dp, BorderSubtle)
                ) {
                    Column(modifier = Modifier.padding(14.dp)) {
                        Text(
                            text = if (cfg.asymmetricMode) "Upload Delay, Wobble & Loss" else "Delay, Wobble & Packet Loss",
                            color = AccentPurple,
                            fontSize = 15.sp,
                            fontWeight = FontWeight.Bold
                        )
                        Spacer(Modifier.height(10.dp))

                        LabeledSlider(
                            title = "Delay (Latency)",
                            valueText = "${cfg.latencyMs} ms",
                            helper = "Adds steady extra wait time to packets.",
                            value = cfg.latencyMs.toFloat(),
                            range = 0f..1500f,
                            accent = AccentBlue,
                            onChange = { vm.updateCustomConfig(cfg.copy(latencyMs = (it / 5f).roundToInt() * 5)) }
                        )

                        Spacer(Modifier.height(10.dp))
                        LabeledSlider(
                            title = "Wobble (Jitter)",
                            valueText = "±${cfg.jitterMs} ms",
                            helper = "Makes packets arrive unevenly in clumps — #1 cause of choppy character movement.",
                            value = cfg.jitterMs.toFloat(),
                            range = 0f..800f,
                            accent = AccentPurple,
                            onChange = { vm.updateCustomConfig(cfg.copy(jitterMs = (it / 5f).roundToInt() * 5)) }
                        )

                        Spacer(Modifier.height(10.dp))
                        LabeledSlider(
                            title = "Packet Loss Rate",
                            valueText = "${cfg.lossPercent.roundToInt()}%",
                            helper = "Percentage of packets dropped mid-air.",
                            value = cfg.lossPercent.toFloat(),
                            range = 0f..80f,
                            accent = AccentRed,
                            onChange = { vm.updateCustomConfig(cfg.copy(lossPercent = it.roundToInt().toDouble())) }
                        )

                        Spacer(Modifier.height(10.dp))
                        LabeledSlider(
                            title = "Burst Clumping",
                            valueText = "${cfg.burstCorrelation.roundToInt()}%",
                            helper = "Higher = drops happen in back-to-back clumps (3–6 ticks in a row) instead of single drops.",
                            value = cfg.burstCorrelation.toFloat(),
                            range = 0f..80f,
                            accent = AccentAmber,
                            onChange = { vm.updateCustomConfig(cfg.copy(burstCorrelation = it.roundToInt().toDouble())) }
                        )
                    }
                }
            }

            // 6B. Download Independent Sliders (only shown when Separate Up & Down is ON)
            if (cfg.asymmetricMode) {
                item {
                    Card(
                        modifier = Modifier.fillMaxWidth(),
                        shape = RoundedCornerShape(16.dp),
                        colors = CardDefaults.cardColors(containerColor = CardDark),
                        border = BorderStroke(1.dp, AccentBlue.copy(alpha = 0.5f))
                    ) {
                        Column(modifier = Modifier.padding(14.dp)) {
                            Text(
                                text = "Download Delay, Wobble & Loss",
                                color = AccentBlue,
                                fontSize = 15.sp,
                                fontWeight = FontWeight.Bold
                            )
                            Text(
                                text = "Leave at 0 to keep incoming game data completely smooth while Upload is degraded.",
                                color = TextMuted,
                                fontSize = 11.sp
                            )
                            Spacer(Modifier.height(10.dp))

                            LabeledSlider(
                                title = "Download Delay",
                                valueText = "${cfg.downLatencyMs} ms",
                                helper = "Incoming delay only.",
                                value = cfg.downLatencyMs.toFloat(),
                                range = 0f..1500f,
                                accent = AccentBlue,
                                onChange = { vm.updateCustomConfig(cfg.copy(downLatencyMs = (it / 5f).roundToInt() * 5)) }
                            )
                            Spacer(Modifier.height(8.dp))
                            LabeledSlider(
                                title = "Download Wobble",
                                valueText = "±${cfg.downJitterMs} ms",
                                helper = "Incoming jitter only.",
                                value = cfg.downJitterMs.toFloat(),
                                range = 0f..800f,
                                accent = AccentPurple,
                                onChange = { vm.updateCustomConfig(cfg.copy(downJitterMs = (it / 5f).roundToInt() * 5)) }
                            )
                            Spacer(Modifier.height(8.dp))
                            LabeledSlider(
                                title = "Download Loss",
                                valueText = "${cfg.downLossPercent.roundToInt()}%",
                                helper = "Incoming packet loss only.",
                                value = cfg.downLossPercent.toFloat(),
                                range = 0f..80f,
                                accent = AccentRed,
                                onChange = { vm.updateCustomConfig(cfg.copy(downLossPercent = it.roundToInt().toDouble())) }
                            )
                        }
                    }
                }
            }

            // 7. Shooter-Scale Bandwidth Caps (5 Kbps precision below 200 Kbps!)
            item {
                Card(
                    modifier = Modifier.fillMaxWidth(),
                    shape = RoundedCornerShape(16.dp),
                    colors = CardDefaults.cardColors(containerColor = CardDark),
                    border = BorderStroke(1.dp, BorderSubtle)
                ) {
                    Column(modifier = Modifier.padding(14.dp)) {
                        Text(
                            text = "Game Speed Cap (Upload / Download)",
                            color = AccentBlue,
                            fontSize = 15.sp,
                            fontWeight = FontWeight.Bold
                        )
                        Text(
                            text = "Mobile shooters only use ~30–90 Kbps upload. Use 30k–80k to squeeze game packets into a real traffic jam.",
                            color = TextMuted,
                            fontSize = 12.sp
                        )
                        Spacer(Modifier.height(8.dp))

                        FlowRow(horizontalArrangement = Arrangement.spacedBy(6.dp)) {
                            listOf(
                                Triple("Unlimited", 0, 0),
                                Triple("30k Tiny Up", 0, 30),
                                Triple("50k Choked Up", 0, 50),
                                Triple("80k Tight Up", 0, 80),
                                Triple("150k Weak Up", 400, 150)
                            ).forEach { (label, down, up) ->
                                FilterChip(
                                    selected = cfg.downBandwidthKbps == down && cfg.upBandwidthKbps == up,
                                    onClick = {
                                        vm.updateCustomConfig(cfg.copy(downBandwidthKbps = down, upBandwidthKbps = up))
                                    },
                                    label = { Text(label, fontSize = 11.sp) }
                                )
                            }
                        }

                        Spacer(Modifier.height(10.dp))
                        LabeledSlider(
                            title = "Upload Cap (Fine Game Scale)",
                            valueText = if (cfg.upBandwidthKbps == 0) "Unlimited" else "${cfg.upBandwidthKbps} Kbps",
                            helper = "5 Kbps steps up to 200 Kbps, then 50 Kbps steps.",
                            value = cfg.upBandwidthKbps.toFloat().coerceIn(0f, 1000f),
                            range = 0f..1000f,
                            accent = AccentGreen,
                            onChange = { raw ->
                                val snapped = if (raw <= 200f) {
                                    (raw / 5f).roundToInt() * 5
                                } else {
                                    (raw / 50f).roundToInt() * 50
                                }
                                vm.updateCustomConfig(cfg.copy(upBandwidthKbps = snapped))
                            }
                        )

                        Spacer(Modifier.height(8.dp))
                        LabeledSlider(
                            title = "Download Cap",
                            valueText = if (cfg.downBandwidthKbps == 0) "Unlimited" else "${cfg.downBandwidthKbps} Kbps",
                            helper = "0 = Unlimited incoming speed.",
                            value = cfg.downBandwidthKbps.toFloat().coerceIn(0f, 2000f),
                            range = 0f..2000f,
                            accent = AccentBlue,
                            onChange = { raw ->
                                val snapped = if (raw <= 200f) {
                                    (raw / 10f).roundToInt() * 10
                                } else {
                                    (raw / 50f).roundToInt() * 50
                                }
                                vm.updateCustomConfig(cfg.copy(downBandwidthKbps = snapped))
                            }
                        )
                    }
                }
            }

            // 8. Packet Order & Duplication
            item {
                Card(
                    modifier = Modifier.fillMaxWidth(),
                    shape = RoundedCornerShape(16.dp),
                    colors = CardDefaults.cardColors(containerColor = CardDark),
                    border = BorderStroke(1.dp, BorderSubtle)
                ) {
                    Column(modifier = Modifier.padding(14.dp)) {
                        Row(
                            modifier = Modifier.fillMaxWidth(),
                            horizontalArrangement = Arrangement.SpaceBetween,
                            verticalAlignment = Alignment.CenterVertically
                        ) {
                            Column(modifier = Modifier.weight(1f)) {
                                Text(
                                    text = "Keep Packet Order",
                                    color = TextPrimary,
                                    fontSize = 14.sp,
                                    fontWeight = FontWeight.SemiBold
                                )
                                Text(
                                    text = "ON = Packets arrive in clumps. OFF = Older movement packets can arrive late (tests snap-back bugs).",
                                    color = TextMuted,
                                    fontSize = 11.sp
                                )
                            }
                            Switch(
                                checked = cfg.preserveOrder,
                                onCheckedChange = { vm.updateCustomConfig(cfg.copy(preserveOrder = it)) }
                            )
                        }

                        Spacer(Modifier.height(10.dp))
                        LabeledSlider(
                            title = "Duplicate Packets",
                            valueText = "${cfg.dupPercent.roundToInt()}%",
                            helper = "Sends occasional double copies of packets to test if movement glitches.",
                            value = cfg.dupPercent.toFloat(),
                            range = 0f..25f,
                            accent = AccentAmber,
                            onChange = { vm.updateCustomConfig(cfg.copy(dupPercent = it.roundToInt().toDouble())) }
                        )
                    }
                }
            }
        }

        // Action Buttons
        item {
            Row(
                modifier = Modifier.fillMaxWidth(),
                horizontalArrangement = Arrangement.spacedBy(10.dp)
            ) {
                OutlinedButton(
                    onClick = { vm.armCustomConfig(triggerImmediately = false) },
                    modifier = Modifier
                        .weight(1f)
                        .height(48.dp),
                    shape = RoundedCornerShape(12.dp),
                    border = BorderStroke(1.dp, AccentBlue)
                ) {
                    Text("Arm on Pill", color = AccentBlue, fontWeight = FontWeight.Bold)
                }

                Button(
                    onClick = { vm.armCustomConfig(triggerImmediately = true) },
                    enabled = stats.vpnRunning,
                    modifier = Modifier
                        .weight(1f)
                        .height(48.dp),
                    shape = RoundedCornerShape(12.dp),
                    colors = ButtonDefaults.buttonColors(
                        containerColor = AccentAmber,
                        contentColor = Color.Black,
                        disabledContainerColor = CardElevated,
                        disabledContentColor = TextMuted
                    )
                ) {
                    Text(
                        text = if (stats.vpnRunning) "Apply & Test Now" else "Start Engine First",
                        fontWeight = FontWeight.ExtraBold,
                        fontSize = 13.sp
                    )
                }
            }
            Spacer(Modifier.height(24.dp))
        }
    }
}

@Composable
private fun LabeledSlider(
    title: String,
    valueText: String,
    helper: String,
    value: Float,
    range: ClosedFloatingPointRange<Float>,
    accent: Color,
    onChange: (Float) -> Unit
) {
    Column(modifier = Modifier.fillMaxWidth()) {
        Row(
            modifier = Modifier.fillMaxWidth(),
            horizontalArrangement = Arrangement.SpaceBetween
        ) {
            Text(text = title, color = TextPrimary, fontSize = 13.sp, fontWeight = FontWeight.SemiBold)
            Text(text = valueText, color = accent, fontSize = 13.sp, fontWeight = FontWeight.ExtraBold)
        }
        Text(text = helper, color = TextMuted, fontSize = 11.sp)
        Slider(
            value = value.coerceIn(range.start, range.endInclusive),
            onValueChange = onChange,
            valueRange = range,
            colors = SliderDefaults.colors(
                thumbColor = accent,
                activeTrackColor = accent
            )
        )
    }
}
