// Package order — сервисный слой заказов: сценарии поверх домена и хранилища.
//
// Здесь решается, что вообще происходит: провалидировать, посчитать сумму,
// сходить в хранилище, вернуть доменную ошибку. Контроллер после этого
// занимается только переводом в HTTP.
package order

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"

	morder "github.com/gulmix/orders/internal/models/order"
	rorder "github.com/gulmix/orders/internal/repositories/order"
)

// ErrNotFound возвращается, когда заказ с указанным идентификатором не найден.
var ErrNotFound = errors.New("order not found")

// ItemInput описывает входные данные одной позиции при создании заказа.
type ItemInput struct {
	SKU        string
	Qty        int
	PriceCents int64
}

// Repository определяет контракт хранилища заказов для сервисного слоя.
type Repository interface {
	Get(ctx context.Context, targetID uuid.UUID) (*morder.Order, error)
	Save(ctx context.Context, orderToSave *morder.Order) error
}

// Service реализует сценарии работы с заказами.
type Service struct {
	repo Repository
}

// New создаёт сервис заказов с переданным хранилищем.
func New(repo Repository) *Service {
	return &Service{repo: repo}
}

// Get возвращает заказ по его идентификатору или ErrNotFound, если заказ не найден.
func (s *Service) Get(ctx context.Context, targetID uuid.UUID) (*morder.Order, error) {
	ord, err := s.repo.Get(ctx, targetID)
	if err != nil {
		if errors.Is(err, rorder.ErrNotFound) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("get order: %w", err)
	}
	return ord, nil
}

// Create валидирует позиции, создаёт новый заказ в UTC и сохраняет его в хранилище.
func (s *Service) Create(ctx context.Context, customerID string, items []ItemInput) (*morder.Order, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	domainItems := make([]morder.Item, 0, len(items))
	for i, it := range items {
		item, err := morder.NewItem(it.SKU, it.Qty, it.PriceCents)
		if err != nil {
			return nil, fmt.Errorf("item %d: %w", i+1, err)
		}
		domainItems = append(domainItems, item)
	}
	ord, err := morder.NewOrder(customerID, domainItems, time.Now().UTC())
	if err != nil {
		return nil, fmt.Errorf("order: %w", err)
	}
	if err := s.repo.Save(ctx, ord); err != nil {
		return nil, fmt.Errorf("repo: %w", err)
	}
	return ord, nil
}
