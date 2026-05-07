#!/bin/sh

echo "Waiting for Floci..."

until curl -s http://floci:4566 > /dev/null; do
  sleep 2
done

echo "Floci is up"

echo "Running Terraform..."

terraform init
terraform apply -auto-approve

echo "Infra ready"
