package service

import (
	"context"
	"strings"
	"warehousecontrol/internal/domain"
	"warehousecontrol/internal/repo"
)

type Service struct {
	repo *repo.Repo
}

func New(r *repo.Repo) *Service { return &Service{repo: r} }

func (s *Service) Can(role string, action string) bool {
	// read|create|update|delete|history
	switch role {
	case "admin":
		return true
	case "manager":
		return action == "read" || action == "create" || action == "update" || action == "history"
	case "viewer":
		return action == "read" || action == "history"
	default:
		return false
	}
}

func (s *Service) CreateItem(ctx context.Context, actor, role string, it domain.Item) (domain.Item, error) {
	if !s.Can(role, "create") {
		return domain.Item{}, domain.ErrForbidden
	}
	it2, err := validateItem(it)
	if err != nil {
		return domain.Item{}, err
	}
	return s.repo.CreateItem(ctx, actor, it2)
}

func (s *Service) ListItems(ctx context.Context, role string) ([]domain.Item, error) {
	if !s.Can(role, "read") {
		return nil, domain.ErrForbidden
	}
	return s.repo.ListItems(ctx)
}

func (s *Service) UpdateItem(ctx context.Context, actor, role, id string, it domain.Item) (domain.Item, error) {
	if !s.Can(role, "update") {
		return domain.Item{}, domain.ErrForbidden
	}
	it2, err := validateItem(it)
	if err != nil {
		return domain.Item{}, err
	}
	return s.repo.UpdateItem(ctx, actor, id, it2)
}

func (s *Service) DeleteItem(ctx context.Context, actor, role, id string) error {
	if !s.Can(role, "delete") {
		return domain.ErrForbidden
	}
	return s.repo.DeleteItem(ctx, actor, id)
}

func (s *Service) History(ctx context.Context, role, itemID string, f repo.HistoryFilter) ([]domain.HistoryRow, error) {
	if !s.Can(role, "history") {
		return nil, domain.ErrForbidden
	}
	return s.repo.ItemHistory(ctx, itemID, f)
}

func validateItem(it domain.Item) (domain.Item, error) {
	it.SKU = strings.TrimSpace(it.SKU)
	it.Name = strings.TrimSpace(it.Name)
	it.Location = strings.TrimSpace(it.Location)

	if it.SKU == "" || it.Name == "" || it.Location == "" {
		return domain.Item{}, domain.ErrBadInput
	}
	if it.Quantity < 0 {
		return domain.Item{}, domain.ErrBadInput
	}
	if it.PriceCents < 0 {
		return domain.Item{}, domain.ErrBadInput
	}
	return it, nil
}
