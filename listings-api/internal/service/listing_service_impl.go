package service

import (
	"context"
	"fmt"
	"log"
	"strings"

	"github.com/pedrost/steam-market/listings-api/internal/entity"
	"github.com/pedrost/steam-market/listings-api/internal/repository"
)

type listingServiceImpl struct {
	listingRepo repository.ListingRepository
}

func NewListingService(listingRepo repository.ListingRepository) ListingService {
	return &listingServiceImpl{
		listingRepo: listingRepo,
	}
}

func (s *listingServiceImpl) CreateListing(
	ctx context.Context,
	req *entity.CreateListingRequest,
	userID string,
) (*entity.Listing, error) {
	if err := s.validateCreateRequest(req); err != nil {
		return nil, fmt.Errorf("invalid request: %w", err)
	}

	listing, err := entity.NewListing(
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
			return nil, ErrListingAlreadyExists
		}
		return nil, fmt.Errorf("failed to create listing: %w", err)
	}

	log.Printf("Created listing %s for user %s", listing.ID, userID)
	return listing, nil
}

func (s *listingServiceImpl) GetListing(ctx context.Context, id string) (*entity.Listing, error) {
	if id == "" {
		return nil, ErrInvalidListingID
	}

	listing, err := s.listingRepo.GetByID(ctx, id)
	if err != nil {
		if repository.IsNotFound(err) {
			return nil, ErrListingNotFound
		}
		return nil, fmt.Errorf("failed to get listing: %w", err)
	}

	return listing, nil
}

func (s *listingServiceImpl) UpdateListing(
	ctx context.Context,
	id string,
	req *entity.UpdateListingRequest,
	userID string,
) (*entity.Listing, error) {
	existing, err := s.GetListing(ctx, id)
	if err != nil {
		return nil, err
	}

	if existing.UserID != userID {
		return nil, ErrUnauthorized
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
	return existing, nil
}

func (s *listingServiceImpl) DeleteListing(ctx context.Context, id, userID string) error {
	existing, err := s.GetListing(ctx, id)
	if err != nil {
		return err
	}

	if existing.UserID != userID {
		return ErrUnauthorized
	}

	if err := s.listingRepo.Delete(ctx, id); err != nil {
		return fmt.Errorf("failed to delete listing: %w", err)
	}

	log.Printf("Deleted listing %s for user %s", id, userID)
	return nil
}

func (s *listingServiceImpl) GetListings(ctx context.Context, limit, offset int) ([]*entity.Listing, int64, error) {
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

	return listings, total, nil
}

func (s *listingServiceImpl) GetListingsByItem(
	ctx context.Context,
	itemID int,
	marketHashName string,
) ([]*entity.Listing, error) {
	if itemID <= 0 {
		return nil, ErrInvalidItemID
	}
	if strings.TrimSpace(marketHashName) == "" {
		return nil, ErrInvalidMarketHashName
	}

	listings, err := s.listingRepo.GetByItemID(ctx, itemID, marketHashName)
	if err != nil {
		return nil, fmt.Errorf("failed to get listings by item: %w", err)
	}

	return listings, nil
}

func (s *listingServiceImpl) SearchListings(
	ctx context.Context,
	query string,
	limit, offset int,
) ([]*entity.Listing, int64, error) {
	query = strings.TrimSpace(query)
	if query == "" {
		return nil, 0, ErrInvalidSearchQuery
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

	return listings, int64(len(listings)), nil
}

func (s *listingServiceImpl) GetTrendingListings(ctx context.Context, limit int) ([]*entity.Listing, error) {
	if limit <= 0 || limit > 50 {
		limit = 10
	}

	listings, err := s.listingRepo.GetTrending(ctx, limit)
	if err != nil {
		return nil, fmt.Errorf("failed to get trending listings: %w", err)
	}

	return listings, nil
}

func (s *listingServiceImpl) GetUserListings(
	ctx context.Context,
	userID string,
	limit, offset int,
) ([]*entity.Listing, error) {
	if userID == "" {
		return nil, ErrInvalidUserID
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

	return listings, nil
}

func (s *listingServiceImpl) MarkListingAsSold(ctx context.Context, id, userID string) error {
	existing, err := s.GetListing(ctx, id)
	if err != nil {
		return err
	}

	if existing.UserID != userID {
		return ErrUnauthorized
	}

	if existing.Status == entity.StatusSold {
		return ErrListingAlreadySold
	}

	existing.Status = entity.StatusSold

	if err := s.listingRepo.Update(ctx, existing); err != nil {
		return fmt.Errorf("failed to mark listing as sold: %w", err)
	}

	log.Printf("Marked listing %s as sold for user %s", id, userID)
	return nil
}

func (s *listingServiceImpl) validateCreateRequest(req *entity.CreateListingRequest) error {
	if req == nil {
		return ErrInvalidRequest
	}
	if req.ItemID <= 0 {
		return ErrInvalidItemID
	}
	if strings.TrimSpace(req.MarketHashName) == "" {
		return ErrInvalidMarketHashName
	}
	if req.Price <= 0 {
		return ErrInvalidPrice
	}
	if req.Currency == "" {
		return ErrInvalidCurrency
	}
	return nil
}

func (s *listingServiceImpl) validateUpdateRequest(req *entity.UpdateListingRequest) error {
	if req == nil {
		return ErrInvalidRequest
	}
	if req.Price != nil && *req.Price <= 0 {
		return ErrInvalidPrice
	}
	return nil
}
