# Code generated from semantic convention specification. DO NOT EDIT.

from typing import Final

SIGNOZ_BROWSER_PAGE_VIEW_ID: Final = "signoz.browser.page_view.id"
"""
The unique identifier of the page view the telemetry belongs to.
Note: A page view starts when a page loads and on each navigation to another path inside it. A change of
only the query or the fragment stays in the same page view.
"""

SIGNOZ_REFERRER_DOMAIN: Final = "signoz.referrer.domain"
"""
The host name of `signoz.referrer.url`.
"""

SIGNOZ_REFERRER_URL: Final = "signoz.referrer.url"
"""
The URL of the page on another origin that linked to the loaded page, without its query and fragment.
Note: Holds only the origin when the referrer policy of the other site hides the path.

> [!WARNING]
> The path can hold identifiers from the other site.
"""

SIGNOZ_UTM_TEMPLATE: Final = "signoz.utm"
"""
The campaign parameters of the URL the page was loaded with, `<key>` being the parameter name without its `utm_` prefix.
Note: Known keys: `source`, `medium`, `campaign`, `term` and `content`. For example, `utm_source=newsletter`
is `signoz.utm.source` with the value `newsletter`.
"""
