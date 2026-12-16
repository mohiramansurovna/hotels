package cognito

import (
	"context"
	"errors"

	"github.com/MicahParks/keyfunc/v3"
	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	idp "github.com/aws/aws-sdk-go-v2/service/cognitoidentityprovider"
	"github.com/golang-jwt/jwt/v5"
)

type Config struct {
	Endpoint string
	Issuer   string
	JWKSURL  string
	ClientID string
}

type IdentityProvider struct {
	api      *idp.Client
	keys     keyfunc.Keyfunc
	parser   *jwt.Parser
	clientID string
}

type claims struct {
	jwt.RegisteredClaims
	TokenUse string `json:"token_use"`
	ClientID string `json:"client_id"`
}

func NewIdentityProvider(ctx context.Context, cfg Config) (*IdentityProvider, error) {
	awsCfg, err := config.LoadDefaultConfig(ctx)
	if err != nil {
		return nil, err
	}

	keys, err := keyfunc.NewDefaultCtx(ctx, []string{cfg.JWKSURL})
	if err != nil {
		return nil, err
	}

	api := idp.NewFromConfig(awsCfg, func(o *idp.Options) {
		if cfg.Endpoint != "" {
			o.BaseEndpoint = aws.String(cfg.Endpoint)
		}
	})

	parser := jwt.NewParser(
		jwt.WithValidMethods([]string{"RS256"}),
		jwt.WithIssuer(cfg.Issuer),
		jwt.WithExpirationRequired(),
	)

	return &IdentityProvider{api: api, keys: keys, parser: parser, clientID: cfg.ClientID}, nil
}

func (p *IdentityProvider) VerifyToken(_ context.Context, token string) (string, error) {
	var c claims
	if _, err := p.parser.ParseWithClaims(token, &c, p.keys.Keyfunc); err != nil {
		return "", err
	}
	if c.TokenUse != "access" || c.ClientID != p.clientID || c.Subject == "" {
		return "", errors.New("invalid access token")
	}
	return c.Subject, nil
}

func (p *IdentityProvider) GetEmail(ctx context.Context, token string) (string, error) {
	out, err := p.api.GetUser(ctx, &idp.GetUserInput{AccessToken: aws.String(token)})
	if err != nil {
		return "", err
	}
	for _, a := range out.UserAttributes {
		if aws.ToString(a.Name) == "email" {
			return aws.ToString(a.Value), nil
		}
	}
	return "", errors.New("user has no email")
}
