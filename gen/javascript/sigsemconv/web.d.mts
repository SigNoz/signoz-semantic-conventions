//----------------------------------------------------------------------------
// Code generated from semantic convention specification. DO NOT EDIT.
//----------------------------------------------------------------------------

/**
 * The unique identifier of the page view the telemetry belongs to.
 *
 * @example 3d1f0c5a9b7e42c886f2a4d0e71b9c35
 *
 * @note A page view starts when a page loads and on each navigation to another path inside it. A change of
 * only the query or the fragment stays in the same page view.
 *
 * @experimental This attribute is experimental and is subject to breaking changes in minor releases of `sigsemconv`.
 */
export declare const ATTR_SIGNOZ_WEB_BROWSER_PAGE_VIEW_ID: 'signoz.web.browser.page_view.id';

/**
 * The resource that the Content Security Policy blocked.
 *
 * @example https://cdn.example.com/widget.js
 * @example inline
 *
 * @note A URL, or a word such as `inline`, `eval` or `data` for a resource without one.
 *
 * > [!WARNING]
 * > The query of the URL can hold credentials or personal data.
 *
 * @experimental This attribute is experimental and is subject to breaking changes in minor releases of `sigsemconv`.
 */
export declare const ATTR_SIGNOZ_WEB_CSP_BLOCKED_URI: 'signoz.web.csp.blocked_uri';

/**
 * The disposition of the Content Security Policy that was violated.
 *
 * @example enforce
 *
 * @experimental This attribute is experimental and is subject to breaking changes in minor releases of `sigsemconv`.
 */
export declare const ATTR_SIGNOZ_WEB_CSP_DISPOSITION: 'signoz.web.csp.disposition';

/**
 * Enum value "enforce" for attribute {@link ATTR_SIGNOZ_WEB_CSP_DISPOSITION}.
 *
 * The policy blocks what violates it.
 *
 * @experimental This enum value is experimental and is subject to breaking changes in minor releases of `sigsemconv`.
 */
export declare const SIGNOZ_WEB_CSP_DISPOSITION_VALUE_ENFORCE: "enforce";

/**
 * Enum value "report" for attribute {@link ATTR_SIGNOZ_WEB_CSP_DISPOSITION}.
 *
 * The policy only reports what violates it.
 *
 * @experimental This enum value is experimental and is subject to breaking changes in minor releases of `sigsemconv`.
 */
export declare const SIGNOZ_WEB_CSP_DISPOSITION_VALUE_REPORT: "report";

/**
 * The directive of the Content Security Policy that was violated.
 *
 * @example script-src-elem
 * @example connect-src
 *
 * @experimental This attribute is experimental and is subject to breaking changes in minor releases of `sigsemconv`.
 */
export declare const ATTR_SIGNOZ_WEB_CSP_EFFECTIVE_DIRECTIVE: 'signoz.web.csp.effective_directive';

/**
 * The line in `signoz.web.csp.source_file` that caused the violation.
 *
 * @example 42
 *
 * @experimental This attribute is experimental and is subject to breaking changes in minor releases of `sigsemconv`.
 */
export declare const ATTR_SIGNOZ_WEB_CSP_LINE_NUMBER: 'signoz.web.csp.line_number';

/**
 * The URL of the page or script that caused the violation.
 *
 * @example https://shop.example.com/assets/index-DYXezIOu.js
 *
 * @experimental This attribute is experimental and is subject to breaking changes in minor releases of `sigsemconv`.
 */
export declare const ATTR_SIGNOZ_WEB_CSP_SOURCE_FILE: 'signoz.web.csp.source_file';

/**
 * Indicator that the record is a summary of the occurrences over the limit of its exception.
 *
 * @note `true` on a summary and absent otherwise. A summary has no stack trace, user or session.
 *
 * @experimental This attribute is experimental and is subject to breaking changes in minor releases of `sigsemconv`.
 */
export declare const ATTR_SIGNOZ_WEB_EXCEPTION_CAPPED: 'signoz.web.exception.capped';

/**
 * The files in the stack trace of the exception that have a debug ID, as the stack trace names them.
 *
 * @example ["https://shop.example.com/assets/widget-842.js", "https://shop.example.com/assets/boot-330.js"]
 *
 * @note Has the same length and order as `signoz.web.exception.debug_ids`.
 *
 * An application with one symbol file for the whole build uses the upstream `app.build_id` instead.
 *
 * @experimental This attribute is experimental and is subject to breaking changes in minor releases of `sigsemconv`.
 */
export declare const ATTR_SIGNOZ_WEB_EXCEPTION_DEBUG_FILES: 'signoz.web.exception.debug_files';

/**
 * The debug IDs of the files in `signoz.web.exception.debug_files`.
 *
 * @example ["7826879d-c493-4517-a805-2fca78cf62b0", "2310fcf1-ac6e-4dea-9a86-4882ca497d42"]
 *
 * @note A debug ID identifies one build of a file, and is the same in the file and in its source map. For
 * JavaScript it is a lowercase UUID. Other languages have other formats, such as the build ID of a native
 * library.
 *
 * @experimental This attribute is experimental and is subject to breaking changes in minor releases of `sigsemconv`.
 */
export declare const ATTR_SIGNOZ_WEB_EXCEPTION_DEBUG_IDS: 'signoz.web.exception.debug_ids';

/**
 * The digest that a framework gives an exception on the server and sends to the browser in place of its message.
 *
 * @example 1325769147
 *
 * @note The same exception has the same digest in the browser and on the server.
 *
 * @experimental This attribute is experimental and is subject to breaking changes in minor releases of `sigsemconv`.
 */
export declare const ATTR_SIGNOZ_WEB_EXCEPTION_DIGEST: 'signoz.web.exception.digest';

/**
 * The list of values the application chose to group the exception by.
 *
 * @example ["payment-declined", "card"]
 *
 * @note Exceptions of a service with the same values in the same order are occurrences of one exception.
 *
 * @experimental This attribute is experimental and is subject to breaking changes in minor releases of `sigsemconv`.
 */
export declare const ATTR_SIGNOZ_WEB_EXCEPTION_FINGERPRINT: 'signoz.web.exception.fingerprint';

/**
 * The mechanism that captured the exception.
 *
 * @example manual
 * @example window.onerror
 * @example react.error-boundary
 *
 * @note Any value is valid. Known values:
 *
 *   - `manual`: the application reported the exception.
 *   - `window.onerror`: an uncaught error in a browser page.
 *   - `window.unhandledrejection`: a promise rejection that a browser page did not handle.
 *   - `resource.error`: a script, stylesheet or image that failed to load.
 *   - `csp.violation`: a violation of a Content Security Policy.
 *   - `fetch`: a failed request made with `fetch`.
 *   - `xhr`: a failed request made with `XMLHttpRequest`.
 *   - `react.error-boundary`: an error that a React error boundary caught.
 *   - `react.root-handler`: an error that reached an error handler of a React root.
 *   - `nextjs.error-page`: an error that a Next.js error page showed.
 *
 * @experimental This attribute is experimental and is subject to breaking changes in minor releases of `sigsemconv`.
 */
export declare const ATTR_SIGNOZ_WEB_EXCEPTION_MECHANISM: 'signoz.web.exception.mechanism';

/**
 * The number of occurrences of a repeating exception that one record stands for.
 *
 * @example 42
 *
 * @note Includes the occurrence on the record itself. A record without this attribute stands for one occurrence.
 *
 * @experimental This attribute is experimental and is subject to breaking changes in minor releases of `sigsemconv`.
 */
export declare const ATTR_SIGNOZ_WEB_EXCEPTION_REPEAT_COUNT: 'signoz.web.exception.repeat_count';

/**
 * The type of Next.js handler that failed.
 *
 * @example render
 * @example action
 *
 * @note Known values: `render`, `route`, `action`, `proxy` and `middleware`.
 *
 * @experimental This attribute is experimental and is subject to breaking changes in minor releases of `sigsemconv`.
 */
export declare const ATTR_SIGNOZ_WEB_NEXTJS_ROUTE_TYPE: 'signoz.web.nextjs.route_type';

/**
 * The component stack that React reports for the exception, starting at the component that threw.
 *
 * @example
 * at PriceTag (https://shop.example.com/assets/index-DYXezIOu.js:9:55780)
 * at Cart (https://shop.example.com/assets/index-DYXezIOu.js:9:56012)
 *
 * @experimental This attribute is experimental and is subject to breaking changes in minor releases of `sigsemconv`.
 */
export declare const ATTR_SIGNOZ_WEB_REACT_COMPONENT_STACK: 'signoz.web.react.component_stack';

/**
 * The host name of `signoz.web.referrer.url`.
 *
 * @example news.example.com
 *
 * @experimental This attribute is experimental and is subject to breaking changes in minor releases of `sigsemconv`.
 */
export declare const ATTR_SIGNOZ_WEB_REFERRER_DOMAIN: 'signoz.web.referrer.domain';

/**
 * The URL of the page on another origin that linked to the loaded page, without its query and fragment.
 *
 * @example https://news.example.com/articles/launch
 * @example https://search.example.com/
 *
 * @note Holds only the origin when the referrer policy of the other site hides the path.
 *
 * > [!WARNING]
 * > The path can hold identifiers from the other site.
 *
 * @experimental This attribute is experimental and is subject to breaking changes in minor releases of `sigsemconv`.
 */
export declare const ATTR_SIGNOZ_WEB_REFERRER_URL: 'signoz.web.referrer.url';

/**
 * The name of the HTML element whose resource failed to load.
 *
 * @example script
 * @example link
 * @example img
 *
 * @experimental This attribute is experimental and is subject to breaking changes in minor releases of `sigsemconv`.
 */
export declare const ATTR_SIGNOZ_WEB_RESOURCE_ELEMENT: 'signoz.web.resource.element';

/**
 * Indicator that no frame in the stack trace of the exception comes from the application's own code.
 *
 * @note Absent when the origin of the frames is unknown.
 *
 * @experimental This attribute is experimental and is subject to breaking changes in minor releases of `sigsemconv`.
 */
export declare const ATTR_SIGNOZ_WEB_THIRD_PARTY: 'signoz.web.third_party';

/**
 * The type of device that the user agent describes.
 *
 * @example mobile
 * @example desktop
 *
 * @note Absent when the user agent does not tell the type.
 *
 * @experimental This attribute is experimental and is subject to breaking changes in minor releases of `sigsemconv`.
 */
export declare const ATTR_SIGNOZ_WEB_USER_AGENT_DEVICE_TYPE: 'signoz.web.user_agent.device.type';

/**
 * Enum value "bot" for attribute {@link ATTR_SIGNOZ_WEB_USER_AGENT_DEVICE_TYPE}.
 *
 * An automated client, such as a crawler.
 *
 * @experimental This enum value is experimental and is subject to breaking changes in minor releases of `sigsemconv`.
 */
export declare const SIGNOZ_WEB_USER_AGENT_DEVICE_TYPE_VALUE_BOT: "bot";

/**
 * Enum value "desktop" for attribute {@link ATTR_SIGNOZ_WEB_USER_AGENT_DEVICE_TYPE}.
 *
 * A desktop or laptop computer.
 *
 * @experimental This enum value is experimental and is subject to breaking changes in minor releases of `sigsemconv`.
 */
export declare const SIGNOZ_WEB_USER_AGENT_DEVICE_TYPE_VALUE_DESKTOP: "desktop";

/**
 * Enum value "mobile" for attribute {@link ATTR_SIGNOZ_WEB_USER_AGENT_DEVICE_TYPE}.
 *
 * A phone.
 *
 * @experimental This enum value is experimental and is subject to breaking changes in minor releases of `sigsemconv`.
 */
export declare const SIGNOZ_WEB_USER_AGENT_DEVICE_TYPE_VALUE_MOBILE: "mobile";

/**
 * Enum value "tablet" for attribute {@link ATTR_SIGNOZ_WEB_USER_AGENT_DEVICE_TYPE}.
 *
 * A tablet.
 *
 * @experimental This enum value is experimental and is subject to breaking changes in minor releases of `sigsemconv`.
 */
export declare const SIGNOZ_WEB_USER_AGENT_DEVICE_TYPE_VALUE_TABLET: "tablet";

/**
 * Enum value "tv" for attribute {@link ATTR_SIGNOZ_WEB_USER_AGENT_DEVICE_TYPE}.
 *
 * A television, or a device connected to one.
 *
 * @experimental This enum value is experimental and is subject to breaking changes in minor releases of `sigsemconv`.
 */
export declare const SIGNOZ_WEB_USER_AGENT_DEVICE_TYPE_VALUE_TV: "tv";

/**
 * The campaign parameters of the URL the page was loaded with, `<key>` being the parameter name without its `utm_` prefix.
 *
 * @example newsletter
 * @example spring_sale
 *
 * @note Known keys: `source`, `medium`, `campaign`, `term` and `content`. For example, `utm_source=newsletter`
 * is `signoz.web.utm.source` with the value `newsletter`.
 *
 * @experimental This attribute is experimental and is subject to breaking changes in minor releases of `sigsemconv`.
 */
export declare const ATTR_SIGNOZ_WEB_UTM: (key: string) => string;
