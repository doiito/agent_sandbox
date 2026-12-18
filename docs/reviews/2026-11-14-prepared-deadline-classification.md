# Prepared job deadline classification review

The immutable rc89 catalog task failed at its original 500 ms OSv timeout check. Invocation `7d2423d4f56c4317b6feb02b5b643d63` completed without replay and retained its failure. Audit job `d4f63d4b05e0cf005e45fc6e` was claimed cold at 465 ms and completed as `protocol_error`; its cleanup time is included in the reported 675 ms duration. Evidence is in `results/2026-11-14-osv-input-candidate/catalog-r1-failure/`.

The shared prepared execution path classifies timeouts using only `ctx.Err()`. The real vsock connection also has the same absolute deadline installed on its socket. A socket deadline can become observable before the context timer callback runs, leaving a brief nil `Err()` and a transport error. This is an inference from the failure and code and must be reproduced before claiming a fix.

Use a real pipe deadline and a parent context whose cancellation notification is deliberately delayed to reproduce that ordering deterministically. Exercise the actual prepared cold manager, ownership and cleanup. Also retain early transport timeout and truncated-result cases as protocol failures and explicit caller cancellation as cancellation.

The correction should consult the absolute context deadline when no context error has yet become observable. It must preserve an already observed cancellation, never extend the deadline, retry a job or accept a late result. Apply the same predicate to failed acquisition and completed exchange within the shared prepared job path. Guest code, kernel, manifests, allocator and pool policy need no change.

A product correction creates a new candidate. Preserve rc89's accepted input checks and failed catalog task as component and regression evidence; do not silently relabel them as new-candidate acceptance. Freeze the correction, run appropriate focused/race checks and one canonical CI, build both offline architectures, verify ARM with no NIC and run same-candidate functional and final performance gates. Warm limits remain p50/p95/p99 5/9/13 ms. K8s and ARM KVM remain deferred under the user's instructions.
