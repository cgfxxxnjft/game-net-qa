package com.fieldnetsim.app.ui

import androidx.compose.foundation.BorderStroke
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material3.Card
import androidx.compose.material3.CardDefaults
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.ui.Modifier
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import com.fieldnetsim.app.ui.theme.AccentAmber
import com.fieldnetsim.app.ui.theme.AccentBlue
import com.fieldnetsim.app.ui.theme.AccentGreen
import com.fieldnetsim.app.ui.theme.AccentPurple
import com.fieldnetsim.app.ui.theme.AccentRed
import com.fieldnetsim.app.ui.theme.CardDark
import com.fieldnetsim.app.ui.theme.TextMuted
import com.fieldnetsim.app.ui.theme.TextPrimary

@Composable
fun SimpleGuideTab() {
    LazyColumn(
        modifier = Modifier
            .fillMaxSize()
            .padding(horizontal = 16.dp),
        verticalArrangement = Arrangement.spacedBy(12.dp)
    ) {
        item {
            Spacer(Modifier.height(4.dp))
            Text(
                text = "Simple Game QA Guide",
                color = TextPrimary,
                fontSize = 22.sp,
                fontWeight = FontWeight.Bold
            )
            Text(
                text = "Short, plain-English instructions for Team A vs Team B mobile testing.",
                color = TextMuted,
                fontSize = 13.sp
            )
        }

        item {
            GuideCard(
                title = "Quick 3-Step Start (Team B Phone)",
                accent = AccentGreen,
                body = "1. Go to the Overlay tab and check ONLY your game app (so other apps stay untouched).\n" +
                    "2. Tap START ENGINE on the Control tab and turn ON the Floating Button.\n" +
                    "3. Open your game, join a match against Team A, and test Presets #1 through #7 one by one!"
            )
        }

        item {
            GuideCard(
                title = "Tap Toggle vs. Push-to-Hold (Which One for 1v1?)",
                accent = AccentAmber,
                body = "• Tap Toggle (Best for full-match & realistic testing): Tap once -> stays running the whole fight so Team A sees what a real bad-internet opponent feels like from start to finish.\n\n" +
                    "• Push-to-Hold (Best for testing exact moments): Press and hold your thumb down right when Team A starts shooting, then lift your thumb to snap back to normal instantly. Switch anytime inside the pill's ▾ menu!"
            )
        }

        item {
            GuideCard(
                title = "Why \"Upload Only\" Breaks Aim Assist Without Disconnecting",
                accent = AccentBlue,
                body = "Your phone sends movement OUT (Upload) and receives enemy shots IN (Download).\n\n" +
                    "When you set Upload Only, Team B still receives shots and stays 100% online — but Team B's movement going out to the game server arrives choppy or late. That tests if Team A's aim assist slips or loses lock!"
            )
        }

        item {
            GuideCard(
                title = "Game Traffic Only (UDP Filter)",
                accent = AccentGreen,
                body = "Most mobile shooters use two pipes at the same time:\n" +
                    "• A quiet check-in pipe (TCP) that keeps you logged into the match.\n" +
                    "• A fast live-action pipe (UDP) that sends every footstep and shot.\n\n" +
                    "Turning Game Traffic Only ON messes with the live-action pipe while leaving the check-in pipe clean — so heavy tests don't accidentally kick Team B back to the lobby!"
            )
        }

        item {
            GuideCard(
                title = "Hold & Dump vs. Silent Drop",
                accent = AccentPurple,
                body = "• Hold & Dump: Holds Team B's movement packets for e.g. 0.32 seconds, then releases them all in one clump — just like real bad Wi-Fi or 5G.\n\n" +
                    "• Silent Drop: Deletes those movement packets completely while keeping Wi-Fi connected.\n\n" +
                    "Both work with the Auto-Repeating Hitch Loop so you don't have to keep tapping during a fight!"
            )
        }

        item {
            GuideCard(
                title = "How to Read What Happens on Both Screens",
                accent = AccentRed,
                body = "• Preset #1 (Mild Baseline): Team A's aim assist MUST feel 100% smooth.\n" +
                    "• Presets #2 to #6: Watch Team A's screen when Team B runs left/right fast. Note whether Team B freezes then jumps, or looks smooth while Team A's crosshair slips off.\n" +
                    "• Preset #7 (Heavy Chaos): Worst-case stress test to find the breaking point."
            )
        }

        item { Spacer(Modifier.height(20.dp)) }
    }
}

@Composable
private fun GuideCard(title: String, accent: Color, body: String) {
    Card(
        modifier = Modifier.fillMaxWidth(),
        shape = RoundedCornerShape(16.dp),
        colors = CardDefaults.cardColors(containerColor = CardDark),
        border = BorderStroke(1.dp, accent.copy(alpha = 0.45f))
    ) {
        Column(modifier = Modifier.padding(16.dp)) {
            Text(
                text = title,
                color = accent,
                fontSize = 16.sp,
                fontWeight = FontWeight.Bold
            )
            Spacer(Modifier.height(6.dp))
            Text(
                text = body,
                color = TextPrimary.copy(alpha = 0.92f),
                fontSize = 14.sp,
                lineHeight = 20.sp
            )
        }
    }
}
