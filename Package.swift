// swift-tools-version:5.10
import PackageDescription

let package = Package(
    name: "ThalmeshMessaging",
    platforms: [.macOS(.v13), .iOS(.v16)],
    products: [
        .library(name: "ThalmeshMessaging", targets: ["ThalmeshMessaging"]),
    ],
    dependencies: [
        .package(url: "https://github.com/apple/swift-protobuf.git", from: "1.44.0"),
    ],
    targets: [
        .target(
            name: "ThalmeshMessaging",
            dependencies: [.product(name: "SwiftProtobuf", package: "swift-protobuf")],
            path: "Sources/ThalmeshMessaging"),
        .testTarget(
            name: "ThalmeshMessagingTests",
            dependencies: ["ThalmeshMessaging"],
            path: "Tests/ThalmeshMessagingTests"),
    ]
)
