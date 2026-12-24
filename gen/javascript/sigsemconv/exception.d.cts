//----------------------------------------------------------------------------
// Code generated from semantic convention specification. DO NOT EDIT.
//----------------------------------------------------------------------------

/**
 * Indicator that the record is a summary of the occurrences over the limit of its exception.
 *
 * @note `true` on a summary and absent otherwise. A summary has no stack trace, user or session.
 *
 * @experimental This attribute is experimental and is subject to breaking changes in minor releases of `sigsemconv`.
 */
export declare const ATTR_SIGNOZ_EXCEPTION_CAPPED: 'signoz.exception.capped';

/**
 * The files in the stack trace of the exception that have a debug ID, as the stack trace names them.
 *
 * @example ["https://shop.example.com/assets/widget-842.js", "https://shop.example.com/assets/boot-330.js"]
 *
 * @note Has the same length and order as `signoz.exception.debug_ids`.
 *
 * An application with one symbol file for the whole build uses the upstream `app.build_id` instead.
 *
 * @experimental This attribute is experimental and is subject to breaking changes in minor releases of `sigsemconv`.
 */
export declare const ATTR_SIGNOZ_EXCEPTION_DEBUG_FILES: 'signoz.exception.debug_files';

/**
 * The debug IDs of the files in `signoz.exception.debug_files`.
 *
 * @example ["7826879d-c493-4517-a805-2fca78cf62b0", "2310fcf1-ac6e-4dea-9a86-4882ca497d42"]
 *
 * @note A debug ID identifies one build of a file, and is the same in the file and in its source map. For
 * JavaScript it is a lowercase UUID. Other languages have other formats, such as the build ID of a native
 * library.
 *
 * @experimental This attribute is experimental and is subject to breaking changes in minor releases of `sigsemconv`.
 */
export declare const ATTR_SIGNOZ_EXCEPTION_DEBUG_IDS: 'signoz.exception.debug_ids';

/**
 * The list of values the application chose to group the exception by.
 *
 * @example ["payment-declined", "card"]
 *
 * @note Exceptions of a service with the same values in the same order are occurrences of one exception.
 *
 * @experimental This attribute is experimental and is subject to breaking changes in minor releases of `sigsemconv`.
 */
export declare const ATTR_SIGNOZ_EXCEPTION_FINGERPRINT: 'signoz.exception.fingerprint';

/**
 * The mechanism that captured the exception.
 *
 * @example window.onerror
 * @example manual
 *
 * @note An application can set a value of its own for the exceptions it reports.
 *
 * @experimental This attribute is experimental and is subject to breaking changes in minor releases of `sigsemconv`.
 */
export declare const ATTR_SIGNOZ_EXCEPTION_MECHANISM: 'signoz.exception.mechanism';

/**
 * Enum value "manual" for attribute {@link ATTR_SIGNOZ_EXCEPTION_MECHANISM}.
 *
 * The application reported the exception.
 *
 * @experimental This enum value is experimental and is subject to breaking changes in minor releases of `sigsemconv`.
 */
export declare const SIGNOZ_EXCEPTION_MECHANISM_VALUE_MANUAL: "manual";

/**
 * Enum value "react.error-boundary" for attribute {@link ATTR_SIGNOZ_EXCEPTION_MECHANISM}.
 *
 * An error that a React error boundary caught.
 *
 * @experimental This enum value is experimental and is subject to breaking changes in minor releases of `sigsemconv`.
 */
export declare const SIGNOZ_EXCEPTION_MECHANISM_VALUE_REACT_ERROR_BOUNDARY: "react.error-boundary";

/**
 * Enum value "react.root-handler" for attribute {@link ATTR_SIGNOZ_EXCEPTION_MECHANISM}.
 *
 * An error that reached an error handler of a React root.
 *
 * @experimental This enum value is experimental and is subject to breaking changes in minor releases of `sigsemconv`.
 */
export declare const SIGNOZ_EXCEPTION_MECHANISM_VALUE_REACT_ROOT_HANDLER: "react.root-handler";

/**
 * Enum value "window.onerror" for attribute {@link ATTR_SIGNOZ_EXCEPTION_MECHANISM}.
 *
 * An uncaught error in a browser page.
 *
 * @experimental This enum value is experimental and is subject to breaking changes in minor releases of `sigsemconv`.
 */
export declare const SIGNOZ_EXCEPTION_MECHANISM_VALUE_WINDOW_ONERROR: "window.onerror";

/**
 * Enum value "window.unhandledrejection" for attribute {@link ATTR_SIGNOZ_EXCEPTION_MECHANISM}.
 *
 * A promise rejection that a browser page did not handle.
 *
 * @experimental This enum value is experimental and is subject to breaking changes in minor releases of `sigsemconv`.
 */
export declare const SIGNOZ_EXCEPTION_MECHANISM_VALUE_WINDOW_UNHANDLEDREJECTION: "window.unhandledrejection";

/**
 * The number of occurrences of a repeating exception that one record stands for.
 *
 * @example 42
 *
 * @note Includes the occurrence on the record itself. A record without this attribute stands for one occurrence.
 *
 * @experimental This attribute is experimental and is subject to breaking changes in minor releases of `sigsemconv`.
 */
export declare const ATTR_SIGNOZ_EXCEPTION_REPEAT_COUNT: 'signoz.exception.repeat_count';

/**
 * The component stack that React reports for the exception, starting at the component that threw.
 *
 * @example
 * at PriceTag (https://shop.example.com/assets/index-DYXezIOu.js:9:55780)
 * at Cart (https://shop.example.com/assets/index-DYXezIOu.js:9:56012)
 *
 * @experimental This attribute is experimental and is subject to breaking changes in minor releases of `sigsemconv`.
 */
export declare const ATTR_SIGNOZ_REACT_COMPONENT_STACK: 'signoz.react.component_stack';

/**
 * Indicator that no frame in the stack trace of the exception comes from the application's own code.
 *
 * @note Absent when the origin of the frames is unknown.
 *
 * @experimental This attribute is experimental and is subject to breaking changes in minor releases of `sigsemconv`.
 */
export declare const ATTR_SIGNOZ_THIRD_PARTY: 'signoz.third_party';
