package awsutil

import (
	"context"
	"log"

	_cf "devpaper/config"

	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/s3"
)

func NewS3Client() *s3.Client {
	_config, err := _cf.LoadConfig(".")
	if err != nil {
		log.Fatal(err)
	}
	cfg, err := config.LoadDefaultConfig(
		context.TODO(),
		config.WithRegion(_config.AWSRegion),
		config.WithCredentialsProvider(
			credentials.NewStaticCredentialsProvider(
				_config.AccessKey,
				_config.SecretAccessKey,
				"",
			),
		),
	)
	if err != nil {
		log.Fatalf("unable to load AWS config: %v", err)
	}

	return s3.NewFromConfig(cfg)
}
