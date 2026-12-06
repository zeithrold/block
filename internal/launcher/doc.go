// Package launcher builds launch plans from Minecraft instance metadata and
// runs the selected client with a registered Java runtime.
//
// # Linux ARM64 support
//
// For vanilla releases starting at Minecraft 1.0, Block selects the ARM64
// JVM for the Java major declared by Mojang and applies a matching LWJGL
// recipe. Installation and launch use the same recipes. An existing
// instance can download missing recipe artifacts at launch without rewriting
// its version manifest. The recipes cover LWJGL 2, the early LWJGL 3 ports,
// and the split native JARs used by newer LWJGL 3 versions. The JVM comes
// from the user's Block Java registry. The known x86-64 native files for
// the old narrator and Tracy profiler are omitted on this platform.
//
// # Linux ARM64 experiments
//
// On 2026-12-06, the recipe audit resolved 103 Mojang release manifests
// from 1.0 through 26.3. All 61 distinct recipe downloads matched their
// recorded size and SHA-1, and the native ELF files were AArch64.
//
// Block CLI smoke tests used Debian 13 aarch64, Temurin ARM64 runtimes,
// Xvfb and Mesa llvmpipe. Minecraft 1.0, 1.12.2, and 1.13 reached the
// vanilla main menu on Java 8, 1.17 on Java 16, 1.19 on Java 17, and 26.1
// and 26.3 on Java 25. The 1.13 and 1.17 runs used the early LWJGL 3 port.
// After removing a cached LWJGL native JAR for 26.3, a normal launch
// restored it byte for byte with an identical instance manifest.
// These were offline startup tests with software rendering.
//
// A separate direct-JVM experiment reached the main menu in Infdev
// inf-20100618 and the archived Indev in-20100131-2244, the latter with
// LegacyFix. Pre-Classic rd-132211 rendered its world directly. These
// historical experiments predate the release support floor in Block.
//
// # Windows ARM64 community support
//
// For vanilla releases from Minecraft 1.0 through 1.18.2, Block selects a
// registered Windows ARM64 Java 17 runtime. For LWJGL 2, Block uses
// Glavo's Windows ARM64 native archive. Releases using the 2.9.1 bindings
// receive the 2.9.4 Java JARs from Minecraft 1.8.9.
// Minecraft 1.0 through 1.5.2 also use MCPHackers' LaunchWrapper 1.2.2
// because Mojang's original wrapper expects the pre-Java 9 class loader. For
// LWJGL 3, it selects matching Java and native JARs. The 1.18 releases use
// Mojang's 3.3.1 Windows ARM64 build from Minecraft 1.19, and earlier
// LWJGL 3 releases use the 3.3.2 pairs from HMCL's recipe. Optional
// x86-64 native components for the narrator, controller input, and
// legacy Twitch client are omitted.
//
// # Windows ARM64 experiments
//
// On 2026-12-06, offline Windows 11 ARM64 guest tests with Microsoft
// OpenJDK 17 and ARM64 Mesa llvmpipe reached the vanilla main menu in
// Minecraft 1.0 and 1.5.2 with the replacement wrapper, and in 1.6.1,
// 1.7.3, 1.7.4, 1.8, 1.8.9, 1.12.2, 1.13, 1.14.2, 1.16.5, 1.17,
// and 1.18.2. Minecraft 1.7.3, 1.7.4, and 1.8 initially rendered only
// a portion of the frame. Using the 2.9.4 Java bindings restored their
// full menus. The guest needed a window resize for some older releases.
// Minecraft 1.14.2 used a 3.2.1 to 3.3.2 mapping absent from HMCL.
// Minecraft 1.18.2 failed during native initialization with 3.3.2 and
// reached the menu with 3.3.1. Block CLI exercised the download and
// launch path with 1.8.9, 1.14.2, and 1.18.2. The recipe audit also
// resolved the libraries for all 74 Mojang releases in the range.
//
// # macOS ARM64 support
//
// Minecraft 1.19 is the first release that ships Mojang's macOS ARM64
// LWJGL natives. For later releases Block selects the manifest's native
// classifiers by JVM architecture. On Apple silicon, automatic Java
// selection prefers a registered ARM64 JVM for the version's required
// Java major and can use a registered Intel JVM when an ARM64 JVM is
// unavailable. Selecting an Intel JVM explicitly or as the default
// also uses Rosetta 2 and Mojang's x86-64 libraries, including the
// Intel-only FreeType patch where the manifest supplies it.
//
// Vanilla Minecraft 1.0 through 1.18.2 can also run on an ARM64 JVM
// using community library replacements. Releases with LWJGL 2 use
// MinecraftMachina's 2.9.4 native archive with the corresponding Java
// JARs. Releases with LWJGL 3 use the macOS ARM64 libraries from
// LWJGL 3.3.1. Minecraft 1.13 through 1.17.1 also use a pinned GLFW
// build that accepts their older Cocoa window icon calls. The legacy
// narrator, controller and Twitch support may be unavailable.
//
// # macOS ARM64 experiments
//
// On 2026-12-06, Block CLI launched Minecraft 1.0 and 1.13 with ARM64
// Java 8, 1.17.1 with ARM64 Java 16, and 1.18.2 with ARM64 Java 17 using
// the community recipes. Mojang's official libraries launched 1.19 with
// ARM64 Java 17 and 26.3 with ARM64 Java 25. On the same macOS 27.0.1
// host, Block CLI switched the existing 1.0 and 1.13 instances to Intel
// Java 8 through Rosetta 2 and downloaded the stock files needed by
// that architecture. The offline tests observed game windows and menu
// class loading. Earlier direct-JVM tests also opened 1.12.2 and
// 1.18.2 through Rosetta 2. A fresh 1.0 installation validated both Java
// architectures, and the library audit resolved 103 Mojang releases
// for each architecture, including 74 releases with a community recipe.
package launcher
