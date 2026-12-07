# Service Down Runbook

## Alert: ServiceDown

### Description
A service has not responded to health checks for more than 30 seconds.

### Immediate Actions
1. Check service status: `kubectl get pods -l app={{ $labels.job }}`
2. Check recent logs: `kubectl logs -l app={{ $labels.job }} --tail=100`
3. Check service events: `kubectl describe pod -l app={{ $labels.job }}`
4. If pod is CrashLoopBackOff, check the exit code and error message
5. If pod is pending, check resource availability and node status

### Investigation
- Is the service crashing on startup? Check entrypoint and config
- Is the service unable to connect to dependencies (DB, Redis, Kafka)?
- Is there a network partition?
- Is the service out of memory (OOMKilled)?

### Resolution
- Restart the service: `kubectl rollout restart deployment/{{ $labels.job }}`
- Scale up if needed: `kubectl scale deployment/{{ $labels.job }} --replicas=N`
- Rollback if recent deployment: `kubectl rollout undo deployment/{{ $labels.job }}`

### Prevention
- Add liveness and readiness probes
- Implement graceful shutdown
- Add circuit breakers for external dependencies

---

# Alert: HighErrorRate

## Description
Error rate on a service is > 5% over the last 5 minutes.

### Immediate Actions
1. Check error logs: `kubectl logs -l app={{ $labels.job }} | grep "ERROR"`
2. Check recent deployments: `kubectl rollout history deployment/{{ $labels.job }}`
3. Check dependent services: curl {{ $labels.instance }}/circuit-breakers
4. Check database: connection pool usage, slow queries
5. Check Redis: memory, connection count
6. Check Kafka: consumer lag, broker health

### Investigation
- Are circuit breakers open? (check /circuit-breakers endpoint)
- Are there dependency failures causing cascading errors?
- Is there a deployment that introduced bugs?
- Is there a traffic spike causing resource exhaustion?

### Resolution
- Rollback if deployment-related: `kubectl rollout undo deployment/{{ $labels.job }}`
- Scale up if resource-related: `kubectl scale deployment/{{ $labels.job }} --replicas=N`
- Fix and redeploy if code-related

---

# Alert: CircuitBreakerOpen

## Description
Circuit breaker for a dependency is open, meaning calls to that dependency are being rejected.

### Immediate Actions
1. Check which dependency: {{ $labels.dependency }}
2. Check dependency health: curl dependency-service/health
3. Check service logs for errors related to {{ $labels.dependency }}
4. Check if the dependency is experiencing issues

### Investigation
- Is the dependency service down?
- Is the dependency slow (causing timeouts)?
- Is there a network issue between services?
- Is the circuit breaker threshold too low?

### Resolution
- Fix the dependency service
- Increase circuit breaker threshold if too sensitive
- Wait for circuit breaker to transition to half-open and test recovery

### Prevention
- Add bulkhead isolation per dependency
- Add retry logic with exponential backoff
- Add fallback responses for degraded dependencies

---

# Alert: HighLatency

## Description
p99 latency on a service is > 500ms over the last 10 minutes.

### Immediate Actions
1. Check slow queries in database logs
2. Check Redis latency
3. Check Kafka producer/consumer latency
4. Check for resource contention (CPU, memory)
5. Check for garbage collection pauses

### Investigation
- Are there slow database queries? Check pg_stat_statements
- Is the connection pool exhausted?
- Is there a downstream service causing delays?
- Is there a garbage collection issue?

### Resolution
- Optimize slow queries and add indexes
- Scale up database or add read replicas
- Add circuit breakers for slow downstream services
- Tune JVM/Go GC settings

---

# Alert: KafkaCircuitBreakerOpen

## Description
Kafka circuit breaker is open - Kafka writes are being rejected.

### Immediate Actions
1. Check Kafka broker health: `kafka-topics --describe --bootstrap-server kafka:9092`
2. Check Kafka logs: `kubectl logs -l app=kafka`
3. Check network connectivity to Kafka
4. Check if Kafka is under heavy load

### Investigation
- Is a Kafka broker down?
- Is there a network partition?
- Is Kafka disk full?
- Is the replication factor causing issues?

### Resolution
- Restart failed Kafka brokers
- Free up disk space
- Check ISR (in-sync replicas) count
- Wait for circuit breaker to transition to half-open

---

# Alert: DBConnectionPoolExhausted

## Description
Database connection pool usage is > 90%.

### Immediate Actions
1. Check connection pool stats: `SELECT * FROM pg_stat_activity;`
2. Check for long-running queries
3. Check for idle-in-transaction sessions
4. Consider increasing MaxConns or adding PgBouncer

### Investigation
- Are there long-running queries holding connections?
- Is the connection pool sized correctly?
- Is there a connection leak (connections not being released)?
- Is there a sudden traffic spike?

### Resolution
- Kill long-running queries: `SELECT pg_terminate_backend(pid) FROM pg_stat_activity WHERE state = 'idle in transaction' AND now() - query_start > interval '5 minutes';`
- Increase MaxConns or add PgBouncer
- Fix connection leaks in application code
- Scale up service instances to distribute connections

---

# Alert: RedisCircuitBreakerOpen

## Description
Redis circuit breaker is open - Redis writes are being rejected.

### Immediate Actions
1. Check Redis health: `redis-cli ping`
2. Check Redis memory: `redis-cli info memory`
3. Check Redis connections: `redis-cli info clients`
4. Check if Redis is under heavy load

### Investigation
- Is Redis down?
- Is Redis memory full causing evictions?
- Is there a network partition?
- Are there too many connections?

### Resolution
- Restart Redis if down
- Increase Redis memory or enable eviction policy
- Scale Redis cluster
- Wait for circuit breaker to transition to half-open

---

# Alert: KafkaConsumerLag

## Description
Kafka consumer lag is > 10000 messages.

### Immediate Actions
1. Check consumer group: `kafka-consumer-groups --describe --group {{ $labels.consumer_group }} --bootstrap-server kafka:9092`
2. Check consumer service health
3. Check if consumers are processing messages
4. Check for message processing errors

### Investigation
- Is the consumer service down?
- Is message processing slow?
- Is there a poison pill message?
- Is there a backlog from a previous outage?

### Resolution
- Restart consumer service
- Scale up consumer instances
- Skip problematic messages if needed
- Investigate processing errors
