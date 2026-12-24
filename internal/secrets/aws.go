package secrets

import (
	"context"
	"errors"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/secretsmanager"
)

// AWS reads secrets with the function's role (LabRole in the Learner Lab, D1).
type AWS struct {
	client *secretsmanager.Client
}

// NewAWS wraps a Secrets Manager client.
func NewAWS(client *secretsmanager.Client) *AWS {
	return &AWS{client: client}
}

// SecretString returns the SecretString of id (name or ARN).
func (store *AWS) SecretString(ctx context.Context, id string) (string, error) {
	output, err := store.client.GetSecretValue(ctx, &secretsmanager.GetSecretValueInput{SecretId: aws.String(id)})
	if err != nil {
		return "", err
	}
	if output.SecretString == nil {
		return "", errors.New("the secret has no SecretString")
	}
	return *output.SecretString, nil
}
