import SwiftUI

struct ContentView: View {
    var body: some View {
        Text("Hello")
            .foregroundStyle(DesignTokens.ink)
            .padding(DesignTokens.gap)
            .background(DesignTokens.surface)
            .tint(DesignTokens.accent)
    }
}
