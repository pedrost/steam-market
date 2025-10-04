package listing

import (
	"context"
	"fmt"
	"log"
	"strings"

	"github.com/pedrost/steam-market/listings-api/internal/domain"
	"github.com/pedrost/steam-market/listings-api/internal/entity"
	"github.com/pedrost/steam-market/listings-api/internal/errordto"
	"github.com/pedrost/steam-market/listings-api/internal/repository"
)

type ListingUsecase interface {
	CreateListing(ctx context.Context, req *CreateListingRequest, userID string) (*domain.Listing, error)
	GetListing(ctx context.Context, id string) (*domain.Listing, error)
	UpdateListing(
		ctx context.Context,
		id string,
		req *UpdateListingRequest,
		userID string,
	) (*domain.Listing, error)
	DeleteListing(ctx context.Context, id string, userID string) error
	GetListings(ctx context.Context, limit, offset int) ([]*domain.Listing, int64, error)
	GetListingsByItem(ctx context.Context, itemID int, marketHashName string) ([]*domain.Listing, error)
	SearchListings(ctx context.Context, query string, limit, offset int) ([]*domain.Listing, int64, error)
	GetTrendingListings(ctx context.Context, limit int) ([]*domain.Listing, error)
	GetUserListings(ctx context.Context, userID string, limit, offset int) ([]*domain.Listing, error)
	MarkListingAsSold(ctx context.Context, id string, userID string) error
}

type listingUsecase struct {
	listingRepo repository.ListingRepository
}

func NewListingUsecase(listingRepo repository.ListingRepository) ListingUsecase {
	return &listingUsecase{
		listingRepo: listingRepo,
	}
}

func (s *listingUsecase) CreateListing(
	ctx context.Context,
	req *CreateListingRequest,
	userID string,
) (*domain.Listing, error) {
	if err := s.validateCreateRequest(req); err != nil {
		return nil, fmt.Errorf("invalid request: %w", err)
	}

	listing, err := entity.NewListingModel(
		req.ItemID,
		req.MarketHashName,
		userID,
		req.Price,
		req.Currency,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to create listing entity: %w", err)
	}

	if err := s.listingRepo.Create(ctx, listing); err != nil {
		if repository.IsAlreadyExists(err) {
			return nil, errordto.ErrListingAlreadyExists
		}
		return nil, fmt.Errorf("failed to create listing: %w", err)
	}

	log.Printf("Created listing %s for user %s", listing.ID, userID)
	return listing.ToDomain(), nil
}

func (s *listingUsecase) GetListing(ctx context.Context, id string) (*domain.Listing, error) {
	if id == "" {
		return nil, errordto.ErrInvalidListingID
	}

	listing, err := s.listingRepo.GetByID(ctx, id)
	if err != nil {
		if repository.IsNotFound(err) {
			return nil, errordto.ErrListingNotFound
		}
		return nil, fmt.Errorf("failed to get listing: %w", err)
	}

	return listing.ToDomain(), nil
}

func (s *listingUsecase) UpdateListing(
	ctx context.Context,
	id string,
	req *UpdateListingRequest,
	userID string,
) (*domain.Listing, error) {
	existing, err := s.listingRepo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	if existing.UserID != userID {
		return nil, errordto.ErrUnauthorized
	}

	if err := s.validateUpdateRequest(req); err != nil {
		return nil, fmt.Errorf("invalid request: %w", err)
	}

	if req.Price != nil {
		existing.Price = *req.Price
	}
	if req.Status != nil {
		existing.Status = *req.Status
	}

	if err := s.listingRepo.Update(ctx, existing); err != nil {
		return nil, fmt.Errorf("failed to update listing: %w", err)
	}

	log.Printf("Updated listing %s for user %s", id, userID)
	return existing.ToDomain(), nil
}

func (s *listingUsecase) DeleteListing(ctx context.Context, id, userID string) error {
	existing, err := s.GetListing(ctx, id)
	if err != nil {
		return err
	}

	if existing.UserID != userID {
		return errordto.ErrUnauthorized
	}

	if err := s.listingRepo.Delete(ctx, id); err != nil {
		return fmt.Errorf("failed to delete listing: %w", err)
	}

	log.Printf("Deleted listing %s for user %s", id, userID)
	return nil
}

func (s *listingUsecase) GetListings(ctx context.Context, limit, offset int) ([]*domain.Listing, int64, error) {
	if limit <= 0 || limit > 100 {
		limit = 20
	}
	if offset < 0 {
		offset = 0
	}

	listings, err := s.listingRepo.List(ctx, limit, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to get listings: %w", err)
	}

	total, err := s.listingRepo.Count(ctx)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to count listings: %w", err)
	}

	domainListings := make([]*domain.Listing, len(listings))
	for i, e := range listings {
		domainListings[i] = e.ToDomain()
	}

	return domainListings, total, nil
}

func (s *listingUsecase) GetListingsByItem(
	ctx context.Context,
	itemID int,
	marketHashName string,
) ([]*domain.Listing, error) {
	if itemID <= 0 {
		return nil, errordto.ErrInvalidItemID
	}
	if strings.TrimSpace(marketHashName) == "" {
		return nil, errordto.ErrInvalidMarketHashName
	}

	listings, err := s.listingRepo.GetByItemID(ctx, itemID, marketHashName)
	if err != nil {
		return nil, fmt.Errorf("failed to get listings by item: %w", err)
	}

	domainListings := make([]*domain.Listing, len(listings))
	for i, e := range listings {
		domainListings[i] = e.ToDomain()
	}

	return domainListings, nil
}

func (s *listingUsecase) SearchListings(
	ctx context.Context,
	query string,
	limit, offset int,
) ([]*domain.Listing, int64, error) {
	query = strings.TrimSpace(query)
	if query == "" {
		return nil, 0, errordto.ErrInvalidSearchQuery
	}

	if limit <= 0 || limit > 100 {
		limit = 20
	}
	if offset < 0 {
		offset = 0
	}

	listings, err := s.listingRepo.Search(ctx, query, limit, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to search listings: %w", err)
	}

	domainListings := make([]*domain.Listing, len(listings))
	for i, e := range listings {
		domainListings[i] = e.ToDomain()
	}

	return domainListings, int64(len(listings)), nil
}

func (s *listingUsecase) GetTrendingListings(ctx context.Context, limit int) ([]*domain.Listing, error) {
	if limit <= 0 || limit > 50 {
		limit = 10
	}

	listings, err := s.listingRepo.GetTrending(ctx, limit)
	if err != nil {
		return nil, fmt.Errorf("failed to get trending listings: %w", err)
	}

	domainListings := make([]*domain.Listing, len(listings))
	for i, e := range listings {
		domainListings[i] = e.ToDomain()
	}

	return domainListings, nil
}

func (s *listingUsecase) GetUserListings(
	ctx context.Context,
	userID string,
	limit, offset int,
) ([]*domain.Listing, error) {
	if userID == "" {
		return nil, errordto.ErrInvalidUserID
	}

	if limit <= 0 || limit > 100 {
		limit = 20
	}
	if offset < 0 {
		offset = 0
	}

	listings, err := s.listingRepo.GetByUserID(ctx, userID, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("failed to get user listings: %w", err)
	}

	domainListings := make([]*domain.Listing, len(listings))
	for i, e := range listings {
		domainListings[i] = e.ToDomain()
	}

	return domainListings, nil
}

func (s *listingUsecase) MarkListingAsSold(ctx context.Context, id, userID string) error {
	existing, err := s.listingRepo.GetByID(ctx, id)
	if err != nil {
		return err
	}

	if existing.UserID != userID {
		return errordto.ErrUnauthorized
	}

	if existing.Status == domain.ListingStatusSold {
		return errordto.ErrListingAlreadySold
	}

	existing.Status = domain.ListingStatusSold

	if err := s.listingRepo.Update(ctx, existing); err != nil {
		return fmt.Errorf("failed to mark listing as sold: %w", err)
	}

	log.Printf("Marked listing %s as sold for user %s", id, userID)
	return nil
}

func (s *listingUsecase) validateCreateRequest(req *CreateListingRequest) error {
	if req == nil {
		return errordto.ErrInvalidRequest
	}
	if req.ItemID <= 0 {
		return errordto.ErrInvalidItemID
	}
	if strings.TrimSpace(req.MarketHashName) == "" {
		return errordto.ErrInvalidMarketHashName
	}
	if req.Price <= 0 {
		return errordto.ErrInvalidPrice
	}
	if req.Currency == "" {
		return errordto.ErrInvalidCurrency
	}
	return nil
}

func (s *listingUsecase) validateUpdateRequest(req *UpdateListingRequest) error {
	if req == nil {
		return errordto.ErrInvalidRequest
	}
	if req.Price != nil && *req.Price <= 0 {
		return errordto.ErrInvalidPrice
	}
	return nil
}
