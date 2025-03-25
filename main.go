package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"log"
)

func main() {
	// CLI flag for Terraform files
	filesPattern := flag.String("files", "", "Glob pattern for Terraform files (e.g., ./terraform/*.tf)")
	flag.Parse()

	if *filesPattern == "" {
		log.Fatal("Usage: iam-policy-gen --files ./terraform/*.tf")
	}

	// Parse Terraform files
	parsedConfigs, err := ParseTerraformFiles(*filesPattern)
	if err != nil {
		log.Fatalf("Error parsing Terraform files: %v", err)
	}

	// Extract AWS resources
	resources := ExtractAWSResources(parsedConfigs)

	// Generate IAM policy
	iamPolicy := GenerateIAMPolicy(resources)

	// Print the IAM policy as JSON
	policyJSON, _ := json.MarshalIndent(iamPolicy, "", "  ")
	fmt.Println(string(policyJSON))
}

