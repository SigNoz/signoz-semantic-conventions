# Code generated from semantic convention specification. DO NOT EDIT.

from typing import Final

CONNECTOR_ID: Final = "connector_id"
"""
The identifier of the meter connector instance that produced the metric.
Note: A UUID assigned when the connector instance is created.
"""

SIGNOZ_IO_WORKLOAD: Final = "signoz.io/workload"
"""
The SigNoz workload a Kubernetes node is dedicated to.
Note: The value of the node's `signoz.io/workload` label.

Known values: `clickhouse`, `redpanda`, `consumers`, `zookeeper`,
`gateway`, `signoz`.
"""

SIGNOZ_METRIC_REDUCED: Final = "signoz.metric.reduced"
"""
Indicator that the data points are in a series that a metric reduction rule created.
Note: Set to `true` on the indexed data points of reduced series and absent
on the others. Meter attributes are recorded as strings, so the value
is the string `"true"`.
"""
