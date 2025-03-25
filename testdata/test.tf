# Configure eventbridge source for the partner event bus
data "aws_cloudwatch_event_source" "auth0-partner-bus" {
  name_prefix = "aws.partner/auth0.com"
}

# Create the event bus sourced from the auth0 created partner event bus
resource "aws_cloudwatch_event_bus" "auth0-partner-bus" {
  name              = data.aws_cloudwatch_event_source.auth0-partner-bus.name
  description       = "Event bus for Auth0 logs"
  event_source_name = data.aws_cloudwatch_event_source.auth0-partner-bus.name
}

# Create a data stream as the target for the eventbridge
resource "aws_kinesis_stream" "auth0-event-stream" {
  name             = "test"
  shard_count      = 1
  retention_period = 24 # hours
}

# Bucket for saving the firehose archive (for the data team)
resource "aws_s3_bucket" "auth0-kinesis-firehose-archive" {
  bucket = "test"
}

# Create the IAM role for firehose
resource "aws_iam_role" "firehose-role" {
  name = "test"

  assume_role_policy = jsonencode({
    Version = "2012-10-17"
    Statement = [{
      Effect = "Allow"
      Principal = {
        Service = "firehose.amazonaws.com"
      }
      Action = "sts:AssumeRole"
    }]
  })
}

resource "aws_iam_policy" "firehose-policy" {
  name        = "test"
  description = "IAM policy for Firehose access to S3 and Kinesis Stream"

  policy = jsonencode({
    Version = "2012-10-17"
    Statement = [
      {
        Effect = "Allow"
        Action = [
          "s3:PutObject",
          "s3:GetBucketLocation",
          "s3:ListBucket",
          "s3:PutObjectAcl"
        ]
        Resource = [
          aws_s3_bucket.auth0-kinesis-firehose-archive.arn,
          "${aws_s3_bucket.auth0-kinesis-firehose-archive.arn}/*"
        ]
      },
      {
        Effect = "Allow"
        Action = [
          "kinesis:DescribeStream",
          "kinesis:GetShardIterator",
          "kinesis:GetRecords"
        ]
        Resource = aws_kinesis_stream.auth0-event-stream.arn
      }
    ]
  })
}

resource "aws_iam_role_policy_attachment" "firehose_attachment" {
  policy_arn = aws_iam_policy.firehose-policy.arn
  role       = aws_iam_role.firehose-role.name
}

# Create a firehose which sources from the data stream and sends to new relic
resource "aws_kinesis_firehose_delivery_stream" "firehose-stream" {
  name = "test"

  kinesis_source_configuration {
    kinesis_stream_arn = aws_kinesis_stream.auth0-event-stream.arn
    role_arn           = aws_iam_role.firehose-role.arn
  }

  destination = "http_endpoint"

  http_endpoint_configuration {
    url                = "https://aws-api.eu.newrelic.com/firehose/v1"
    name               = "New Relic"
    access_key         = var.NEW_RELIC_API_KEY
    buffering_size     = 1  # MB - New relic only supports payloads of 1MB - https://docs.newrelic.com/docs/logs/forward-logs/stream-logs-using-kinesis-data-firehose/
    buffering_interval = 60 # seconds
    role_arn           = aws_iam_role.firehose-role.arn
    s3_backup_mode     = "AllData"

    s3_configuration {
      role_arn           = aws_iam_role.firehose-role.arn
      bucket_arn         = aws_s3_bucket.auth0-kinesis-firehose-archive.arn
      buffering_size     = 10
      buffering_interval = 400
      compression_format = "GZIP"
    }

    request_configuration {
      content_encoding = "GZIP"
    }
  }
}

resource "aws_cloudwatch_event_rule" "all-auth0-events" {
  name        = "test"
  description = "Capture all auth0 events and send them to Kinesis which sends them to New Relic"
  event_pattern = jsonencode({
    source = [{ "prefix" : "" }]
  })
  event_bus_name = aws_cloudwatch_event_bus.auth0-partner-bus.name
}

resource "aws_iam_role" "auth0-eventbridge-role" {
  name = "test"

  assume_role_policy = jsonencode({
    Version = "2012-10-17"
    Statement = [{
      Effect = "Allow"
      Principal = {
        Service = "events.amazonaws.com"
      }
      Action = "sts:AssumeRole"
    }]
  })
}

resource "aws_iam_policy" "auth0-eventbridge-kinesis-policy" {
  name        = "test"
  description = "Allow eventbridge to send records to Kinesis"

  policy = jsonencode({
    Version = "2012-10-17"
    Statement = [{
      Effect   = "Allow"
      Action   = "kinesis:PutRecord"
      Resource = aws_kinesis_stream.auth0-event-stream.arn
    }]
  })
}

resource "aws_iam_role_policy_attachment" "auth0-eventbridge-kinesis-attach" {
  policy_arn = aws_iam_policy.auth0-eventbridge-kinesis-policy.arn
  role       = aws_iam_role.auth0-eventbridge-role.name
}

resource "aws_cloudwatch_event_target" "auth0-new-relic-kinesis-target" {
  rule           = aws_cloudwatch_event_rule.all-auth0-events.name
  arn            = aws_kinesis_stream.auth0-event-stream.arn
  role_arn       = aws_iam_role.auth0-eventbridge-role.arn
  event_bus_name = aws_cloudwatch_event_bus.auth0-partner-bus.name
}

