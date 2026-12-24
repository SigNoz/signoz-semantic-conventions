// Code generated from semantic convention specification. DO NOT EDIT.

package sigsemconv

import "go.opentelemetry.io/otel/attribute"

// Area: exception
const (
	// SigNozExceptionCappedKey is the attribute Key conforming to the
	// "signoz.exception.capped" semantic conventions. It represents the indicator
	// that the record is a summary of the occurrences over the limit of its
	// exception.
	//
	// Type: boolean
	// RequirementLevel: Recommended
	// Stability: Development
	//
	// Examples:
	// Note: `true` on a summary and absent otherwise. A summary has no stack trace,
	// user or session.
	SigNozExceptionCappedKey = attribute.Key("signoz.exception.capped")

	// SigNozExceptionDebugFilesKey is the attribute Key conforming to the
	// "signoz.exception.debug_files" semantic conventions. It represents the files
	// in the stack trace of the exception that have a debug ID, as the stack trace
	// names them.
	//
	// Type: string[]
	// RequirementLevel: Recommended
	// Stability: Development
	//
	// Examples: "https://shop.example.com/assets/widget-842.js",
	// "https://shop.example.com/assets/boot-330.js"
	// Note: Has the same length and order as `signoz.exception.debug_ids`.
	//
	// An application with one symbol file for the whole build uses the upstream
	// `app.build_id` instead.
	SigNozExceptionDebugFilesKey = attribute.Key("signoz.exception.debug_files")

	// SigNozExceptionDebugIDsKey is the attribute Key conforming to the
	// "signoz.exception.debug_ids" semantic conventions. It represents the debug
	// IDs of the files in `signoz.exception.debug_files`.
	//
	// Type: string[]
	// RequirementLevel: Recommended
	// Stability: Development
	//
	// Examples: "7826879d-c493-4517-a805-2fca78cf62b0",
	// "2310fcf1-ac6e-4dea-9a86-4882ca497d42"
	// Note: A debug ID identifies one build of a file, and is the same in the file
	// and in its source map. For
	// JavaScript it is a lowercase UUID. Other languages have other formats, such
	// as the build ID of a native
	// library.
	SigNozExceptionDebugIDsKey = attribute.Key("signoz.exception.debug_ids")

	// SigNozExceptionFingerprintKey is the attribute Key conforming to the
	// "signoz.exception.fingerprint" semantic conventions. It represents the list
	// of values the application chose to group the exception by.
	//
	// Type: string[]
	// RequirementLevel: Recommended
	// Stability: Development
	//
	// Examples: "payment-declined", "card"
	// Note: Exceptions of a service with the same values in the same order are
	// occurrences of one exception.
	SigNozExceptionFingerprintKey = attribute.Key("signoz.exception.fingerprint")

	// SigNozExceptionMechanismKey is the attribute Key conforming to the
	// "signoz.exception.mechanism" semantic conventions. It represents the
	// mechanism that captured the exception.
	//
	// Type: string
	// RequirementLevel: Recommended
	// Stability: Development
	//
	// Examples: "manual", "window.onerror", "react.error-boundary"
	// Note: Any value is valid. Known values:
	//
	//   - `manual`: the application reported the exception.
	//   - `window.onerror`: an uncaught error in a browser page.
	//   - `window.unhandledrejection`: a promise rejection that a browser page did
	//     not handle.
	//   - `react.error-boundary`: an error that a React error boundary caught.
	//   - `react.root-handler`: an error that reached an error handler of a React
	//     root.
	SigNozExceptionMechanismKey = attribute.Key("signoz.exception.mechanism")

	// SigNozExceptionRepeatCountKey is the attribute Key conforming to the
	// "signoz.exception.repeat_count" semantic conventions. It represents the
	// number of occurrences of a repeating exception that one record stands for.
	//
	// Type: int
	// RequirementLevel: Recommended
	// Stability: Development
	//
	// Examples: 42
	// Note: Includes the occurrence on the record itself. A record without this
	// attribute stands for one occurrence.
	SigNozExceptionRepeatCountKey = attribute.Key("signoz.exception.repeat_count")

	// SigNozReactComponentStackKey is the attribute Key conforming to the
	// "signoz.react.component_stack" semantic conventions. It represents the
	// component stack that React reports for the exception, starting at the
	// component that threw.
	//
	// Type: string
	// RequirementLevel: Recommended
	// Stability: Development
	//
	// Examples: "\n at PriceTag
	// (https://shop.example.com/assets/index-DYXezIOu.js:9:55780)\n at Cart
	// (https://shop.example.com/assets/index-DYXezIOu.js:9:56012)"
	SigNozReactComponentStackKey = attribute.Key("signoz.react.component_stack")

	// SigNozThirdPartyKey is the attribute Key conforming to the
	// "signoz.third_party" semantic conventions. It represents the indicator that
	// no frame in the stack trace of the exception comes from the application's own
	// code.
	//
	// Type: boolean
	// RequirementLevel: Recommended
	// Stability: Development
	//
	// Examples:
	// Note: Absent when the origin of the frames is unknown.
	SigNozThirdPartyKey = attribute.Key("signoz.third_party")
)

// SigNozExceptionCapped returns an attribute KeyValue conforming to the
// "signoz.exception.capped" semantic conventions. It represents the indicator
// that the record is a summary of the occurrences over the limit of its
// exception.
func SigNozExceptionCapped(val bool) attribute.KeyValue {
	return SigNozExceptionCappedKey.Bool(val)
}

// SigNozExceptionDebugFiles returns an attribute KeyValue conforming to the
// "signoz.exception.debug_files" semantic conventions. It represents the files
// in the stack trace of the exception that have a debug ID, as the stack trace
// names them.
func SigNozExceptionDebugFiles(val ...string) attribute.KeyValue {
	return SigNozExceptionDebugFilesKey.StringSlice(val)
}

// SigNozExceptionDebugIDs returns an attribute KeyValue conforming to the
// "signoz.exception.debug_ids" semantic conventions. It represents the debug IDs
// of the files in `signoz.exception.debug_files`.
func SigNozExceptionDebugIDs(val ...string) attribute.KeyValue {
	return SigNozExceptionDebugIDsKey.StringSlice(val)
}

// SigNozExceptionFingerprint returns an attribute KeyValue conforming to the
// "signoz.exception.fingerprint" semantic conventions. It represents the list of
// values the application chose to group the exception by.
func SigNozExceptionFingerprint(val ...string) attribute.KeyValue {
	return SigNozExceptionFingerprintKey.StringSlice(val)
}

// SigNozExceptionMechanism returns an attribute KeyValue conforming to the
// "signoz.exception.mechanism" semantic conventions. It represents the mechanism
// that captured the exception.
func SigNozExceptionMechanism(val string) attribute.KeyValue {
	return SigNozExceptionMechanismKey.String(val)
}

// SigNozExceptionRepeatCount returns an attribute KeyValue conforming to the
// "signoz.exception.repeat_count" semantic conventions. It represents the number
// of occurrences of a repeating exception that one record stands for.
func SigNozExceptionRepeatCount(val int) attribute.KeyValue {
	return SigNozExceptionRepeatCountKey.Int(val)
}

// SigNozReactComponentStack returns an attribute KeyValue conforming to the
// "signoz.react.component_stack" semantic conventions. It represents the
// component stack that React reports for the exception, starting at the
// component that threw.
func SigNozReactComponentStack(val string) attribute.KeyValue {
	return SigNozReactComponentStackKey.String(val)
}

// SigNozThirdParty returns an attribute KeyValue conforming to the
// "signoz.third_party" semantic conventions. It represents the indicator that no
// frame in the stack trace of the exception comes from the application's own
// code.
func SigNozThirdParty(val bool) attribute.KeyValue {
	return SigNozThirdPartyKey.Bool(val)
}
