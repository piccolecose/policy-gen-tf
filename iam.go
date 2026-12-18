package main

import (
	"fmt"
	"strings"
)

// Statement represents an IAM policy statement
type Statement struct {
	Effect   string   `json:"Effect"`
	Action   []string `json:"Action"`
	Resource []string `json:"Resource"`
}

// IAMPolicy represents an AWS IAM policy
type IAMPolicy struct {
	Version   string      `json:"Version"`
	Statement []Statement `json:"Statement"`
}

// GenerateIAMPolicy creates an IAM policy from extracted AWS resources
func GenerateIAMPolicy(resources map[string]string) IAMPolicy {
	var statements []Statement
	allowedActions := map[string][]string{
		"aws_s3_bucket":       {"s3:CreateBucket", "s3:PutObject", "s3:GetObject", "s3:DeleteObject"},
		"aws_lambda_function": {"lambda:CreateFunction", "lambda:InvokeFunction", "lambda:UpdateFunctionConfiguration"},
		"aws_dynamodb_table":  {"dynamodb:CreateTable", "dynamodb:PutItem", "dynamodb:GetItem", "dynamodb:UpdateItem"},
		"aws_sqs_queue":       {"sqs:CreateQueue", "sqs:SendMessage", "sqs:ReceiveMessage", "sqs:DeleteMessage"},
		"aws_eventbridge_bus": {"events:CreateEventBus", "events:PutEvents"},
	}

	// Default read and tagging permissions
	readTagging := Statement{
		Effect:   "Allow",
		Action:   []string{"tag:*", "resource:Get*"},
		Resource: []string{"*"},
	}
	statements = append(statements, readTagging)

	// Iterate over extracted resources and generate IAM permissions
	for resourceType, resourceName := range resources {
		if actions, exists := allowedActions[resourceType]; exists {
			statements = append(statements, Statement{
				Effect:   "Allow",
				Action:   actions,
				Resource: []string{fmt.Sprintf("arn:aws:%s:*:*:%s", strings.TrimPrefix(resourceType, "aws_"), resourceName)},
			})
		} else {
			// Generic actions for unknown AWS resources
			genericActions := []string{
				fmt.Sprintf("%s:Create*", strings.TrimPrefix(resourceType, "aws_")),
				fmt.Sprintf("%s:Modify*", strings.TrimPrefix(resourceType, "aws_")),
				fmt.Sprintf("%s:L*", strings.TrimPrefix(resourceType, "aws_")), // List operations
			}
			statements = append(statements, Statement{
				Effect:   "Allow",
				Action:   genericActions,
				Resource: []string{"*"},
			})
		}
	}

	return IAMPolicy{
		Version:   "2012-10-17",
		Statement: statements,
	}
}
