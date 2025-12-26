package provider

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/sts"
	"github.com/aws/aws-sdk-go-v2/service/sts/types"
	"github.com/spiffe/go-spiffe/v2/svid/jwtsvid"
	"github.com/spiffe/go-spiffe/v2/workloadapi"
	"go.uber.org/zap"
)

type AwsProvider struct {
	roleArn   string
	region    string
	log       *zap.Logger
	jwtSource *workloadapi.JWTSource
	audience  string
}

type AwsCreds struct {
	Version         int    `json:"Version"`
	AccessKeyId     string `json:"AccessKeyId"`
	SecretAccessKey string `json:"SecretAccessKey"`
	SessionToken    string `json:"SessionToken"`
	Expiration      string `json:"Expiration,omitempty"`
}

func NewAwsProvider(
	jwtSource *workloadapi.JWTSource,
	audience, roleArn, region string,
	log *zap.Logger) *AwsProvider {

	return &AwsProvider{
		roleArn:   roleArn,
		region:    region,
		jwtSource: jwtSource,
		audience:  audience,
		log:       log,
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
	jwtSVID, err := p.jwtSource.FetchJWTSVID(context.Background(), jwtsvid.Params{Audience: p.audience})
	if err != nil {
		return nil, err
	}
	cfg, err := config.LoadDefaultConfig(context.TODO(), config.WithRegion(p.region))
	if err != nil {
		return nil, err
	}
	input := &sts.AssumeRoleWithWebIdentityInput{
		RoleArn:          aws.String(p.roleArn),
		WebIdentityToken: aws.String(jwtSVID.Marshal()),
		RoleSessionName:  aws.String("spiffe-aws-broker"),
	}
	p.log.Info("attempting to exchange token for AWS credentials...")
	result, err := sts.NewFromConfig(cfg).
		AssumeRoleWithWebIdentity(context.TODO(), input)
	if err != nil {
		return nil, err
	}
	if result.Credentials == nil {
		return nil, fmt.Errorf("no credentials received from STS")
	}
	return newAwsCreds(result.Credentials), nil

}
