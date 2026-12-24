# Code generated from semantic convention specification. DO NOT EDIT.

from typing import Final

SIGNOZ_EXCEPTION_CAPPED: Final = "signoz.exception.capped"
"""
Indicator that the record is a summary of the occurrences over the limit of its exception.
Note: `true` on a summary and absent otherwise. A summary has no stack trace, user or session.
"""

SIGNOZ_EXCEPTION_DEBUG_FILES: Final = "signoz.exception.debug_files"
"""
The files in the stack trace of the exception that have a debug ID, as the stack trace names them.
Note: Has the same length and order as `signoz.exception.debug_ids`.

An application with one symbol file for the whole build uses the upstream `app.build_id` instead.
"""

SIGNOZ_EXCEPTION_DEBUG_IDS: Final = "signoz.exception.debug_ids"
"""
The debug IDs of the files in `signoz.exception.debug_files`.
Note: A debug ID identifies one build of a file, and is the same in the file and in its source map. For
JavaScript it is a lowercase UUID. Other languages have other formats, such as the build ID of a native
library.
"""

SIGNOZ_EXCEPTION_FINGERPRINT: Final = "signoz.exception.fingerprint"
"""
The list of values the application chose to group the exception by.
Note: Exceptions of a service with the same values in the same order are occurrences of one exception.
"""

SIGNOZ_EXCEPTION_MECHANISM: Final = "signoz.exception.mechanism"
"""
The mechanism that captured the exception.
Note: Any value is valid. Known values:

- `manual`: the application reported the exception.
- `window.onerror`: an uncaught error in a browser page.
- `window.unhandledrejection`: a promise rejection that a browser page did not handle.
- `react.error-boundary`: an error that a React error boundary caught.
- `react.root-handler`: an error that reached an error handler of a React root.
"""

SIGNOZ_EXCEPTION_REPEAT_COUNT: Final = "signoz.exception.repeat_count"
"""
The number of occurrences of a repeating exception that one record stands for.
Note: Includes the occurrence on the record itself. A record without this attribute stands for one occurrence.
"""

SIGNOZ_REACT_COMPONENT_STACK: Final = "signoz.react.component_stack"
"""
The component stack that React reports for the exception, starting at the component that threw.
"""

SIGNOZ_THIRD_PARTY: Final = "signoz.third_party"
"""
Indicator that no frame in the stack trace of the exception comes from the application's own code.
Note: Absent when the origin of the frames is unknown.
"""
