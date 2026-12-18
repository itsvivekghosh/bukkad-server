package aws

import (
	"context"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/cognitoidentityprovider"
	"github.com/aws/aws-sdk-go-v2/service/cognitoidentityprovider/types"
)

// CognitoClient defines the interface for Cognito operations
type CognitoClient interface {
	SignUp(ctx context.Context, clientId, username, password string, userAttributes []types.AttributeType) (*cognitoidentityprovider.SignUpOutput, error)
	AdminGetUser(ctx context.Context, userPoolId, username string) (*cognitoidentityprovider.AdminGetUserOutput, error)
	ForgotPassword(ctx context.Context, clientId, username string) (*cognitoidentityprovider.ForgotPasswordOutput, error)
	ConfirmForgotPassword(ctx context.Context, clientId, username, confirmationCode, password string) (*cognitoidentityprovider.ConfirmForgotPasswordOutput, error)
	InitiateAuth(ctx context.Context, authFlow types.AuthFlowType, authParameters map[string]string, clientId string) (*cognitoidentityprovider.InitiateAuthOutput, error)
	AdminCreateUser(ctx context.Context, userPoolId, username string, temporaryPassword string, userAttributes []types.AttributeType) (*cognitoidentityprovider.AdminCreateUserOutput, error)
	AdminDeleteUser(ctx context.Context, userPoolId, username string) error
	AdminSetUserPassword(ctx context.Context, userPoolId, username, password string, permanent bool) error
	AdminEnableUser(ctx context.Context, userPoolId, username string) error
	AdminDisableUser(ctx context.Context, userPoolId, username string) error
	ListUsers(ctx context.Context, userPoolId string, limit int32) ([]types.UserType, error)
}

// cognitoClientImpl implements CognitoClient using AWS SDK v2
type cognitoClientImpl struct {
	client *cognitoidentityprovider.Client
}

// NewCognitoClient creates a new Cognito client
func NewCognitoClient(cfg aws.Config) CognitoClient {
	return &cognitoClientImpl{
		client: cognitoidentityprovider.NewFromConfig(cfg),
	}
}

func (c *cognitoClientImpl) SignUp(ctx context.Context, clientId, username, password string, userAttributes []types.AttributeType) (*cognitoidentityprovider.SignUpOutput, error) {
	return c.client.SignUp(ctx, &cognitoidentityprovider.SignUpInput{
		ClientId:       aws.String(clientId),
		Username:       aws.String(username),
		Password:       aws.String(password),
		UserAttributes: userAttributes,
	})
}

func (c *cognitoClientImpl) AdminGetUser(ctx context.Context, userPoolId, username string) (*cognitoidentityprovider.AdminGetUserOutput, error) {
	return c.client.AdminGetUser(ctx, &cognitoidentityprovider.AdminGetUserInput{
		UserPoolId: aws.String(userPoolId),
		Username:   aws.String(username),
	})
}

func (c *cognitoClientImpl) ForgotPassword(ctx context.Context, clientId, username string) (*cognitoidentityprovider.ForgotPasswordOutput, error) {
	return c.client.ForgotPassword(ctx, &cognitoidentityprovider.ForgotPasswordInput{
		ClientId: aws.String(clientId),
		Username: aws.String(username),
	})
}

func (c *cognitoClientImpl) ConfirmForgotPassword(ctx context.Context, clientId, username, confirmationCode, password string) (*cognitoidentityprovider.ConfirmForgotPasswordOutput, error) {
	return c.client.ConfirmForgotPassword(ctx, &cognitoidentityprovider.ConfirmForgotPasswordInput{
		ClientId:         aws.String(clientId),
		Username:         aws.String(username),
		ConfirmationCode: aws.String(confirmationCode),
		Password:         aws.String(password),
	})
}

func (c *cognitoClientImpl) InitiateAuth(ctx context.Context, authFlow types.AuthFlowType, authParameters map[string]string, clientId string) (*cognitoidentityprovider.InitiateAuthOutput, error) {
	return c.client.InitiateAuth(ctx, &cognitoidentityprovider.InitiateAuthInput{
		AuthFlow:       authFlow,
		AuthParameters: authParameters,
		ClientId:       aws.String(clientId),
	})
}

func (c *cognitoClientImpl) AdminCreateUser(ctx context.Context, userPoolId, username string, temporaryPassword string, userAttributes []types.AttributeType) (*cognitoidentityprovider.AdminCreateUserOutput, error) {
	input := &cognitoidentityprovider.AdminCreateUserInput{
		UserPoolId: aws.String(userPoolId),
		Username:   aws.String(username),
	}
	if temporaryPassword != "" {
		input.TemporaryPassword = aws.String(temporaryPassword)
	}
	if userAttributes != nil {
		input.UserAttributes = userAttributes
	}
	return c.client.AdminCreateUser(ctx, input)
}

func (c *cognitoClientImpl) AdminDeleteUser(ctx context.Context, userPoolId, username string) error {
	_, err := c.client.AdminDeleteUser(ctx, &cognitoidentityprovider.AdminDeleteUserInput{
		UserPoolId: aws.String(userPoolId),
		Username:   aws.String(username),
	})
	return err
}

func (c *cognitoClientImpl) AdminSetUserPassword(ctx context.Context, userPoolId, username, password string, permanent bool) error {
	_, err := c.client.AdminSetUserPassword(ctx, &cognitoidentityprovider.AdminSetUserPasswordInput{
		UserPoolId: aws.String(userPoolId),
		Username:   aws.String(username),
		Password:   aws.String(password),
		Permanent:  permanent,
	})
	return err
}

func (c *cognitoClientImpl) AdminEnableUser(ctx context.Context, userPoolId, username string) error {
	_, err := c.client.AdminEnableUser(ctx, &cognitoidentityprovider.AdminEnableUserInput{
		UserPoolId: aws.String(userPoolId),
		Username:   aws.String(username),
	})
	return err
}

func (c *cognitoClientImpl) AdminDisableUser(ctx context.Context, userPoolId, username string) error {
	_, err := c.client.AdminDisableUser(ctx, &cognitoidentityprovider.AdminDisableUserInput{
		UserPoolId: aws.String(userPoolId),
		Username:   aws.String(username),
	})
	return err
}

func (c *cognitoClientImpl) ListUsers(ctx context.Context, userPoolId string, limit int32) ([]types.UserType, error) {
	var users []types.UserType
	paginator := cognitoidentityprovider.NewListUsersPaginator(c.client, &cognitoidentityprovider.ListUsersInput{
		UserPoolId: aws.String(userPoolId),
		Limit:      aws.Int32(limit),
	})
	for paginator.HasMorePages() {
		output, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, err
		}
		users = append(users, output.Users...)
	}
	return users, nil
}