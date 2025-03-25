package main

import (
	"io/ioutil"
	"log"
	"path/filepath"
	"strings"

	"github.com/hashicorp/hcl/v2"
	"github.com/hashicorp/hcl/v2/hclparse"
	"github.com/hashicorp/hcl/v2/hclsyntax"
)

// ParseTerraformFiles parses multiple Terraform files
func ParseTerraformFiles(pattern string) ([]*hcl.File, error) {
	files, err := filepath.Glob(pattern)
	if err != nil {
		return nil, err
	}

  log.Printf("[DEBUG] Found %d Terraform files\n", len(files))

	parser := hclparse.NewParser()
	var parsedFiles []*hcl.File

	for _, file := range files {
		content, err := ioutil.ReadFile(file)
		if err != nil {
			log.Printf("Skipping file %s: %v", file, err)
			continue
		}

		hclFile, diag := parser.ParseHCL(content, file)
		if diag.HasErrors() {
			log.Printf("Skipping file %s: Invalid HCL syntax", file)
			continue
		}

		parsedFiles = append(parsedFiles, hclFile)
	}

	return parsedFiles, nil
}

// ExtractAWSResources extracts AWS resource names from parsed HCL files
func ExtractAWSResources(hclFiles []*hcl.File) map[string]string {
	resources := make(map[string]string)

	for _, file := range hclFiles {
		if file.Body == nil {
			continue
		}

		// Convert to HCL syntax tree
		syntaxTree, ok := file.Body.(*hclsyntax.Body)
		if !ok {
			log.Println("Skipping file: Not a valid HCL syntax body")
			continue
		}

		// Iterate through the blocks in the HCL file
		for _, block := range syntaxTree.Blocks {
			if block.Type == "resource" && len(block.Labels) >= 2 {
				resourceType := block.Labels[0]
				resourceName := block.Labels[1]

				if strings.HasPrefix(resourceType, "aws_") {
          log.Printf("[DEBUG] Found AWS resource: %s (name: %s)\n", resourceType, resourceName)
					resources[resourceType] = resourceName
				}
			}
		}
	}

  log.Printf("[DEBUG] Total AWS resources found: %d\n", len(resources))

	return resources
}

