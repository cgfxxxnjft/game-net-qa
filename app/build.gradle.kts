import java.io.File
import java.util.Base64

plugins {
    id("com.android.application")
    id("org.jetbrains.kotlin.android")
    id("org.jetbrains.kotlin.plugin.compose")
}

android {
    namespace = "com.fieldnetsim.app"
    compileSdk = 35

    defaultConfig {
        applicationId = "com.gamenetqa.app"
        minSdk = 26
        targetSdk = 34
        versionCode = 16
        versionName = "1.3.11"

        testInstrumentationRunner = "androidx.test.runner.AndroidJUnitRunner"
    }

    splits {
        abi {
            isEnable = true
            reset()
            include("arm64-v8a")
            isUniversalApk = false
        }
    }

    signingConfigs {
        create("release") {
            val localKeystore = rootProject.file("signing/gamenetqa-release.jks")
            val projectB64 = File("/home/antigravity/upload/gamenetqa-release-jks.b64.txt")
            if (!localKeystore.exists() && projectB64.exists()) {
                localKeystore.parentFile?.mkdirs()
                localKeystore.writeBytes(Base64.getMimeDecoder().decode(projectB64.readText().trim()))
            }
            if (localKeystore.exists()) {
                storeFile = localKeystore
                storePassword = System.getenv("GNQA_KEYSTORE_PASSWORD") ?: "gamenetqa-release-key"
                keyAlias = System.getenv("GNQA_KEY_ALIAS") ?: "gamenetqa"
                keyPassword = System.getenv("GNQA_KEY_PASSWORD") ?: "gamenetqa-release-key"
            }
        }
    }

    buildTypes {
        release {
            isMinifyEnabled = true
            isShrinkResources = true
            proguardFiles(
                getDefaultProguardFile("proguard-android-optimize.txt"),
                "proguard-rules.pro"
            )
            signingConfig = if (
                rootProject.file("signing/gamenetqa-release.jks").exists() ||
                File("/home/antigravity/upload/gamenetqa-release-jks.b64.txt").exists()
            ) {
                signingConfigs.getByName("release")
            } else {
                signingConfigs.getByName("debug")
            }
        }
        debug {
            applicationIdSuffix = ".debug"
        }
    }

    compileOptions {
        sourceCompatibility = JavaVersion.VERSION_17
        targetCompatibility = JavaVersion.VERSION_17
    }

    kotlinOptions {
        jvmTarget = "17"
    }

    buildFeatures {
        compose = true
        buildConfig = true
    }

    packaging {
        jniLibs {
            useLegacyPackaging = true
        }
        resources {
            excludes += "/META-INF/{AL2.0,LGPL2.1}"
        }
    }
}

dependencies {
    val composeBom = platform("androidx.compose:compose-bom:2024.09.03")
    implementation(composeBom)
    implementation("androidx.core:core-ktx:1.13.1")
    implementation("androidx.lifecycle:lifecycle-runtime-ktx:2.8.6")
    implementation("androidx.lifecycle:lifecycle-viewmodel-compose:2.8.6")
    implementation("androidx.activity:activity-compose:1.9.2")
    implementation("androidx.compose.ui:ui")
    implementation("androidx.compose.ui:ui-graphics")
    implementation("androidx.compose.ui:ui-tooling-preview")
    implementation("androidx.compose.material3:material3")
    implementation("androidx.compose.material:material-icons-extended")
    implementation("org.jetbrains.kotlinx:kotlinx-coroutines-android:1.8.1")

    testImplementation("junit:junit:4.13.2")
    testImplementation("org.json:json:20240303")
    testImplementation("org.jetbrains.kotlinx:kotlinx-coroutines-test:1.8.1")
    debugImplementation("androidx.compose.ui:ui-tooling")
}
