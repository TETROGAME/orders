// Package order — доменная модель заказа.
//
// Здесь живут типы предметной области и правила, которые к ним относятся.
// Пакет ничего не знает про HTTP, JSON и базу данных: он не импортирует
// net/http и не содержит тегов сериализации. Это проверяется на приёмке.
package order

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/google/uuid"
)

// Status представляет статус жизненного цикла заказа.
type Status string

// StatusCreated — начальный статус только что созданного заказа.
const StatusCreated Status = "created"

// Допустимые ограничения на параметры позиции и заказа.
const (
	MaxQty        int   = 10000
	MaxPriceCents int64 = 100 * 5 * 1_000_000
	MaxItems      int   = 1_000_000
)

// Ошибки валидации доменной модели заказа.
var (
	ErrValidation      = errors.New("validation failed")
	ErrInvalidQty      = fmt.Errorf("%w: negative or zero quantity", ErrValidation)
	ErrQtyTooLarge     = fmt.Errorf("%w: quantity too large, max %d", ErrValidation, MaxQty)
	ErrNegativePrice   = fmt.Errorf("%w: negative price", ErrValidation)
	ErrPriceTooLarge   = fmt.Errorf("%w: price too large, max %d cents", ErrValidation, MaxPriceCents)
	ErrEmptySKU        = fmt.Errorf("%w: empty sku", ErrValidation)
	ErrEmptyCustomerID = fmt.Errorf("%w: empty customer id", ErrValidation)
	ErrEmptyOrder      = fmt.Errorf("%w: empty order", ErrValidation)
	ErrTooManyItems    = fmt.Errorf("%w: too many items in the order, max %d", ErrValidation, MaxItems)
)

// Item описывает одну товарную позицию в заказе.
type Item struct {
	sku        string
	qty        int
	priceCents int64
}

// PriceCents возвращает цену одной единицы позиции в центах/копейках.
func (i Item) PriceCents() int64 {
	return i.priceCents
}

// Qty возвращает количество единиц товара в позиции.
func (i Item) Qty() int {
	return i.qty
}

// SKU возвращает артикул товара.
func (i Item) SKU() string {
	return i.sku
}

func (i Item) validate() error {
	if i.qty <= 0 {
		return ErrInvalidQty
	}
	if i.qty > MaxQty {
		return ErrQtyTooLarge
	}
	if i.priceCents < 0 {
		return ErrNegativePrice
	}
	if i.priceCents > MaxPriceCents {
		return ErrPriceTooLarge
	}
	if strings.TrimSpace(i.sku) == "" {
		return ErrEmptySKU
	}
	return nil
}

// Order представляет доменную сущность заказа с набором валидных позиций.
type Order struct {
	id         uuid.UUID
	customerID string
	items      []Item
	status     Status
	createdAt  time.Time
}

// ID возвращает уникальный идентификатор заказа.
func (o *Order) ID() uuid.UUID {
	return o.id
}

// Items возвращает копию среза позиций заказа для защиты от внешней мутации.
func (o *Order) Items() []Item {
	return slices.Clone(o.items)
}

// CustomerID возвращает идентификатор клиента.
func (o *Order) CustomerID() string {
	return o.customerID
}

// Status возвращает текущий статус заказа.
func (o *Order) Status() Status {
	return o.status
}

// CreatedAt возвращает время создания заказа.
func (o *Order) CreatedAt() time.Time {
	return o.createdAt
}

// Total вычисляет общую стоимость заказа в центах/копейках.
func (o *Order) Total() int64 {
	var total int64
	for _, item := range o.items {
		total += int64(item.qty) * item.priceCents
	}
	return total
}

// NewItem создаёт и валидирует новую позицию заказа.
func NewItem(sku string, qty int, priceCents int64) (Item, error) {
	item := Item{sku, qty, priceCents}
	if err := item.validate(); err != nil {
		return Item{}, err
	}
	return item, nil
}

// NewOrder создаёт новый заказ со статусом StatusCreated, генерирует ID и валидирует позиции.
func NewOrder(customerID string, items []Item, createdAt time.Time) (*Order, error) {
	if strings.TrimSpace(customerID) == "" {
		return nil, ErrEmptyCustomerID
	}
	if len(items) > MaxItems {
		return nil, ErrTooManyItems
	}
	if len(items) == 0 {
		return nil, ErrEmptyOrder
	}
	for i, item := range items {
		if err := item.validate(); err != nil {
			return nil, fmt.Errorf("item %d: %w", i+1, err)
		}
	}
	return &Order{uuid.New(), customerID, slices.Clone(items), StatusCreated, createdAt}, nil
}
