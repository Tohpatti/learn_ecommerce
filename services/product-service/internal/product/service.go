package product

import (
	"context"
	"fmt"
	"mime/multipart"

	"product-service/internal/storage"
)

type Service struct {
	repo     *Repository
	uploader *storage.S3Uploader
}

func NewService(repo *Repository, uploader *storage.S3Uploader) *Service {
	return &Service{repo: repo, uploader: uploader}
}

func toResponse(p *Product) ProductResponse {
	return ProductResponse{
		ID:          p.ID,
		Name:        p.Name,
		Description: p.Description,
		Price:       p.Price,
		Stock:       p.Stock,
		ImageURL:    p.ImageURL,
		CreatedAt:   p.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
		UpdatedAt:   p.UpdatedAt.Format("2006-01-02T15:04:05Z07:00"),
	}
}

func (s *Service) GetAll(ctx context.Context) ([]ProductResponse, error) {
	products, err := s.repo.FindAll(ctx)
	if err != nil {
		return nil, err
	}

	result := make([]ProductResponse, 0, len(products))
	for _, p := range products {
		result = append(result, toResponse(&p))
	}

	return result, nil
}

func (s *Service) GetByID(ctx context.Context, id string) (*ProductResponse, error) {
	product, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("product not found")
	}

	resp := toResponse(product)
	return &resp, nil
}

func (s *Service) Create(ctx context.Context, req CreateProductRequest) (*ProductResponse, error) {
	if req.Name == "" {
		return nil, fmt.Errorf("name is required")
	}
	if req.Price <= 0 {
		return nil, fmt.Errorf("price must be greater than 0")
	}
	if req.Stock < 0 {
		return nil, fmt.Errorf("stock cannot be negative")
	}

	product, err := s.repo.Create(ctx, req)
	if err != nil {
		return nil, err
	}

	resp := toResponse(product)
	return &resp, nil
}

func (s *Service) Update(ctx context.Context, id string, req UpdateProductRequest) (*ProductResponse, error) {
	_, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("product not found")
	}

	product, err := s.repo.Update(ctx, id, req)
	if err != nil {
		return nil, err
	}

	resp := toResponse(product)
	return &resp, nil
}

func (s *Service) Delete(ctx context.Context, id string) error {
	_, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return fmt.Errorf("product not found")
	}

	return s.repo.Delete(ctx, id)
}

func (s *Service) UploadImage(
	ctx context.Context,
	productID string,
	file multipart.File,
	header *multipart.FileHeader,
) (*ProductResponse, error) {
	// 1. Pastikan product ada
	product, err := s.repo.FindByID(ctx, productID)
	if err != nil {
		return nil, fmt.Errorf("product not found")
	}

	// 2. Kalau sudah ada gambar lama, hapus dari S3 dulu
	if product.ImageURL != nil {
		if err := s.uploader.Delete(ctx, *product.ImageURL); err != nil {
			// Log tapi tidak fail — lanjut upload yang baru
			fmt.Printf("⚠️ Failed to delete old image: %v\n", err)
		}
	}

	// 3. Upload ke S3
	imageURL, err := s.uploader.Upload(ctx, productID, file, header)
	if err != nil {
		return nil, err
	}

	// 4. Simpan URL ke DB
	if err := s.repo.UpdateImageURL(ctx, productID, imageURL); err != nil {
		return nil, err
	}

	product.ImageURL = &imageURL
	resp := toResponse(product)
	return &resp, nil
}
