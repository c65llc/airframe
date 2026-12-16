// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package emit

// State is already reserved as a native component name. Nesting helpers there
// preserves the existing component namespace and each component's preset State.
func runtimeAssignmentModels(kotlin bool) string {
	if kotlin {
		return `    /** Shared runtime input types; component State enums remain typed presets. */
    public object State {
        /** Exactly the four authored contract types; enum and text are distinct. */
        public sealed interface Value {
            public data class BooleanValue(public val value: kotlin.Boolean) : Value
            public data class Integer(public val value: kotlin.Long) : Value
            public data class Text(public val value: kotlin.String) : Value
            public data class Enumeration(public val value: kotlin.String) : Value
        }
        /** One explicit property assignment; keep the full ordered list when resolving. */
        public data class Assignment(public val name: kotlin.String, public val value: Value)
        /** Stable machine-readable reasons, independent of message wording. */
        public enum class FailureCode(public val value: kotlin.String) {
            UnknownProperty("unknown-property"), DuplicateProperty("duplicate-property"),
            WrongType("wrong-type"), IntegerRange("integer-range"),
            BelowMinimum("below-minimum"), InvalidEnum("invalid-enum")
        }
        /** Refusal details. Fix the named assignment and retry before mutating views. */
        public class Failure(
            public val component: kotlin.String,
            public val property: kotlin.String,
            public val code: FailureCode
        ) : kotlin.IllegalArgumentException("Component $component property $property: "+code.value+"; correct the assignment against the authored contract and retry.")
    }
`
	}
	return `    /// Shared runtime inputs; component State enums remain typed presets.
    public enum State {
        /// Exactly the authored types. Use .enumeration for enum values, not .string.
        public enum Value: Swift.Sendable {
            case boolean(Swift.Bool)
            case integer(Swift.Int)
            case string(Swift.String)
            case enumeration(Swift.String)
        }
        /// One explicit property assignment. Preserve the complete ordered list.
        public struct Assignment: Swift.Sendable {
            public let name: Swift.String
            public let value: Value
            /// Creates an input, for example Assignment(name: "text", value: .string("Hello")).
            public init(name: Swift.String, value: Value) {
                self.name = name
                self.value = value
            }
        }
        /// Stable machine-readable reasons, independent of message wording.
        public enum FailureCode: Swift.String, Swift.Sendable {
            case unknownProperty = "unknown-property"
            case duplicateProperty = "duplicate-property"
            case wrongType = "wrong-type"
            case integerRange = "integer-range"
            case belowMinimum = "below-minimum"
            case invalidEnum = "invalid-enum"
        }
        /// Refusal details, safe to handle before any native view mutation.
        public struct Failure: Swift.Error, Swift.CustomStringConvertible, Swift.Sendable {
            public let component: Swift.String
            public let property: Swift.String
            public let code: FailureCode
            /// Names the refused input and its typed cause; does not retain assigned text.
            public init(component: Swift.String, property: Swift.String, code: FailureCode) {
                self.component = component
                self.property = property
                self.code = code
            }
            /// Correct the named assignment against the authored contract, then retry.
            public var description: Swift.String {
                "Component \(component) property \(property): \(code.rawValue); correct the assignment against the authored contract and retry."
            }
        }
    }
`
}
