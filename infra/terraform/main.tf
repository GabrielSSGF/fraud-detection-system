terraform {
  required_providers {
    aws = {
      source  = "hashicorp/aws"
      version = "~> 5.0"
    }
  }
}

provider "aws" {
  region                      = "us-east-1"
  access_key                  = "test"
  secret_key                  = "test"
  skip_credentials_validation = true
  skip_metadata_api_check     = true
  skip_requesting_account_id  = true

  endpoints {
    dynamodb = "http://floci:4566"
    sqs      = "http://floci:4566"
  }
}

# ------------------------
# DynamoDB (event store)
# ------------------------
resource "aws_dynamodb_table" "transactions" {
  name         = "transactions"
  billing_mode = "PAY_PER_REQUEST"
  hash_key     = "transaction_id"
  range_key    = "timestamp"

  attribute {
    name = "transaction_id"
    type = "S"
  }

  attribute {
    name = "timestamp"
    type = "S"
  }
}

# ------------------------
# DLQ
# ------------------------
resource "aws_sqs_queue" "dlq" {
  name = "transactions-dlq"
}

# ------------------------
# Main queue
# ------------------------
resource "aws_sqs_queue" "transactions" {
  name = "transactions-queue"

  redrive_policy = jsonencode({
    deadLetterTargetArn = aws_sqs_queue.dlq.arn
    maxReceiveCount     = 5
  })
}