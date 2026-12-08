# Linux & Networking:

**1. What happens when you execute curl against an HTTPS endpoint?**\
Ans: DNS resolution, TCP connection establishment, TLS handshake, HTTP request, server processing and response transfer.

**2. What is the difference between connection refused and connection timeout?**

Ans: Connection refused usually means an active rejection, such as a TCP reset. A timeout means the connection did not complete within the allowed time, potentially due to packet drops, routing or firewall issues.

**3. What is the difference between a listening socket and an established socket?**\
A listening socket accepts incoming connections. An established socket represents an active TCP connection between endpoints.

**4. Can a Kubernetes pod be Running but unable to serve requests?**\
Yes. The process might not be listening, readiness checks may fail, dependencies may be unavailable, or networking may be misconfigured.



---

General Points:

-   **In TCP Connection : `SYN` synchronizes sequence numbers, `FIN` closes one sending direction, and `ACK` confirms receipt. During setup, the server combines `SYN` and `ACK`. During teardown, each side sends `FIN` when it’s done**
-
    **`netstat` vs `ss`**
    -   `netstat` stands for **network statistics**. It’s the older Linux tool for viewing connections, listening ports, and routing tables.
    -   `ss` stands for **socket statistics**. It’s the modern Linux tool for inspecting sockets. It’s generally faster and shows more TCP details, such as retransmissions and round-trip time.
    -   `sudo ss -ltnp` shows **listening TCP ports and their processes**. The equivalent is `sudo netstat -ltnp`.
    -   `ss -tan` shows **all TCP sockets**, including `LISTEN` and `ESTAB`, with numeric addresses and ports.\
-
    **Kubernetes note — `Running` vs `Ready`**
    -   **`Running`** is the Pod’s lifecycle phase. A Pod can be `Running` while the app is still starting or unable to serve requests.
    -   **`Ready`** means Kubernetes considers the Pod eligible for normal Service traffic. `0/1 Running` means the Pod is running, but its one container is unready.
    -   **`1/1 Running`** can still fail real requests. For example, `/healthz` may pass while the app’s main endpoint fails, or the Service may have the wrong `targetPort`.
    -   **Quick debug:** Check readiness events with `kubectl describe pod <pod>`, then compare a request to the Pod IP with one through the Service.
-

```
 curl -o /dev/null -sS -w \
'DNS: %{time_namelookup}s\nTCP: %{time_connect}s\nTTFB: %{time_starttransfer}s\nTotal: %{time_total}s\n' \
http://localhost:8080
DNS: 0.000015s
TCP: 0.000298s
TTFB: 0.004759s
Total: 0.004805s
```

## Linux command cheat sheet

| Command | Example | What I’d say in an interview |
| --- | --- | --- |
| `ss -lntp` | `sudo ss -lntp 'sport = :8080'` | Find the TCP listener, its bind address, and its process. If I see `127.0.0.1:8080`, I know the app is listening only on loopback, which explains why a request to the Pod IP can fail. |
| `ss -tan` | `ss -tan 'dport = :443'` | Inspect TCP states with numeric addresses and ports. If outbound connections pile up in `SYN-SENT`, I check whether SYNs leave and replies return. `ESTAB` tells me the TCP handshake completed. |
| `ss -ti` | `ss -tin 'dport = :443'` | Inspect per-connection TCP details. I compare `rtt` and retransmission counters across samples. Rising RTT and retransmissions shift my investigation toward the network path. |
| `curl -v` | `curl -v --connect-timeout 3 --max-time 10 https://example.com/` | Trace DNS, TCP, TLS, and HTTP from the caller. If I get `HTTP/2 503`, I know an HTTP endpoint replied and I check proxy or application logs. If it stalls before `Connected`, I investigate connection setup. |
| `dig` | `dig example.com A` | Query DNS from the affected environment. I check the status and answer section. `NXDOMAIN` means the resolver reported the name does not exist. A query timeout sends me to resolver reachability. |
| `ip addr` | `ip addr show dev eth0` | Inspect interface state and assigned addresses. In a Pod, I check whether the expected interface is up and has the expected Pod IP, using the actual interface name. |
| `ip route` | `ip route get 192.0.2.10` | Look up the selected route to a destination. I check `dev`, `via` when present, and `src` to confirm the interface, next hop, and source IP. Substitute the affected destination IP. |
| `tcpdump` | `sudo tcpdump -nn -i any -c 30 'host 192.0.2.10 and tcp port 443'` | Observe a bounded packet capture from the affected network namespace. If I see repeated SYNs with no reply at that capture point, I compare with a capture at the destination to narrow down the loss. A RST in response to the SYN points to an active rejection. |
| `vmstat 1` | `vmstat 1 6` | Sample CPU, scheduling, memory, and I/O. I use interval rows after the first report. Sustained `r` above CPU count with low `id` suggests CPU contention. Persistent `si` or `so` points to swap activity. |
| `iostat -xz 1` | `iostat -x -z -y 1 5` | Sample extended disk stats, skipping the since-boot report and omitting inactive devices. I correlate rising `r_await` or `w_await` and `aqu-sz` with request latency. I read `%util` alongside those signals, especially for parallel devices such as NVMe. |

### Practice answer for a failing Kubernetes service

> I’d start from the affected client and use `curl -v` to see where the request fails. If DNS fails, I’d check the service name with `dig`. If TCP is refused, I’d confirm the Pod is listening on the Service’s target port and bound to the Pod IP or a wildcard address. If TCP times out, I’d check the selected route and capture the SYN and any reply. If the connection succeeds but responses are slow, I’d compare TCP RTT and retransmits with CPU and disk metrics during the same window. After mitigating, I’d rerun the request from the same client and verify that the error rate and p99 latency return to baseline.