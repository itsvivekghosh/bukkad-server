# Phase 19: Production Cutover - Strangler-Fig Traffic Switching & Java Decommission

## Overview

This phase implements the strangler-fig pattern to gradually shift traffic from Java Spring Boot services to Go Fiber services, then decommission the Java services entirely.

## Strategy: Strangler-Fig Pattern

### Phase 19.1: Shadow Traffic (0% → 25%)
Route a small percentage of traffic to Go services while keeping Java as primary. Monitor error rates and latency.

```
Traffic Split: Java 99% → Go 1%
Duration: 1 week
Criteria: Error rate < 0.1%, latency p99 within 10% of Java baseline
```

### Phase 19.2: Gradual Traffic Shift (25% → 75%)

```
Traffic Split: Java 75% → Go 25% → Java 50% → Go 50% → Java 25% → Go 75%
Duration: 2 weeks (1 week per 25% increment)
Criteria: Error rate < 0.5%, latency p99 within 5% of Java baseline
```

### Phase 19.3: Full Cutover (75% → 100%)

```
Traffic Split: Java 25% → Go 75% → Java 0% → Go 100%
Duration: 1 week
Criteria: Zero errors, latency parity achieved
```

### Phase 19.4: Java Decommission (100% → 0%)

```
Action: Decommission all Java Spring Boot services
Actions:
- Stop Java services
- Remove Java source code
- Decommission Java infrastructure
- Archive Java source code
```

## Gateway Traffic Splitting Implementation

The gateway service can be configured to route traffic based on weights. Example route configuration:

```go
// gateway/internal/router/router.go
type WeightedRoute struct {
    Path    string
    Method  string
    Upstream string // "identity-go" or "identity-java"
    Weight  int    // 0-100
}

var routeTable = []Route{
    {Path: "/api/v1/auth/*", Method: "GET", Upstream: "identity-go", Weight: 100},
    {Path: "/api/v1/restaurants", Method: "GET", Upstream: "catalog-go", Weight: 100},
    // ... etc
}
```

## Rollback Plan

If error rate > 1% or latency p99 > 20% above Java baseline:
1. Immediately route 100% traffic back to Java services
2. Investigate root cause
3. Fix issues in Go services
4. Resume cutover after fix verification

## Rollback Triggers

| Metric | Threshold | Action |
|--------|-----------|--------|
| Error rate | > 1% | Immediate rollback to Java |
| Latency p99 | > 20% above Java baseline | Immediate rollback |
| Error rate | > 5% | Immediate circuit breaker activation |
| Error rate | > 10% | Emergency cutover to Java |

## Rollback Procedure

1. Update gateway route weights to 100% Java
2. Verify all traffic routing to Java
3. Investigate Go service issues
4. Fix and redeploy Go services
5. Re-attempt cutover after fix verification

## Decommission Checklist

- [ ] All traffic routed to Go services (100%)
- [ ] Java services stopped
- [ ] Java source code archived
- <|open|>argument key="data" value="[{"type": "text", "text": "Java databases decommissioned (after data migration verification)"}]