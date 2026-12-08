# Kafka JAAS Configuration

This directory contains JAAS (Java Authentication and Authorization Service) configuration files for Kafka SSL/SASL authentication.

## Files

- `kafka_server_jaas.conf` - Server-side JAAS config for Kafka brokers
- `client.properties` - Client properties for kafka-topics, kafka-console-producer, etc.

## Authentication Methods

### SSL Mutual Authentication
- Used for inter-broker communication
- Requires keystore and truststore with valid certificates
- Configured via `KAFKA_SSL_*` environment variables

### SASL/SCRAM-SHA-512
- Used for client authentication
- Credentials stored in ZooKeeper or external auth system
- Configured via `KAFKA_SASL_*` environment variables

## Environment Variables

The following Vault secrets are required:

```
VAULT_KAFKA_KEYSTORE_PASSWORD     # Keystore password
VAULT_KAFKA_KEY_PASSWORD          # Key password
VAULT_KAFKA_TRUSTSTORE_PASSWORD   # Truststore password
VAULT_KAFKA_SERVER_PASSWORD       # Kafka server SASL password
VAULT_KAFKA_SASL_PASSWORD         # Client SASL password
VAULT_KAFKA_ADMIN_PASSWORD        # Admin client SASL password
VAULT_ZK_KEYSTORE_PASSWORD        # ZooKeeper keystore password
VAULT_ZK_TRUSTSTORE_PASSWORD      # ZooKeeper truststore password
VAULT_ZK_SERVER_PASSWORD          # ZooKeeper server password
VAULT_ZK_CLIENT_PASSWORD          # ZooKeeper client password
VAULT_CC_PASSWORD                 # Cruise Control password
```

## Certificate Generation

For production, generate certificates using:

```bash
# Generate CA
keytool -genkeypair -alias ca -keyalg RSA -keysize 2048 -validity 365 \
  -keystore ca.keystore.jks -storepass changeit -dname "CN=Kafka CA"

# Export CA cert
keytool -exportcert -alias ca -keystore ca.keystore.jks -storepass changeit -file ca.crt

# Generate broker keystore
keytool -genkeypair -alias kafka-1 -keyalg RSA -keysize 2048 -validity 365 \
  -keystore kafka-1.keystore.jks -storepass changeit -dname "CN=kafka-1"

# Create CSR
keytool -certreq -alias kafka-1 -keystore kafka-1.keystore.jks -storepass changeit -file kafka-1.csr

# Sign with CA
keytool -gencert -alias ca -keystore ca.keystore.jks -storepass changeit \
  -infile kafka-1.csr -outfile kafka-1-signed.crt -validity 365

# Import CA and signed cert
keytool -importcert -alias ca -keystore kafka-1.keystore.jks -storepass changeit -file ca.crt -noprompt
keytool -importcert -alias kafka-1 -keystore kafka-1.keystore.jks -storepass changeit -file kafka-1-signed.crt

# Create truststore
keytool -importcert -alias ca -keystore kafka.truststore.jks -storepass changeit -file ca.crt -noprompt
```