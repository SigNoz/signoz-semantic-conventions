//----------------------------------------------------------------------------
// Code generated from semantic convention specification. DO NOT EDIT.
//----------------------------------------------------------------------------

'use strict';

Object.defineProperty(exports, '__esModule', { value: true });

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
exports.ATTR_SIGNOZ_BROWSER_PAGE_VIEW_ID = 'signoz.browser.page_view.id';

/**
 * The host name of `signoz.referrer.url`.
 *
 * @example news.example.com
 *
 * @experimental This attribute is experimental and is subject to breaking changes in minor releases of `sigsemconv`.
 */
exports.ATTR_SIGNOZ_REFERRER_DOMAIN = 'signoz.referrer.domain';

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
exports.ATTR_SIGNOZ_REFERRER_URL = 'signoz.referrer.url';

/**
 * The campaign parameters of the URL the page was loaded with, `<key>` being the parameter name without its `utm_` prefix.
 *
 * @example newsletter
 * @example spring_sale
 *
 * @note Known keys: `source`, `medium`, `campaign`, `term` and `content`. For example, `utm_source=newsletter`
 * is `signoz.utm.source` with the value `newsletter`.
 *
 * @experimental This attribute is experimental and is subject to breaking changes in minor releases of `sigsemconv`.
 */
exports.ATTR_SIGNOZ_UTM = (key) => `signoz.utm.${key}`;
