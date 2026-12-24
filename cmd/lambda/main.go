// Command lambda is the function's entrypoint on AWS Lambda (provided.al2023, arm64,
// binary named bootstrap — D19). Credentials and the database pool are resolved once per
// execution environment, at cold start.
package main

import (
	"context"
	"log/slog"
	"os"
	"time"

	"github.com/aws/aws-lambda-go/events"
	"github.com/aws/aws-lambda-go/lambda"
	awsconfig "github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/secretsmanager"

	"github.com/Os-Fiapudos/automotive-workshop-lambda-auth/internal/app"
	"github.com/Os-Fiapudos/automotive-workshop-lambda-auth/internal/lambdaadapter"
	"github.com/Os-Fiapudos/automotive-workshop-lambda-auth/internal/secrets"
)

func main() {
	logger := app.NewLogger(os.Stdout)
	slog.SetDefault(logger)

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	awsConfig, err := awsconfig.LoadDefaultConfig(ctx)
	if err != nil {
		logger.Error("loading the AWS configuration failed", "error", err.Error())
		os.Exit(1)
	}
	handler, err := app.Build(ctx, os.LookupEnv, secrets.NewAWS(secretsmanager.NewFromConfig(awsConfig)), logger)
	if err != nil {
		logger.Error("startup failed", "error", err.Error())
		os.Exit(1)
	}

	lambda.Start(func(ctx context.Context, event events.APIGatewayV2HTTPRequest) (events.APIGatewayV2HTTPResponse, error) {
		return lambdaadapter.Handle(ctx, handler, event)
	})
}
