# Code generated from semantic convention specification. DO NOT EDIT.

from enum import Enum
from typing import Final

SIGNOZ_WEB_BROWSER_PAGE_VIEW_ID: Final = "signoz.web.browser.page_view.id"
"""
The unique identifier of the page view the telemetry belongs to.
Note: A page view starts when a page loads and on each navigation to another path inside it. A change of
only the query or the fragment stays in the same page view.
"""

SIGNOZ_WEB_CSP_BLOCKED_URI: Final = "signoz.web.csp.blocked_uri"
"""
The resource that the Content Security Policy blocked.
Note: A URL, or a word such as `inline`, `eval` or `data` for a resource without one.

> [!WARNING]
> The query of the URL can hold credentials or personal data.
"""

SIGNOZ_WEB_CSP_DISPOSITION: Final = "signoz.web.csp.disposition"
"""
The disposition of the Content Security Policy that was violated.
"""

SIGNOZ_WEB_CSP_EFFECTIVE_DIRECTIVE: Final = "signoz.web.csp.effective_directive"
"""
The directive of the Content Security Policy that was violated.
"""

SIGNOZ_WEB_CSP_LINE_NUMBER: Final = "signoz.web.csp.line_number"
"""
The line in `signoz.web.csp.source_file` that caused the violation.
"""

SIGNOZ_WEB_CSP_SOURCE_FILE: Final = "signoz.web.csp.source_file"
"""
The URL of the page or script that caused the violation.
"""

SIGNOZ_WEB_EXCEPTION_CAPPED: Final = "signoz.web.exception.capped"
"""
Indicator that the record is a summary of the occurrences over the limit of its exception.
Note: `true` on a summary and absent otherwise. A summary has no stack trace, user or session.
"""

SIGNOZ_WEB_EXCEPTION_DEBUG_FILES: Final = "signoz.web.exception.debug_files"
"""
The files in the stack trace of the exception that have a debug ID, as the stack trace names them.
Note: Has the same length and order as `signoz.web.exception.debug_ids`.

An application with one symbol file for the whole build uses the upstream `app.build_id` instead.
"""

SIGNOZ_WEB_EXCEPTION_DEBUG_IDS: Final = "signoz.web.exception.debug_ids"
"""
The debug IDs of the files in `signoz.web.exception.debug_files`.
Note: A debug ID identifies one build of a file, and is the same in the file and in its source map. For
JavaScript it is a lowercase UUID. Other languages have other formats, such as the build ID of a native
library.
"""

SIGNOZ_WEB_EXCEPTION_DIGEST: Final = "signoz.web.exception.digest"
"""
The digest that a framework gives an exception on the server and sends to the browser in place of its message.
Note: The same exception has the same digest in the browser and on the server.
"""

SIGNOZ_WEB_EXCEPTION_FINGERPRINT: Final = "signoz.web.exception.fingerprint"
"""
The list of values the application chose to group the exception by.
Note: Exceptions of a service with the same values in the same order are occurrences of one exception.
"""

SIGNOZ_WEB_EXCEPTION_MECHANISM: Final = "signoz.web.exception.mechanism"
"""
The mechanism that captured the exception.
Note: Any value is valid. Known values:

- `manual`: the application reported the exception.
- `window.onerror`: an uncaught error in a browser page.
- `window.unhandledrejection`: a promise rejection that a browser page did not handle.
- `resource.error`: a script, stylesheet or image that failed to load.
- `csp.violation`: a violation of a Content Security Policy.
- `fetch`: a failed request made with `fetch`.
- `xhr`: a failed request made with `XMLHttpRequest`.
- `react.error-boundary`: an error that a React error boundary caught.
- `react.root-handler`: an error that reached an error handler of a React root.
- `nextjs.error-page`: an error that a Next.js error page showed.
"""

SIGNOZ_WEB_EXCEPTION_REPEAT_COUNT: Final = "signoz.web.exception.repeat_count"
"""
The number of occurrences of a repeating exception that one record stands for.
Note: Includes the occurrence on the record itself. A record without this attribute stands for one occurrence.
"""

SIGNOZ_WEB_NEXTJS_ROUTE_TYPE: Final = "signoz.web.nextjs.route_type"
"""
The type of Next.js handler that failed.
Note: Known values: `render`, `route`, `action`, `proxy` and `middleware`.
"""

SIGNOZ_WEB_REACT_COMPONENT_STACK: Final = "signoz.web.react.component_stack"
"""
The component stack that React reports for the exception, starting at the component that threw.
"""

SIGNOZ_WEB_REFERRER_DOMAIN: Final = "signoz.web.referrer.domain"
"""
The host name of `signoz.web.referrer.url`.
"""

SIGNOZ_WEB_REFERRER_URL: Final = "signoz.web.referrer.url"
"""
The URL of the page on another origin that linked to the loaded page, without its query and fragment.
Note: Holds only the origin when the referrer policy of the other site hides the path.

> [!WARNING]
> The path can hold identifiers from the other site.
"""

SIGNOZ_WEB_RESOURCE_ELEMENT: Final = "signoz.web.resource.element"
"""
The name of the HTML element whose resource failed to load.
"""

SIGNOZ_WEB_THIRD_PARTY: Final = "signoz.web.third_party"
"""
Indicator that no frame in the stack trace of the exception comes from the application's own code.
Note: Absent when the origin of the frames is unknown.
"""

SIGNOZ_WEB_USER_AGENT_DEVICE_TYPE: Final = "signoz.web.user_agent.device.type"
"""
The type of device that the user agent describes.
Note: Absent when the user agent does not tell the type.
"""

SIGNOZ_WEB_UTM_TEMPLATE: Final = "signoz.web.utm"
"""
The campaign parameters of the URL the page was loaded with, `<key>` being the parameter name without its `utm_` prefix.
Note: Known keys: `source`, `medium`, `campaign`, `term` and `content`. For example, `utm_source=newsletter`
is `signoz.web.utm.source` with the value `newsletter`.
"""


class SigNozWebCspDispositionValues(Enum):
    ENFORCE = "enforce"
    """The policy blocks what violates it."""
    REPORT = "report"
    """The policy only reports what violates it."""


class SigNozWebUserAgentDeviceTypeValues(Enum):
    MOBILE = "mobile"
    """A phone."""
    TABLET = "tablet"
    """A tablet."""
    DESKTOP = "desktop"
    """A desktop or laptop computer."""
    TV = "tv"
    """A television, or a device connected to one."""
    BOT = "bot"
    """An automated client, such as a crawler."""
