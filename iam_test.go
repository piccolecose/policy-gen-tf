package main

import (
	"encoding/json"
	"testing"
)

func TestGenerateIAMPolicy(t *testing.T) {
	mockResources := map[string]string{
		"aws_s3_bucket":      "my_bucket",
		"aws_lambda_function": "my_lambda",
	}

	iamPolicy := GenerateIAMPolicy(mockResources)

	// Convert policy to JSON for debugging
	policyJSON, err := json.MarshalIndent(iamPolicy, "", "  ")
	if err != nil {
		t.Fatalf("Failed to convert IAM policy to JSON: %v", err)
	}

	// Ensure there are permissions generated
	if len(iamPolicy.Statement) == 0 {
		t.Errorf("IAM Policy statements should not be empty. Generated policy: %s", policyJSON)
	}

	// Check if required permissions exist
	found := false
	for _, stmt := range iamPolicy.Statement {
		for _, action := range stmt.Action {
			if action == "s3:CreateBucket" {
				found = true
				break
			}
		}
	}

	if !found {
		t.Errorf("Expected s3:CreateBucket permission not found. Generated policy: %s", policyJSON)
	}
}

