module com.bhukkad/platform-lib

go 1.26.4

require (
	github.com/aws/aws-sdk-go-v2 v1.48.1
	github.com/aws/aws-sdk-go-v2/config v1.33.21
	github.com/aws/aws-sdk-go-v2/credentials v1.21.3
	github.com/aws/aws-sdk-go-v2/service/cloudwatch v1.76.1
	github.com/aws/aws-sdk-go-v2/service/dynamodb v1.74.1
	github.com/aws/aws-sdk-go-v2/service/eventbridge v1.55.12
	github.com/aws/aws-sdk-go-v2/service/kinesis v1.58.1
	github.com/aws/aws-sdk-go-v2/service/lambda v1.118.0
	github.com/aws/aws-sdk-go-v2/service/s3 v1.116.0
	github.com/aws/aws-sdk-go-v2/service/secretsmanager v1.51.0
	github.com/aws/aws-sdk-go-v2/service/sns v1.48.0
	github.com/aws/aws-sdk-go-v2/service/sqs v1.53.0
	github.com/aws/aws-sdk-go-v2/service/ssm v1.84.1
	github.com/gofiber/fiber/v2 v2.52.16
	github.com/golang-jwt/jwt/v5 v5.3.1
	github.com/lib/pq v1.12.3
	github.com/redis/go-redis/v9 v9.24.0
	github.com/segmentio/kafka-go v0.4.51
	github.com/sony/gobreaker v1.0.0
	golang.org/x/crypto v0.59.0
	google.golang.org/grpc v1.85.0
	gopkg.in/yaml.v3 v3.0.1
)

require (
	github.com/andybalholm/brotli v1.1.0 // indirect
	github.com/aws/aws-sdk-go-v2/aws/protocol/eventstream v1.7.28 // indirect
	github.com/aws/aws-sdk-go-v2/feature/ec2/imds v1.20.9 // indirect
	github.com/aws/aws-sdk-go-v2/internal/configsources v1.5.13 // indirect
	github.com/aws/aws-sdk-go-v2/internal/endpoints/v2 v2.8.13 // indirect
	github.com/aws/aws-sdk-go-v2/internal/v4a v1.5.13 // indirect
	github.com/aws/aws-sdk-go-v2/service/applicationautoscaling v1.51.13 // indirect
	github.com/aws/aws-sdk-go-v2/service/athena v1.68.1 // indirect
	github.com/aws/aws-sdk-go-v2/service/backup v1.71.1 // indirect
	github.com/aws/aws-sdk-go-v2/service/cloudformation v1.86.1 // indirect
	github.com/aws/aws-sdk-go-v2/service/cloudfront v1.78.1 // indirect
	github.com/aws/aws-sdk-go-v2/service/cloudtrail v1.65.13 // indirect
	github.com/aws/aws-sdk-go-v2/service/cloudwatchlogs v1.92.3 // indirect
	github.com/aws/aws-sdk-go-v2/service/cognitoidentityprovider v1.80.1 // indirect
	github.com/aws/aws-sdk-go-v2/service/comprehend v1.50.1 // indirect
	github.com/aws/aws-sdk-go-v2/service/configservice v1.76.1 // indirect
	github.com/aws/aws-sdk-go-v2/service/dax v1.38.16 // indirect
	github.com/aws/aws-sdk-go-v2/service/ec2 v1.350.1 // indirect
	github.com/aws/aws-sdk-go-v2/service/ecs v1.106.1 // indirect
	github.com/aws/aws-sdk-go-v2/service/eks v1.105.7 // indirect
	github.com/aws/aws-sdk-go-v2/service/elasticache v1.66.1 // indirect
	github.com/aws/aws-sdk-go-v2/service/firehose v1.52.13 // indirect
	github.com/aws/aws-sdk-go-v2/service/glue v1.177.1 // indirect
	github.com/aws/aws-sdk-go-v2/service/guardduty v1.102.1 // indirect
	github.com/aws/aws-sdk-go-v2/service/iam v1.68.1 // indirect
	github.com/aws/aws-sdk-go-v2/service/internal/accept-encoding v1.13.26 // indirect
	github.com/aws/aws-sdk-go-v2/service/internal/checksum v1.11.13 // indirect
	github.com/aws/aws-sdk-go-v2/service/internal/endpoint-discovery v1.13.12 // indirect
	github.com/aws/aws-sdk-go-v2/service/internal/presigned-url v1.14.13 // indirect
	github.com/aws/aws-sdk-go-v2/service/internal/s3shared v1.20.12 // indirect
	github.com/aws/aws-sdk-go-v2/service/kms v1.63.1 // indirect
	github.com/aws/aws-sdk-go-v2/service/pipes v1.32.13 // indirect
	github.com/aws/aws-sdk-go-v2/service/rds v1.134.1 // indirect
	github.com/aws/aws-sdk-go-v2/service/rekognition v1.62.7 // indirect
	github.com/aws/aws-sdk-go-v2/service/route53 v1.73.1 // indirect
	github.com/aws/aws-sdk-go-v2/service/securityhub v1.88.1 // indirect
	github.com/aws/aws-sdk-go-v2/service/servicecatalog v1.50.1 // indirect
	github.com/aws/aws-sdk-go-v2/service/sfn v1.53.1 // indirect
	github.com/aws/aws-sdk-go-v2/service/signin v1.14.0 // indirect
	github.com/aws/aws-sdk-go-v2/service/sso v1.39.5 // indirect
	github.com/aws/aws-sdk-go-v2/service/ssooidc v1.44.5 // indirect
	github.com/aws/aws-sdk-go-v2/service/sts v1.53.0 // indirect
	github.com/aws/aws-sdk-go-v2/service/translate v1.43.10 // indirect
	github.com/aws/aws-sdk-go-v2/service/wafv2 v1.88.0 // indirect
	github.com/aws/aws-sdk-go-v2/service/xray v1.46.8 // indirect
	github.com/aws/smithy-go v1.28.10 // indirect
	github.com/cespare/xxhash/v2 v2.3.0 // indirect
	github.com/google/uuid v1.6.0 // indirect
	github.com/klauspost/compress v1.17.9 // indirect
	github.com/mattn/go-colorable v0.1.13 // indirect
	github.com/mattn/go-isatty v0.0.20 // indirect
	github.com/mattn/go-runewidth v0.0.16 // indirect
	github.com/pierrec/lz4/v4 v4.1.15 // indirect
	github.com/rivo/uniseg v0.2.0 // indirect
	github.com/valyala/bytebufferpool v1.0.0 // indirect
	github.com/valyala/fasthttp v1.51.0 // indirect
	github.com/valyala/tcplisten v1.0.0 // indirect
	go.uber.org/atomic v1.12.0 // indirect
	golang.org/x/net v0.62.0 // indirect
	golang.org/x/sys v0.50.0 // indirect
	golang.org/x/text v0.44.0 // indirect
	google.golang.org/genproto/googleapis/rpc v0.0.0-20260817212433-ac3dfec99bb1 // indirect
	google.golang.org/protobuf v1.36.12 // indirect
)
