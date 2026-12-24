// Code generated from semantic convention specification. DO NOT EDIT.

package sigsemconv

import "go.opentelemetry.io/otel/attribute"

// Area: browser
const (
	// SigNozBrowserPageViewIDKey is the attribute Key conforming to the
	// "signoz.browser.page_view.id" semantic conventions. It represents the unique
	// identifier of the page view the telemetry belongs to.
	//
	// Type: string
	// RequirementLevel: Recommended
	// Stability: Development
	//
	// Examples: "3d1f0c5a9b7e42c886f2a4d0e71b9c35"
	// Note: A page view starts when a page loads and on each navigation to another
	// path inside it. A change of
	// only the query or the fragment stays in the same page view.
	SigNozBrowserPageViewIDKey = attribute.Key("signoz.browser.page_view.id")

	// SigNozReferrerDomainKey is the attribute Key conforming to the
	// "signoz.referrer.domain" semantic conventions. It represents the host name of
	// `signoz.referrer.url`.
	//
	// Type: string
	// RequirementLevel: Recommended
	// Stability: Development
	//
	// Examples: "news.example.com"
	SigNozReferrerDomainKey = attribute.Key("signoz.referrer.domain")

	// SigNozReferrerURLKey is the attribute Key conforming to the
	// "signoz.referrer.url" semantic conventions. It represents the URL of the page
	// on another origin that linked to the loaded page, without its query and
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
	SigNozReferrerURLKey = attribute.Key("signoz.referrer.url")
)

// SigNozBrowserPageViewID returns an attribute KeyValue conforming to the
// "signoz.browser.page_view.id" semantic conventions. It represents the unique
// identifier of the page view the telemetry belongs to.
func SigNozBrowserPageViewID(val string) attribute.KeyValue {
	return SigNozBrowserPageViewIDKey.String(val)
}

// SigNozReferrerDomain returns an attribute KeyValue conforming to the
// "signoz.referrer.domain" semantic conventions. It represents the host name of
// `signoz.referrer.url`.
func SigNozReferrerDomain(val string) attribute.KeyValue {
	return SigNozReferrerDomainKey.String(val)
}

// SigNozReferrerURL returns an attribute KeyValue conforming to the
// "signoz.referrer.url" semantic conventions. It represents the URL of the page
// on another origin that linked to the loaded page, without its query and
// fragment.
func SigNozReferrerURL(val string) attribute.KeyValue {
	return SigNozReferrerURLKey.String(val)
}

// SigNozUTM returns an attribute KeyValue conforming to the "signoz.utm"
// semantic conventions. It represents the campaign parameters of the URL the
// page was loaded with, `<key>` being the parameter name without its `utm_`
// prefix.
func SigNozUTM(key string, val string) attribute.KeyValue {
	return attribute.String("signoz.utm."+key, val)
}
