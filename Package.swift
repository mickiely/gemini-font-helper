// swift-tools-version: 5.9
import PackageDescription

let package = Package(
    name: "gemini-font-helper",
    platforms: [
        .macOS(.v12)
    ],
    dependencies: [
        .package(url: "https://github.com/google/generative-ai-swift", from: "0.5.0")
    ],
    targets: [
        .executableTarget(
            name: "gemini-font-helper",
            dependencies: [
                .product(name: "GoogleGenerativeAI", package: "generative-ai-swift")
            ]
        ),
    ]
)
