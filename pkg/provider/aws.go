package provider

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/sts"
	"github.com/aws/aws-sdk-go-v2/service/sts/types"
	"go.uber.org/zap"
	"time"
)

type AwsProvider struct {
	roleArn string
	region  string
	log     *zap.Logger
}

type AwsCreds struct {
	Version         int    `json:"Version"`
	AccessKeyId     string `json:"AccessKeyId"`
	SecretAccessKey string `json:"SecretAccessKey"`
	SessionToken    string `json:"SessionToken"`
	Expiration      string `json:"Expiration,omitempty"`
}

func NewAwsProvider(roleArn, region string, log *zap.Logger) *AwsProvider {
	return &AwsProvider{
		roleArn: roleArn,
		region:  region,
		log:     log,
	}
}

func newAwsCreds(c *types.Credentials) AwsCreds {
	return AwsCreds{
		Version:         1,
		AccessKeyId:     *c.AccessKeyId,
		SecretAccessKey: *c.SecretAccessKey,
		SessionToken:    *c.SessionToken,
		Expiration:      c.Expiration.Format(time.RFC3339),
	}
}

func (c AwsCreds) ToJSON() ([]byte, error) {
	return json.Marshal(c)
}

func (c AwsCreds) IsValid() bool {
	return c.AccessKeyId != "" && c.SecretAccessKey != ""
}

func (c AwsCreds) GetType() string {
	return "aws"
}

func (p *AwsProvider) GetCredentials() (Credential, error) {
	roleArn := p.roleArn
	token := "eyJhbGciOiJSUzI1NiIsImtpZCI6IlZoY3hhaDVhbzRWTHZoWlcwYTd2NHRZaGFxVWczaEk1IiwidHlwIjoiSldUIn0.eyJhdWQiOlsic2t5LWNvbXB1dGluZy1kZW1vIl0sImV4cCI6MTc2NjY2NDc5NSwiaWF0IjoxNzY2NjY0NDk1LCJpc3MiOiJodHRwczovL29pZGMtZGlzY292ZXJ5LmFwcHMuZGltYS1zcGlyZS1hd3Muc2VydmljZW1lc2gucmhxZWF3cy5jb20iLCJzdWIiOiJzcGlmZmU6Ly9za3kuY29tcHV0aW5nLm9jcC5vbmUvbnMvdGVzdC1vc3NtLXdpdGgtenR3aW0vc2EvY3VybCJ9.LchEgqSjglCi-1F2FEJ1Q5HFBdWfY0OjdpY-pNlMZE_UAAPXtGSDoijaye8v5pWmsWkFsYuj4GQ2YTM_t_Z9rtwrv4Xl8g-ZzxyzydYG_48Awh1M6tnm-2G4XybATeCf9q5ManjHg2Q3QDaDhgP-RMPIYpfHexFONT4Kkc1fQ-ClQZCQst7Qn9Q-29vRcapKXsdQMc0TNiNaXYTMZ8opC5r98Jk8zxaRUN_pB8DNaaR7knbckKdsBRNRNQDboW4ib96cwrd5U2Uq578MkKS4j838qqMTbleVtwjbPoWfEKpIIBsMPT7TUVDe0fPvAYdGNla-Nb-E2X5i_PmLY5UW9Q"
	region := p.region
	cfg, err := config.LoadDefaultConfig(context.TODO(), config.WithRegion(region))

	if err != nil {
		p.log.Error("unable to load SDK config", zap.Error(err))
		return nil, err
	}
	svc := sts.NewFromConfig(cfg)
	input := &sts.AssumeRoleWithWebIdentityInput{
		RoleArn:          aws.String(roleArn),
		WebIdentityToken: aws.String(token),
		RoleSessionName:  aws.String("spiffe-aws-broker"),
	}
	p.log.Info("attempting to exchange token for AWS credentials...")
	result, err := svc.AssumeRoleWithWebIdentity(context.TODO(), input)
	if err != nil {
		p.log.Error("exchange failed", zap.Error(err))
		return nil, err
	}
	if result.Credentials != nil {
		return newAwsCreds(result.Credentials), nil
	}
	return nil, fmt.Errorf("no credentials received from STS")
}
