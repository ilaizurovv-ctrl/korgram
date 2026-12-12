plugins {
    id("com.android.application")
    id("org.jetbrains.kotlin.android")
    id("org.jetbrains.kotlin.plugin.compose")
}

android {
    namespace = "app.korgram.android"
    compileSdk = 35

    defaultConfig {
        applicationId = "app.korgram.android"
        minSdk = 26
        targetSdk = 35
        versionCode = 1
        versionName = "0.1.0"
    }

    val korGramApiBaseUrl = providers.gradleProperty("korgramApiBaseUrl").orElse("http://10.0.2.2:8080").get()
    buildFeatures { compose = true; buildConfig = true }
    defaultConfig { buildConfigField("String", "KORGRAM_API_BASE_URL", "\"${korGramApiBaseUrl}\"") }
    buildTypes {
        debug { manifestPlaceholders["usesCleartextTraffic"] = "true" }
        release { manifestPlaceholders["usesCleartextTraffic"] = "false" }
    }
    compileOptions {
        sourceCompatibility = JavaVersion.VERSION_17
        targetCompatibility = JavaVersion.VERSION_17
    }
    kotlinOptions { jvmTarget = "17" }
}

dependencies {
    val composeBom = platform("androidx.compose:compose-bom:2024.12.01")
    implementation(composeBom)
    androidTestImplementation(composeBom)
    implementation("androidx.activity:activity-compose:1.10.0")
    implementation("androidx.compose.ui:ui")
    implementation("androidx.compose.ui:ui-tooling-preview")
    implementation("androidx.compose.material3:material3")
    implementation("androidx.compose.material:material-icons-extended")
    implementation("androidx.navigation:navigation-compose:2.8.5")
    implementation("androidx.lifecycle:lifecycle-runtime-compose:2.8.7")
    implementation("org.jetbrains.kotlinx:kotlinx-coroutines-android:1.9.0")
    debugImplementation("androidx.compose.ui:ui-tooling")
}
