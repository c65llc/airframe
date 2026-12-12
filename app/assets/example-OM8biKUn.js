var e=Object.assign({"../../../testdata/demo/airframe.yaml":`version: 1
content: design-system
modes:
  appearance: {values: [light, dark], binding: runtime, web: {light: ":root", dark: ":root[data-theme='dark']"}}
  density: {values: [compact, standard], base: standard, binding: runtime, web: {attr: data-density}}
platforms:
  web:
    emit: [css]
    out: {css: web/src/generated/tokens.css}
    consumers: ["web/src/**/*.css", "web/src/**/*.tsx"]
    wrappers:
      - root: theme.space
        map: {small: gap}
  apple:
    emit: [swift, colorsets]
    out: {swift: apple/Generated/DesignTokens.swift, colorsets: apple/Generated/Assets.xcassets/Tokens/}
    consumers: ["apple/Sources/**/*.swift"]
`,"../../../testdata/demo/apple/Generated/Assets.xcassets/Tokens/Accent.colorset/Contents.json":`{
  "colors": [
    {
      "color": {
        "color-space": "display-p3",
        "components": {
          "alpha": "1.0000",
          "blue": "0.7544",
          "green": "0.3552",
          "red": "0.1787"
        }
      },
      "idiom": "universal"
    },
    {
      "appearances": [
        {
          "appearance": "luminosity",
          "value": "dark"
        }
      ],
      "color": {
        "color-space": "display-p3",
        "components": {
          "alpha": "1.0000",
          "blue": "0.9521",
          "green": "0.6875",
          "red": "0.5208"
        }
      },
      "idiom": "universal"
    }
  ],
  "info": {
    "author": "airframe",
    "version": 1
  }
}
`,"../../../testdata/demo/apple/Generated/Assets.xcassets/Tokens/Blue300.colorset/Contents.json":`{
  "colors": [
    {
      "color": {
        "color-space": "display-p3",
        "components": {
          "alpha": "1.0000",
          "blue": "0.9521",
          "green": "0.6875",
          "red": "0.5208"
        }
      },
      "idiom": "universal"
    }
  ],
  "info": {
    "author": "airframe",
    "version": 1
  }
}
`,"../../../testdata/demo/apple/Generated/Assets.xcassets/Tokens/Blue600.colorset/Contents.json":`{
  "colors": [
    {
      "color": {
        "color-space": "display-p3",
        "components": {
          "alpha": "1.0000",
          "blue": "0.7544",
          "green": "0.3552",
          "red": "0.1787"
        }
      },
      "idiom": "universal"
    }
  ],
  "info": {
    "author": "airframe",
    "version": 1
  }
}
`,"../../../testdata/demo/apple/Generated/Assets.xcassets/Tokens/ButtonBg.colorset/Contents.json":`{
  "colors": [
    {
      "color": {
        "color-space": "display-p3",
        "components": {
          "alpha": "1.0000",
          "blue": "0.7544",
          "green": "0.3552",
          "red": "0.1787"
        }
      },
      "idiom": "universal"
    },
    {
      "appearances": [
        {
          "appearance": "luminosity",
          "value": "dark"
        }
      ],
      "color": {
        "color-space": "display-p3",
        "components": {
          "alpha": "1.0000",
          "blue": "0.9521",
          "green": "0.6875",
          "red": "0.5208"
        }
      },
      "idiom": "universal"
    }
  ],
  "info": {
    "author": "airframe",
    "version": 1
  }
}
`,"../../../testdata/demo/apple/Generated/Assets.xcassets/Tokens/ButtonInk.colorset/Contents.json":`{
  "colors": [
    {
      "color": {
        "color-space": "display-p3",
        "components": {
          "alpha": "1.0000",
          "blue": "0.9835",
          "green": "0.9747",
          "red": "0.9678"
        }
      },
      "idiom": "universal"
    },
    {
      "appearances": [
        {
          "appearance": "luminosity",
          "value": "dark"
        }
      ],
      "color": {
        "color-space": "display-p3",
        "components": {
          "alpha": "1.0000",
          "blue": "0.1023",
          "green": "0.0876",
          "red": "0.0760"
        }
      },
      "idiom": "universal"
    }
  ],
  "info": {
    "author": "airframe",
    "version": 1
  }
}
`,"../../../testdata/demo/apple/Generated/Assets.xcassets/Tokens/Contents.json":`{
  "info": {
    "author": "airframe",
    "version": 1
  },
  "properties": {
    "provides-namespace": true
  }
}
`,"../../../testdata/demo/apple/Generated/Assets.xcassets/Tokens/Gray400.colorset/Contents.json":`{
  "colors": [
    {
      "color": {
        "color-space": "display-p3",
        "components": {
          "alpha": "1.0000",
          "blue": "0.7368",
          "green": "0.7203",
          "red": "0.7072"
        }
      },
      "idiom": "universal"
    }
  ],
  "info": {
    "author": "airframe",
    "version": 1
  }
}
`,"../../../testdata/demo/apple/Generated/Assets.xcassets/Tokens/Gray50.colorset/Contents.json":`{
  "colors": [
    {
      "color": {
        "color-space": "display-p3",
        "components": {
          "alpha": "1.0000",
          "blue": "0.9835",
          "green": "0.9747",
          "red": "0.9678"
        }
      },
      "idiom": "universal"
    }
  ],
  "info": {
    "author": "airframe",
    "version": 1
  }
}
`,"../../../testdata/demo/apple/Generated/Assets.xcassets/Tokens/Gray600.colorset/Contents.json":`{
  "colors": [
    {
      "color": {
        "color-space": "display-p3",
        "components": {
          "alpha": "1.0000",
          "blue": "0.4092",
          "green": "0.3907",
          "red": "0.3761"
        }
      },
      "idiom": "universal"
    }
  ],
  "info": {
    "author": "airframe",
    "version": 1
  }
}
`,"../../../testdata/demo/apple/Generated/Assets.xcassets/Tokens/Gray900.colorset/Contents.json":`{
  "colors": [
    {
      "color": {
        "color-space": "display-p3",
        "components": {
          "alpha": "1.0000",
          "blue": "0.1023",
          "green": "0.0876",
          "red": "0.0760"
        }
      },
      "idiom": "universal"
    }
  ],
  "info": {
    "author": "airframe",
    "version": 1
  }
}
`,"../../../testdata/demo/apple/Generated/Assets.xcassets/Tokens/Ink.colorset/Contents.json":`{
  "colors": [
    {
      "color": {
        "color-space": "display-p3",
        "components": {
          "alpha": "1.0000",
          "blue": "0.1023",
          "green": "0.0876",
          "red": "0.0760"
        }
      },
      "idiom": "universal"
    },
    {
      "appearances": [
        {
          "appearance": "luminosity",
          "value": "dark"
        }
      ],
      "color": {
        "color-space": "display-p3",
        "components": {
          "alpha": "1.0000",
          "blue": "0.9835",
          "green": "0.9747",
          "red": "0.9678"
        }
      },
      "idiom": "universal"
    }
  ],
  "info": {
    "author": "airframe",
    "version": 1
  }
}
`,"../../../testdata/demo/apple/Generated/Assets.xcassets/Tokens/InkFaint.colorset/Contents.json":`{
  "colors": [
    {
      "color": {
        "color-space": "display-p3",
        "components": {
          "alpha": "1.0000",
          "blue": "0.7368",
          "green": "0.7203",
          "red": "0.7072"
        }
      },
      "idiom": "universal"
    },
    {
      "appearances": [
        {
          "appearance": "luminosity",
          "value": "dark"
        }
      ],
      "color": {
        "color-space": "display-p3",
        "components": {
          "alpha": "1.0000",
          "blue": "0.4092",
          "green": "0.3907",
          "red": "0.3761"
        }
      },
      "idiom": "universal"
    }
  ],
  "info": {
    "author": "airframe",
    "version": 1
  }
}
`,"../../../testdata/demo/apple/Generated/Assets.xcassets/Tokens/Surface.colorset/Contents.json":`{
  "colors": [
    {
      "color": {
        "color-space": "display-p3",
        "components": {
          "alpha": "1.0000",
          "blue": "0.9835",
          "green": "0.9747",
          "red": "0.9678"
        }
      },
      "idiom": "universal"
    },
    {
      "appearances": [
        {
          "appearance": "luminosity",
          "value": "dark"
        }
      ],
      "color": {
        "color-space": "display-p3",
        "components": {
          "alpha": "1.0000",
          "blue": "0.1023",
          "green": "0.0876",
          "red": "0.0760"
        }
      },
      "idiom": "universal"
    }
  ],
  "info": {
    "author": "airframe",
    "version": 1
  }
}
`,"../../../testdata/demo/apple/Generated/DesignTokens.swift":`// GENERATED by airframe from design-system/ — do not edit. Regenerate with \`airframe build\`.

import SwiftUI

public struct DesignTokens: Sendable {
    public enum Density: String, CaseIterable, Sendable {
        case compact
        case standard
    }

    /// A cubic Bézier timing curve's control points.
    public struct Bezier: Sendable, Equatable {
        public let x1: Double
        public let y1: Double
        public let x2: Double
        public let y2: Double

        public init(x1: Double, y1: Double, x2: Double, y2: Double) {
            self.x1 = x1
            self.y1 = y1
            self.x2 = x2
            self.y2 = y2
        }
    }

    /// One layer of a shadow, in points.
    public struct Shadow: Sendable, Equatable {
        public let color: Color
        public let x: CGFloat
        public let y: CGFloat
        public let blur: CGFloat
        public let spread: CGFloat
        public let inset: Bool

        public init(color: Color, x: CGFloat, y: CGFloat, blur: CGFloat, spread: CGFloat, inset: Bool) {
            self.color = color
            self.x = x
            self.y = y
            self.blur = blur
            self.spread = spread
            self.inset = inset
        }
    }

    public var density: Density

    public init(density: Density = .standard) {
        self.density = density
    }

    public static let accent = Color("Tokens/Accent")
    public var accent: Color { Self.accent }
    public static let blue300 = Color("Tokens/Blue300")
    public var blue300: Color { Self.blue300 }
    public static let blue600 = Color("Tokens/Blue600")
    public var blue600: Color { Self.blue600 }
    public static let buttonBg = Color("Tokens/ButtonBg")
    public var buttonBg: Color { Self.buttonBg }
    public static let buttonInk = Color("Tokens/ButtonInk")
    public var buttonInk: Color { Self.buttonInk }

    public var gap: CGFloat {
        switch density {
        case .compact: return 4.0
        case .standard: return 8.0
        }
    }

    public static let gray400 = Color("Tokens/Gray400")
    public var gray400: Color { Self.gray400 }
    public static let gray50 = Color("Tokens/Gray50")
    public var gray50: Color { Self.gray50 }
    public static let gray600 = Color("Tokens/Gray600")
    public var gray600: Color { Self.gray600 }
    public static let gray900 = Color("Tokens/Gray900")
    public var gray900: Color { Self.gray900 }
    public static let ink = Color("Tokens/Ink")
    public var ink: Color { Self.ink }
    public static let inkFaint = Color("Tokens/InkFaint")
    public var inkFaint: Color { Self.inkFaint }
    public static let space1: CGFloat = 4.0
    public var space1: CGFloat { Self.space1 }
    public static let space2: CGFloat = 8.0
    public var space2: CGFloat { Self.space2 }
    public static let surface = Color("Tokens/Surface")
    public var surface: Color { Self.surface }
}
`,"../../../testdata/demo/apple/Sources/ContentView.swift":`import SwiftUI

struct ContentView: View {
    var body: some View {
        Text("Hello")
            .foregroundStyle(DesignTokens.ink)
            .padding(DesignTokens.gap)
            .background(DesignTokens.surface)
            .tint(DesignTokens.accent)
    }
}
`,"../../../testdata/demo/design-system/components/button.yaml":`id: button
noun: Button
ruling: "@ruling:button"
tokens: [button-bg, button-ink]
owners:
  - web/src/button/**
  - apple/Sources/Button*.swift
implementations:
  web: web/src/button/Button.tsx
  apple: "n/a: the app uses the system button, tinted with the accent"
`,"../../../testdata/demo/design-system/invariants.yaml":`- {id: ink-on-surface, kind: contrast, fg: ink, bg: surface, min: 4.5, forEach: [appearance]}
- {id: faint-on-surface, kind: contrast, fg: ink-faint, bg: surface, min: 4.5, forEach: [appearance]}
`,"../../../testdata/demo/design-system/tokens/component.tokens.json":`{
  "button": {
    "bg": {
      "$type": "color",
      "$value": "{accent}",
      "$extensions": {
        "com.c65llc.airframe": {
          "tier": "component",
          "component": "button"
        }
      }
    },
    "ink": {
      "$type": "color",
      "$value": "{surface}",
      "$extensions": {
        "com.c65llc.airframe": {
          "tier": "component",
          "component": "button"
        }
      }
    }
  }
}
`,"../../../testdata/demo/design-system/tokens/primitive.tokens.json":`{
  "gray": {
    "$type": "color",
    "50": {
      "$value": {
        "colorSpace": "oklch",
        "components": [
          0.98,
          0.004,
          250
        ]
      },
      "$extensions": {
        "com.c65llc.airframe": {
          "tier": "primitive"
        }
      }
    },
    "400": {
      "$value": {
        "colorSpace": "oklch",
        "components": [
          0.78,
          0.008,
          250
        ]
      },
      "$extensions": {
        "com.c65llc.airframe": {
          "tier": "primitive"
        }
      }
    },
    "600": {
      "$value": {
        "colorSpace": "oklch",
        "components": [
          0.5,
          0.01,
          250
        ]
      },
      "$extensions": {
        "com.c65llc.airframe": {
          "tier": "primitive"
        }
      }
    },
    "900": {
      "$value": {
        "colorSpace": "oklch",
        "components": [
          0.2,
          0.01,
          250
        ]
      },
      "$extensions": {
        "com.c65llc.airframe": {
          "tier": "primitive"
        }
      }
    }
  },
  "blue": {
    "$type": "color",
    "300": {
      "$value": {
        "colorSpace": "oklch",
        "components": [
          0.75,
          0.12,
          255
        ]
      },
      "$extensions": {
        "com.c65llc.airframe": {
          "tier": "primitive"
        }
      }
    },
    "600": {
      "$value": {
        "colorSpace": "oklch",
        "components": [
          0.5,
          0.18,
          260
        ]
      },
      "$extensions": {
        "com.c65llc.airframe": {
          "tier": "primitive"
        }
      }
    }
  },
  "space": {
    "$type": "dimension",
    "1": {
      "$value": {
        "value": 4,
        "unit": "px"
      },
      "$extensions": {
        "com.c65llc.airframe": {
          "tier": "primitive"
        }
      }
    },
    "2": {
      "$value": {
        "value": 8,
        "unit": "px"
      },
      "$extensions": {
        "com.c65llc.airframe": {
          "tier": "primitive"
        }
      }
    }
  }
}
`,"../../../testdata/demo/design-system/tokens/semantic.tokens.json":`{
  "surface": {
    "$type": "color",
    "$value": "{gray.50}",
    "$description": "The page and card background.",
    "$extensions": {
      "com.c65llc.airframe": {
        "tier": "semantic",
        "modes": {
          "appearance:dark": "{gray.900}"
        }
      }
    }
  },
  "ink": {
    "$type": "color",
    "$value": "{gray.900}",
    "$description": "Body text on the surface.",
    "$extensions": {
      "com.c65llc.airframe": {
        "tier": "semantic",
        "modes": {
          "appearance:dark": "{gray.50}"
        }
      }
    }
  },
  "ink-faint": {
    "$type": "color",
    "$value": "{gray.400}",
    "$description": "Placeholder text: too faint for body text, which the contrast matrix shows.",
    "$extensions": {
      "com.c65llc.airframe": {
        "tier": "semantic",
        "modes": {
          "appearance:dark": "{gray.600}"
        }
      }
    }
  },
  "accent": {
    "$type": "color",
    "$value": "{blue.600}",
    "$description": "The brand colour, for primary actions.",
    "$extensions": {
      "com.c65llc.airframe": {
        "tier": "semantic",
        "modes": {
          "appearance:dark": "{blue.300}"
        }
      }
    }
  },
  "gap": {
    "$type": "dimension",
    "$value": "{space.2}",
    "$description": "Space between related items.",
    "$extensions": {
      "com.c65llc.airframe": {
        "tier": "semantic",
        "modes": {
          "density:compact": "{space.1}"
        }
      }
    }
  }
}
`,"../../../testdata/demo/docs/design/rulings/button.md":`---
id: button
noun: Button
status: ruled
---
The primary action: a filled button in the accent colour, with surface-coloured text.
`,"../../../testdata/demo/gantry.yaml":`version: 1
content: docs/design
platforms:
  web: {label: Web}
  apple: {label: Apple}
`,"../../../testdata/demo/web/src/app.css":`.page {
  color: var(--ink);
  background: var(--surface);
  padding: var(--gap);
}

.page input::placeholder {
  color: var(--ink-faint);
}

.page a {
  color: var(--accent);
}
`,"../../../testdata/demo/web/src/button/Button.tsx":`import { theme } from "../theme";

export const Button = ({ label }: { label: string }) => (
  <button style={{ background: "var(--button-bg)", color: "var(--button-ink)", padding: theme.space.small }}>{label}</button>
);
`,"../../../testdata/demo/web/src/generated/tokens.css":`/* GENERATED by airframe from design-system/ — do not edit. Regenerate with \`airframe build\`. */

:root {
  --accent: var(--blue-600);
  --blue-300: oklch(75% 0.12 255);
  --blue-600: oklch(50% 0.18 260);
  --button-bg: var(--accent);
  --button-ink: var(--surface);
  --gap: var(--space-2);
  --gray-400: oklch(78% 0.008 250);
  --gray-50: oklch(98% 0.004 250);
  --gray-600: oklch(50% 0.01 250);
  --gray-900: oklch(20% 0.01 250);
  --ink: var(--gray-900);
  --ink-faint: var(--gray-400);
  --space-1: 4px;
  --space-2: 8px;
  --surface: var(--gray-50);
}

:root[data-theme='dark'] {
  --accent: var(--blue-300);
  --ink: var(--gray-50);
  --ink-faint: var(--gray-600);
  --surface: var(--gray-900);
}

:root[data-density='compact'] {
  --gap: var(--space-1);
}
`}),t=`demo`,n=Object.fromEntries(Object.entries(e).map(([e,t])=>[e.slice(23),t]));export{t as EXAMPLE_NAME,n as exampleFiles};
//# sourceMappingURL=example-OM8biKUn.js.map