import Foundation

/// The repo root, found from this file: Tests/ThalmeshMessagingTests/<file>.
func repoRoot(_ file: String = #filePath) -> URL {
    URL(fileURLWithPath: file)
        .deletingLastPathComponent()
        .deletingLastPathComponent()
        .deletingLastPathComponent()
}
