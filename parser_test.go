package main

import (
	"testing"
)

func TestExtractAWSResourcesFromFile(t *testing.T) {
	tfFiles := "./testdata/*.tf" // Path to test Terraform files

	parsedConfigs, err := ParseTerraformFiles(tfFiles)
	if err != nil {
		t.Fatalf("Failed to parse Terraform files: %v", err)
	}

	resources := ExtractAWSResources(parsedConfigs)

	expectedResources := map[string]string{
		"aws_s3_bucket":      "example_bucket",
		"aws_lambda_function": "example_lambda",
	}

	for expectedType, expectedName := range expectedResources {
		if resName, exists := resources[expectedType]; !exists || resName != expectedName {
			t.Errorf("Expected resource %s with name %s, but got %s", expectedType, expectedName, resName)
		}
	}
}


