// Code generated from semantic convention specification. DO NOT EDIT.

package sigsemconv

import "go.opentelemetry.io/otel/attribute"

// Area: web
const (
	// SigNozWebBrowserPageViewIDKey is the attribute Key conforming to the
	// "signoz.web.browser.page_view.id" semantic conventions. It represents the
	// unique identifier of the page view the telemetry belongs to.
	//
	// Type: string
	// RequirementLevel: Recommended
	// Stability: Development
	//
	// Examples: "3d1f0c5a9b7e42c886f2a4d0e71b9c35"
	// Note: A page view starts when a page loads and on each navigation to another
	// path inside it. A change of
	// only the query or the fragment stays in the same page view.
	SigNozWebBrowserPageViewIDKey = attribute.Key("signoz.web.browser.page_view.id")

	// SigNozWebCSPBlockedURIKey is the attribute Key conforming to the
	// "signoz.web.csp.blocked_uri" semantic conventions. It represents the resource
	// that the Content Security Policy blocked.
	//
	// Type: string
	// RequirementLevel: Recommended
	// Stability: Development
	//
	// Examples: "https://cdn.example.com/widget.js", "inline"
	// Note: A URL, or a word such as `inline`, `eval` or `data` for a resource
	// without one.
	//
	// > [!WARNING]
	// > The query of the URL can hold credentials or personal data.
	SigNozWebCSPBlockedURIKey = attribute.Key("signoz.web.csp.blocked_uri")

	// SigNozWebCSPDispositionKey is the attribute Key conforming to the
	// "signoz.web.csp.disposition" semantic conventions. It represents the
	// disposition of the Content Security Policy that was violated.
	//
	// Type: Enum
	// RequirementLevel: Recommended
	// Stability: Development
	//
	// Examples: "enforce"
	SigNozWebCSPDispositionKey = attribute.Key("signoz.web.csp.disposition")

	// SigNozWebCSPEffectiveDirectiveKey is the attribute Key conforming to the
	// "signoz.web.csp.effective_directive" semantic conventions. It represents the
	// directive of the Content Security Policy that was violated.
	//
	// Type: string
	// RequirementLevel: Recommended
	// Stability: Development
	//
	// Examples: "script-src-elem", "connect-src"
	SigNozWebCSPEffectiveDirectiveKey = attribute.Key("signoz.web.csp.effective_directive")

	// SigNozWebCSPLineNumberKey is the attribute Key conforming to the
	// "signoz.web.csp.line_number" semantic conventions. It represents the line in
	// `signoz.web.csp.source_file` that caused the violation.
	//
	// Type: int
	// RequirementLevel: Recommended
	// Stability: Development
	//
	// Examples: 42
	SigNozWebCSPLineNumberKey = attribute.Key("signoz.web.csp.line_number")

	// SigNozWebCSPSourceFileKey is the attribute Key conforming to the
	// "signoz.web.csp.source_file" semantic conventions. It represents the URL of
	// the page or script that caused the violation.
	//
	// Type: string
	// RequirementLevel: Recommended
	// Stability: Development
	//
	// Examples: "https://shop.example.com/assets/index-DYXezIOu.js"
	SigNozWebCSPSourceFileKey = attribute.Key("signoz.web.csp.source_file")

	// SigNozWebExceptionCappedKey is the attribute Key conforming to the
	// "signoz.web.exception.capped" semantic conventions. It represents the
	// indicator that the record is a summary of the occurrences over the limit of
	// its exception.
	//
	// Type: boolean
	// RequirementLevel: Recommended
	// Stability: Development
	//
	// Examples:
	// Note: `true` on a summary and absent otherwise. A summary has no stack trace,
	// user or session.
	SigNozWebExceptionCappedKey = attribute.Key("signoz.web.exception.capped")

	// SigNozWebExceptionDebugFilesKey is the attribute Key conforming to the
	// "signoz.web.exception.debug_files" semantic conventions. It represents the
	// files in the stack trace of the exception that have a debug ID, as the stack
	// trace names them.
	//
	// Type: string[]
	// RequirementLevel: Recommended
	// Stability: Development
	//
	// Examples: "https://shop.example.com/assets/widget-842.js",
	// "https://shop.example.com/assets/boot-330.js"
	// Note: Has the same length and order as `signoz.web.exception.debug_ids`.
	//
	// An application with one symbol file for the whole build uses the upstream
	// `app.build_id` instead.
	SigNozWebExceptionDebugFilesKey = attribute.Key("signoz.web.exception.debug_files")

	// SigNozWebExceptionDebugIDsKey is the attribute Key conforming to the
	// "signoz.web.exception.debug_ids" semantic conventions. It represents the
	// debug IDs of the files in `signoz.web.exception.debug_files`.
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
	SigNozWebExceptionDebugIDsKey = attribute.Key("signoz.web.exception.debug_ids")

	// SigNozWebExceptionDigestKey is the attribute Key conforming to the
	// "signoz.web.exception.digest" semantic conventions. It represents the digest
	// that a framework gives an exception on the server and sends to the browser in
	// place of its message.
	//
	// Type: string
	// RequirementLevel: Recommended
	// Stability: Development
	//
	// Examples: "1325769147"
	// Note: The same exception has the same digest in the browser and on the
	// server.
	SigNozWebExceptionDigestKey = attribute.Key("signoz.web.exception.digest")

	// SigNozWebExceptionFingerprintKey is the attribute Key conforming to the
	// "signoz.web.exception.fingerprint" semantic conventions. It represents the
	// list of values the application chose to group the exception by.
	//
	// Type: string[]
	// RequirementLevel: Recommended
	// Stability: Development
	//
	// Examples: "payment-declined", "card"
	// Note: Exceptions of a service with the same values in the same order are
	// occurrences of one exception.
	SigNozWebExceptionFingerprintKey = attribute.Key("signoz.web.exception.fingerprint")

	// SigNozWebExceptionMechanismKey is the attribute Key conforming to the
	// "signoz.web.exception.mechanism" semantic conventions. It represents the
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
	//   - `resource.error`: a script, stylesheet or image that failed to load.
	//   - `csp.violation`: a violation of a Content Security Policy.
	//   - `fetch`: a failed request made with `fetch`.
	//   - `xhr`: a failed request made with `XMLHttpRequest`.
	//   - `react.error-boundary`: an error that a React error boundary caught.
	//   - `react.root-handler`: an error that reached an error handler of a React
	//     root.
	//   - `nextjs.error-page`: an error that a Next.js error page showed.
	SigNozWebExceptionMechanismKey = attribute.Key("signoz.web.exception.mechanism")

	// SigNozWebExceptionRepeatCountKey is the attribute Key conforming to the
	// "signoz.web.exception.repeat_count" semantic conventions. It represents the
	// number of occurrences of a repeating exception that one record stands for.
	//
	// Type: int
	// RequirementLevel: Recommended
	// Stability: Development
	//
	// Examples: 42
	// Note: Includes the occurrence on the record itself. A record without this
	// attribute stands for one occurrence.
	SigNozWebExceptionRepeatCountKey = attribute.Key("signoz.web.exception.repeat_count")

	// SigNozWebNextjsRouteTypeKey is the attribute Key conforming to the
	// "signoz.web.nextjs.route_type" semantic conventions. It represents the type
	// of Next.js handler that failed.
	//
	// Type: string
	// RequirementLevel: Recommended
	// Stability: Development
	//
	// Examples: "render", "action"
	// Note: Known values: `render`, `route`, `action`, `proxy` and `middleware`.
	SigNozWebNextjsRouteTypeKey = attribute.Key("signoz.web.nextjs.route_type")

	// SigNozWebReactComponentStackKey is the attribute Key conforming to the
	// "signoz.web.react.component_stack" semantic conventions. It represents the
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
	SigNozWebReactComponentStackKey = attribute.Key("signoz.web.react.component_stack")

	// SigNozWebReferrerDomainKey is the attribute Key conforming to the
	// "signoz.web.referrer.domain" semantic conventions. It represents the host
	// name of `signoz.web.referrer.url`.
	//
	// Type: string
	// RequirementLevel: Recommended
	// Stability: Development
	//
	// Examples: "news.example.com"
	SigNozWebReferrerDomainKey = attribute.Key("signoz.web.referrer.domain")

	// SigNozWebReferrerURLKey is the attribute Key conforming to the
	// "signoz.web.referrer.url" semantic conventions. It represents the URL of the
	// page on another origin that linked to the loaded page, without its query and
	// fragment.
	//
	// Type: string
	// RequirementLevel: Recommended
	// Stability: Development
	//
	// Examples: "https://news.example.com/articles/launch",
	// "https://search.example.com/"
	// Note: Holds only the origin when the referrer policy of the other site hides
	// the path.
	//
	// > [!WARNING]
	// > The path can hold identifiers from the other site.
	SigNozWebReferrerURLKey = attribute.Key("signoz.web.referrer.url")

	// SigNozWebResourceElementKey is the attribute Key conforming to the
	// "signoz.web.resource.element" semantic conventions. It represents the name of
	// the HTML element whose resource failed to load.
	//
	// Type: string
	// RequirementLevel: Recommended
	// Stability: Development
	//
	// Examples: "script", "link", "img"
	SigNozWebResourceElementKey = attribute.Key("signoz.web.resource.element")

	// SigNozWebThirdPartyKey is the attribute Key conforming to the
	// "signoz.web.third_party" semantic conventions. It represents the indicator
	// that no frame in the stack trace of the exception comes from the
	// application's own code.
	//
	// Type: boolean
	// RequirementLevel: Recommended
	// Stability: Development
	//
	// Examples:
	// Note: Absent when the origin of the frames is unknown.
	SigNozWebThirdPartyKey = attribute.Key("signoz.web.third_party")

	// SigNozWebUserAgentDeviceTypeKey is the attribute Key conforming to the
	// "signoz.web.user_agent.device.type" semantic conventions. It represents the
	// type of device that the user agent describes.
	//
	// Type: Enum
	// RequirementLevel: Recommended
	// Stability: Development
	//
	// Examples: "mobile", "desktop"
	// Note: Absent when the user agent does not tell the type.
	SigNozWebUserAgentDeviceTypeKey = attribute.Key("signoz.web.user_agent.device.type")
)

// SigNozWebBrowserPageViewID returns an attribute KeyValue conforming to the
// "signoz.web.browser.page_view.id" semantic conventions. It represents the
// unique identifier of the page view the telemetry belongs to.
func SigNozWebBrowserPageViewID(val string) attribute.KeyValue {
	return SigNozWebBrowserPageViewIDKey.String(val)
}

// SigNozWebCSPBlockedURI returns an attribute KeyValue conforming to the
// "signoz.web.csp.blocked_uri" semantic conventions. It represents the resource
// that the Content Security Policy blocked.
func SigNozWebCSPBlockedURI(val string) attribute.KeyValue {
	return SigNozWebCSPBlockedURIKey.String(val)
}

// SigNozWebCSPEffectiveDirective returns an attribute KeyValue conforming to the
// "signoz.web.csp.effective_directive" semantic conventions. It represents the
// directive of the Content Security Policy that was violated.
func SigNozWebCSPEffectiveDirective(val string) attribute.KeyValue {
	return SigNozWebCSPEffectiveDirectiveKey.String(val)
}

// SigNozWebCSPLineNumber returns an attribute KeyValue conforming to the
// "signoz.web.csp.line_number" semantic conventions. It represents the line in
// `signoz.web.csp.source_file` that caused the violation.
func SigNozWebCSPLineNumber(val int) attribute.KeyValue {
	return SigNozWebCSPLineNumberKey.Int(val)
}

// SigNozWebCSPSourceFile returns an attribute KeyValue conforming to the
// "signoz.web.csp.source_file" semantic conventions. It represents the URL of
// the page or script that caused the violation.
func SigNozWebCSPSourceFile(val string) attribute.KeyValue {
	return SigNozWebCSPSourceFileKey.String(val)
}

// SigNozWebExceptionCapped returns an attribute KeyValue conforming to the
// "signoz.web.exception.capped" semantic conventions. It represents the
// indicator that the record is a summary of the occurrences over the limit of
// its exception.
func SigNozWebExceptionCapped(val bool) attribute.KeyValue {
	return SigNozWebExceptionCappedKey.Bool(val)
}

// SigNozWebExceptionDebugFiles returns an attribute KeyValue conforming to the
// "signoz.web.exception.debug_files" semantic conventions. It represents the
// files in the stack trace of the exception that have a debug ID, as the stack
// trace names them.
func SigNozWebExceptionDebugFiles(val ...string) attribute.KeyValue {
	return SigNozWebExceptionDebugFilesKey.StringSlice(val)
}

// SigNozWebExceptionDebugIDs returns an attribute KeyValue conforming to the
// "signoz.web.exception.debug_ids" semantic conventions. It represents the debug
// IDs of the files in `signoz.web.exception.debug_files`.
func SigNozWebExceptionDebugIDs(val ...string) attribute.KeyValue {
	return SigNozWebExceptionDebugIDsKey.StringSlice(val)
}

// SigNozWebExceptionDigest returns an attribute KeyValue conforming to the
// "signoz.web.exception.digest" semantic conventions. It represents the digest
// that a framework gives an exception on the server and sends to the browser in
// place of its message.
func SigNozWebExceptionDigest(val string) attribute.KeyValue {
	return SigNozWebExceptionDigestKey.String(val)
}

// SigNozWebExceptionFingerprint returns an attribute KeyValue conforming to the
// "signoz.web.exception.fingerprint" semantic conventions. It represents the
// list of values the application chose to group the exception by.
func SigNozWebExceptionFingerprint(val ...string) attribute.KeyValue {
	return SigNozWebExceptionFingerprintKey.StringSlice(val)
}

// SigNozWebExceptionMechanism returns an attribute KeyValue conforming to the
// "signoz.web.exception.mechanism" semantic conventions. It represents the
// mechanism that captured the exception.
func SigNozWebExceptionMechanism(val string) attribute.KeyValue {
	return SigNozWebExceptionMechanismKey.String(val)
}

// SigNozWebExceptionRepeatCount returns an attribute KeyValue conforming to the
// "signoz.web.exception.repeat_count" semantic conventions. It represents the
// number of occurrences of a repeating exception that one record stands for.
func SigNozWebExceptionRepeatCount(val int) attribute.KeyValue {
	return SigNozWebExceptionRepeatCountKey.Int(val)
}

// SigNozWebNextjsRouteType returns an attribute KeyValue conforming to the
// "signoz.web.nextjs.route_type" semantic conventions. It represents the type of
// Next.js handler that failed.
func SigNozWebNextjsRouteType(val string) attribute.KeyValue {
	return SigNozWebNextjsRouteTypeKey.String(val)
}

// SigNozWebReactComponentStack returns an attribute KeyValue conforming to the
// "signoz.web.react.component_stack" semantic conventions. It represents the
// component stack that React reports for the exception, starting at the
// component that threw.
func SigNozWebReactComponentStack(val string) attribute.KeyValue {
	return SigNozWebReactComponentStackKey.String(val)
}

// SigNozWebReferrerDomain returns an attribute KeyValue conforming to the
// "signoz.web.referrer.domain" semantic conventions. It represents the host name
// of `signoz.web.referrer.url`.
func SigNozWebReferrerDomain(val string) attribute.KeyValue {
	return SigNozWebReferrerDomainKey.String(val)
}

// SigNozWebReferrerURL returns an attribute KeyValue conforming to the
// "signoz.web.referrer.url" semantic conventions. It represents the URL of the
// page on another origin that linked to the loaded page, without its query and
// fragment.
func SigNozWebReferrerURL(val string) attribute.KeyValue {
	return SigNozWebReferrerURLKey.String(val)
}

// SigNozWebResourceElement returns an attribute KeyValue conforming to the
// "signoz.web.resource.element" semantic conventions. It represents the name of
// the HTML element whose resource failed to load.
func SigNozWebResourceElement(val string) attribute.KeyValue {
	return SigNozWebResourceElementKey.String(val)
}

// SigNozWebThirdParty returns an attribute KeyValue conforming to the
// "signoz.web.third_party" semantic conventions. It represents the indicator
// that no frame in the stack trace of the exception comes from the application's
// own code.
func SigNozWebThirdParty(val bool) attribute.KeyValue {
	return SigNozWebThirdPartyKey.Bool(val)
}

// SigNozWebUTM returns an attribute KeyValue conforming to the "signoz.web.utm"
// semantic conventions. It represents the campaign parameters of the URL the
// page was loaded with, `<key>` being the parameter name without its `utm_`
// prefix.
func SigNozWebUTM(key string, val string) attribute.KeyValue {
	return attribute.String("signoz.web.utm."+key, val)
}

// Enum values for signoz.web.csp.disposition
var (
	// The policy blocks what violates it.
	//
	// Stability: development
	SigNozWebCSPDispositionEnforce = SigNozWebCSPDispositionKey.String("enforce")
	// The policy only reports what violates it.
	//
	// Stability: development
	SigNozWebCSPDispositionReport = SigNozWebCSPDispositionKey.String("report")
)

// Enum values for signoz.web.user_agent.device.type
var (
	// A phone.
	//
	// Stability: development
	SigNozWebUserAgentDeviceTypeMobile = SigNozWebUserAgentDeviceTypeKey.String("mobile")
	// A tablet.
	//
	// Stability: development
	SigNozWebUserAgentDeviceTypeTablet = SigNozWebUserAgentDeviceTypeKey.String("tablet")
	// A desktop or laptop computer.
	//
	// Stability: development
	SigNozWebUserAgentDeviceTypeDesktop = SigNozWebUserAgentDeviceTypeKey.String("desktop")
	// A television, or a device connected to one.
	//
	// Stability: development
	SigNozWebUserAgentDeviceTypeTv = SigNozWebUserAgentDeviceTypeKey.String("tv")
	// An automated client, such as a crawler.
	//
	// Stability: development
	SigNozWebUserAgentDeviceTypeBot = SigNozWebUserAgentDeviceTypeKey.String("bot")
)
