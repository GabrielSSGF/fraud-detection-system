#!/bin/sh

echo "Waiting for Floci..."

sleep 5

echo "Floci is up"

echo "Running Terraform..."

terraform init
terraform apply -auto-approve

echo "Infra ready"
