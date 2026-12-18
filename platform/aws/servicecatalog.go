package aws

import (
	"context"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/servicecatalog"
	"github.com/aws/aws-sdk-go-v2/service/servicecatalog/types"
)

// ServiceCatalogClient defines the interface for Service Catalog operations
type ServiceCatalogClient interface {
	CreatePortfolio(ctx context.Context, name, description, providerName string) (*servicecatalog.CreatePortfolioOutput, error)
	DeletePortfolio(ctx context.Context, portfolioID string) error
	DescribePortfolio(ctx context.Context, portfolioID string) (*servicecatalog.DescribePortfolioOutput, error)
	ListPortfolios(ctx context.Context, maxResults int32) ([]types.PortfolioDetail, error)
	CreateProduct(ctx context.Context, name, owner, description string) (*servicecatalog.CreateProductOutput, error)
	DeleteProduct(ctx context.Context, productID string) error
	DescribeProduct(ctx context.Context, productID string) (*servicecatalog.DescribeProductOutput, error)
	ListProducts(ctx context.Context, maxResults int32) ([]types.ProductViewSummary, error)
	ProvisionProduct(ctx context.Context, productID, provisionedProductName, provisioningArtifactID string) (*servicecatalog.ProvisionProductOutput, error)
	DescribeProvisionedProduct(ctx context.Context, provisionedProductID string) (*servicecatalog.DescribeProvisionedProductOutput, error)
	TerminateProvisionedProduct(ctx context.Context, provisionedProductID string) (*servicecatalog.TerminateProvisionedProductOutput, error)
}

// serviceCatalogClientImpl implements ServiceCatalogClient using AWS SDK v2
type serviceCatalogClientImpl struct {
	client *servicecatalog.Client
}

// NewServiceCatalogClient creates a new Service Catalog client
func NewServiceCatalogClient(cfg aws.Config) ServiceCatalogClient {
	return &serviceCatalogClientImpl{
		client: servicecatalog.NewFromConfig(cfg),
	}
}

func (c *serviceCatalogClientImpl) CreatePortfolio(ctx context.Context, name, description, providerName string) (*servicecatalog.CreatePortfolioOutput, error) {
	return c.client.CreatePortfolio(ctx, &servicecatalog.CreatePortfolioInput{
		DisplayName:    aws.String(name),
		Description:    aws.String(description),
		ProviderName:   aws.String(providerName),
	})
}

func (c *serviceCatalogClientImpl) DeletePortfolio(ctx context.Context, portfolioID string) error {
	_, err := c.client.DeletePortfolio(ctx, &servicecatalog.DeletePortfolioInput{
		Id: aws.String(portfolioID),
	})
	return err
}

func (c *serviceCatalogClientImpl) DescribePortfolio(ctx context.Context, portfolioID string) (*servicecatalog.DescribePortfolioOutput, error) {
	return c.client.DescribePortfolio(ctx, &servicecatalog.DescribePortfolioInput{
		Id: aws.String(portfolioID),
	})
}

func (c *serviceCatalogClientImpl) ListPortfolios(ctx context.Context, maxResults int32) ([]types.PortfolioDetail, error) {
	var portfolios []types.PortfolioDetail
	paginator := servicecatalog.NewListPortfoliosPaginator(c.client, &servicecatalog.ListPortfoliosInput{
		PageSize: maxResults,
	})
	for paginator.HasMorePages() {
		output, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, err
		}
		portfolios = append(portfolios, output.PortfolioDetails...)
	}
	return portfolios, nil
}

func (c *serviceCatalogClientImpl) CreateProduct(ctx context.Context, name, owner, description string) (*servicecatalog.CreateProductOutput, error) {
	return c.client.CreateProduct(ctx, &servicecatalog.CreateProductInput{
		Name:        aws.String(name),
		Owner:       aws.String(owner),
		Description: aws.String(description),
	})
}

func (c *serviceCatalogClientImpl) DeleteProduct(ctx context.Context, productID string) error {
	_, err := c.client.DeleteProduct(ctx, &servicecatalog.DeleteProductInput{
		Id: aws.String(productID),
	})
	return err
}

func (c *serviceCatalogClientImpl) DescribeProduct(ctx context.Context, productID string) (*servicecatalog.DescribeProductOutput, error) {
	return c.client.DescribeProduct(ctx, &servicecatalog.DescribeProductInput{
		Id: aws.String(productID),
	})
}

func (c *serviceCatalogClientImpl) ListProducts(ctx context.Context, maxResults int32) ([]types.ProductViewSummary, error) {
	var products []types.ProductViewSummary
	paginator := servicecatalog.NewSearchProductsPaginator(c.client, &servicecatalog.SearchProductsInput{
		PageSize: maxResults,
	})
	for paginator.HasMorePages() {
		output, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, err
		}
		products = append(products, output.ProductViewSummaries...)
	}
	return products, nil
}

func (c *serviceCatalogClientImpl) ProvisionProduct(ctx context.Context, productID, provisionedProductName, provisioningArtifactID string) (*servicecatalog.ProvisionProductOutput, error) {
	return c.client.ProvisionProduct(ctx, &servicecatalog.ProvisionProductInput{
		ProductId:              aws.String(productID),
		ProvisionedProductName: aws.String(provisionedProductName),
		ProvisioningArtifactId: aws.String(provisioningArtifactID),
	})
}

func (c *serviceCatalogClientImpl) DescribeProvisionedProduct(ctx context.Context, provisionedProductID string) (*servicecatalog.DescribeProvisionedProductOutput, error) {
	return c.client.DescribeProvisionedProduct(ctx, &servicecatalog.DescribeProvisionedProductInput{
		Id: aws.String(provisionedProductID),
	})
}

func (c *serviceCatalogClientImpl) TerminateProvisionedProduct(ctx context.Context, provisionedProductID string) (*servicecatalog.TerminateProvisionedProductOutput, error) {
	return c.client.TerminateProvisionedProduct(ctx, &servicecatalog.TerminateProvisionedProductInput{
		ProvisionedProductId: aws.String(provisionedProductID),
	})
}