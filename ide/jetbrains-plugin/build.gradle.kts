// spec: JETBRAINS-PLUGIN-COMPATIBILITY-01
// The declared builds are pinned in gradle.properties (platformVersion /
// pluginSinceBuild / pluginUntilBuild); a build outside that window is not a
// supported claim. This file's digest is bound by the closure row.
plugins {
    id("java")
    id("org.jetbrains.kotlin.jvm") version "1.9.22"
    id("org.jetbrains.intellij.platform") version "2.0.1"
}

group = "com.guardrail"
version = "1.0.0"

repositories {
    mavenCentral()
    intellijPlatform {
        defaultRepositories()
    }
}

dependencies {
    intellijPlatform {
        create("IC", "2023.3.2")
        instrumentationTools()
        pluginVerifier()
    }
    implementation("com.squareup.okhttp3:okhttp:4.12.0")
    implementation("com.google.code.gson:gson:2.10.1")
}

kotlin {
    jvmToolchain(21)
}

intellijPlatform {
    pluginVerification {
        ides {
            recommended()
        }
    }
}

tasks {
    withType<JavaCompile> {
        options.release.set(17)
    }

    withType<org.jetbrains.kotlin.gradle.tasks.KotlinCompile> {
        kotlinOptions.jvmTarget = "17"
        kotlinOptions.freeCompilerArgs += "-Xjdk-release=17"
    }

    patchPluginXml {
        sinceBuild.set("223")
        untilBuild.set("241.*")
        changeNotes.set("""
            Initial release of Guardrail plugin.
            Features:
            - Real-time code validation
            - IDE integration with MCP server
            - Inline error highlighting
            - Quick fixes support
        """.trimIndent())
    }

    signPlugin {
        certificateChain.set(System.getenv("CERTIFICATE_CHAIN"))
        privateKey.set(System.getenv("PRIVATE_KEY"))
        password.set(System.getenv("PRIVATE_KEY_PASSWORD"))
    }

    publishPlugin {
        token.set(System.getenv("PUBLISH_TOKEN"))
    }
}
