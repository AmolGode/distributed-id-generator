from prometheus_client import Counter, Histogram

payment_requests_total = Counter(
    "payment_requests_total",
    "Total payment requests",
    ["status"]
)

payment_latency = Histogram(
    "payment_latency_seconds",
    "Payment API latency"
)
