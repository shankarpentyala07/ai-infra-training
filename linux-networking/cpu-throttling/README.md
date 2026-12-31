# Linux & Networking — Lesson 02: CPU Throttling

## Key concepts

- **Namespaces:** Isolate process views of system resources.
- **Cgroups:** Account for and control resource consumption.
- **CPU scheduling:** Determines which runnable thread executes on a CPU.
- **CPU requests:** Influence Kubernetes placement and relative CPU shares under contention.
- **CPU limits:** Enforce CPU consumption through Linux cgroup quotas.
- **CPU throttling:** Temporarily prevents tasks from executing when their CPU quota is exhausted.

## CPU quota and period

1000 millicores = 1 CPU. The commonly used enforcement period is 100 ms; it is configurable, not a fixed property of Linux VMs.

CPU quota = (CPU millicores / 1000) × enforcement period.

| CPU limit | CPU quota per 100 ms |
|---|---:|
| 200m | 20 ms |
| 500m | 50 ms |
| 1000m | 100 ms |
| 2000m | 200 ms |
| 8000m | 800 ms |

CPU time is cumulative across threads and CPU cores, not wall-clock time or a guaranteed scheduling slot. Two threads running on two CPUs for 100 ms consume 200 ms of CPU time.

When throttled, a thread preserves its execution state and becomes eligible to resume when quota is replenished. Throttling does not inherently restart a process or retry a request. A client timeout may independently trigger a retry.

For example, a single thread needing 60 ms of CPU work under a 200m limit could complete in 220 ms (60 ms execution plus 160 ms waiting), assuming a fresh quota, continuous demand and no competing tasks.

## CPU utilization vs load average

- CPU utilization measures how busy CPUs are.
- Linux load average measures the average number of runnable tasks and tasks in uninterruptible sleep.
- Low node CPU utilization does not rule out container-level CPU throttling.

## Practical experiment

Deployed a CPU-intensive BusyBox container in a three-node KIND cluster. The workload continuously executes a shell loop. Tested CPU limits of 200m and 1000m with a 100m request.

### Reproduce

Use the existing KIND cluster or create one with `kind create cluster --name ai-lab --config kind-config.yaml`. Check your Kubernetes context before applying.

Set `limits.cpu` in `cpu-throttle.yaml` to 200m for the first run (the committed manifest currently uses 1000m).

```bash
kubectl apply -f cpu-throttle.yaml
kubectl wait --for=condition=Ready pod/cpu-throttle --timeout=120s
kubectl exec cpu-throttle -- cat /sys/fs/cgroup/cpu.max
kubectl exec cpu-throttle -- cat /sys/fs/cgroup/cpu.stat
```

Change the limit to 1000m, delete and recreate the pod, and repeat the measurements. For future comparisons, sample counters over equal intervals and use deltas.

```bash
kubectl delete pod cpu-throttle
kubectl apply -f cpu-throttle.yaml
kubectl wait --for=condition=Ready pod/cpu-throttle --timeout=120s
kubectl exec cpu-throttle -- cat /sys/fs/cgroup/cpu.max
kubectl exec cpu-throttle -- cat /sys/fs/cgroup/cpu.stat
# Clean up after collecting results
kubectl delete pod cpu-throttle
```

### Actual results

| Metric | 200m | 1000m |
|---|---:|---:|
| CPU quota | 20 ms | 100 ms |
| CPU period | 100 ms | 100 ms |
| nr_periods | 980 | 57 |
| nr_throttled | 979 | 11 |
| usage_usec | 19595110 | 5642906 |
| throttled_usec | 50085061 | 14260 |
| Throttled periods | 99.90% | 19.30% |
| Accounted throttled time per period | 51.11 ms | 0.25 ms |

Increasing the CPU limit reduced average accounted throttled time per period by approximately 99.51% in these samples.

The experiments ran for different durations, so normalized metrics were used. Application request latency was not measured directly. The exact cause of residual throttling at 1000m cannot be established from these counters alone.

## Troubleshooting commands

- `kubectl get nodes`
- `kubectl describe pod cpu-throttle`
- `kubectl top pod` (requires Metrics Server or equivalent metrics API)
- `kubectl exec cpu-throttle -- cat /sys/fs/cgroup/cpu.max`
- `kubectl exec cpu-throttle -- cat /sys/fs/cgroup/cpu.stat`
- `top`
- `uptime`
- `vmstat 1`

## Important metrics

- `nr_periods`: Number of CPU enforcement periods.
- `nr_throttled`: Number of periods in which throttling occurred.
- `throttled_usec`: Accumulated kernel-accounted throttling duration in microseconds, not necessarily wall-clock waiting time of an individual request.
- `usage_usec`: Total consumed CPU time in microseconds.

Throttling percentage = delta(nr_throttled) / delta(nr_periods) × 100, when the denominator is positive.

Throttling percentage does not represent the percentage of CPU time lost. Correlate frequency and duration with application performance.

## AI infrastructure relevance

CPU throttling can delay tokenization, request preparation and batching, starving GPUs of work. Possible symptoms include high P99 inference latency, low GPU utilization, growing request queues, timeouts and retry amplification.

## Production troubleshooting approach

1. Check application latency, throughput and queue depth.
2. Compare node CPU utilization with container CPU usage and throttling.
3. Inspect CPU requests, limits and cgroup metrics.
4. Test an increased CPU limit on a canary.
5. Verify latency, throughput, GPU utilization and throttling improvements.
6. Right-size resources and evaluate queue-based autoscaling.

KEDA/HPA can scale workloads (avoid competing HPAs on the same workload). Karpenter can provision additional nodes when scheduling capacity is insufficient.

## Interview takeaway

A container can experience severe CPU throttling even when the underlying node has idle CPU capacity. CPU availability does not override cgroup CPU limits.
