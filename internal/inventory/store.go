package inventory

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
)

// Errors returned by Store operations.
var (
	ErrNotFound     = errors.New("item not found")
	ErrExists       = errors.New("item already exists")
	ErrInsufficient = errors.New("not enough stock")
)

// Store keeps items in memory, keyed by normalized SKU.
type Store struct {
	items map[string]Item
}

// NewStore returns an empty store.
func NewStore() *Store {
	return &Store{items: make(map[string]Item)}
}

// Len is the number of distinct items.
func (s *Store) Len() int { return len(s.items) }

// Add inserts a new item. The SKU is normalized first.
func (s *Store) Add(it Item) error {
	it.SKU = NormalizeSKU(it.SKU)
	it.Name = trimName(it.Name)
	if err := it.Validate(); err != nil {
		return err
	}
	if _, ok := s.items[it.SKU]; ok {
		return fmt.Errorf("%w: %s", ErrExists, it.SKU)
	}
	s.items[it.SKU] = it
	return nil
}

// Get returns the item with the given SKU.
func (s *Store) Get(sku string) (Item, error) {
	it, ok := s.items[NormalizeSKU(sku)]
	if !ok {
		return Item{}, fmt.Errorf("%w: %s", ErrNotFound, NormalizeSKU(sku))
	}
	return it, nil
}

// Remove deletes an item.
func (s *Store) Remove(sku string) error {
	key := NormalizeSKU(sku)
	if _, ok := s.items[key]; !ok {
		return fmt.Errorf("%w: %s", ErrNotFound, key)
	}
	delete(s.items, key)
	return nil
}

// Adjust changes the quantity by delta (positive to receive stock, negative to
// issue it). The quantity can never go below zero.
func (s *Store) Adjust(sku string, delta int) (Item, error) {
	it, err := s.Get(sku)
	if err != nil {
		return Item{}, err
	}
	next := it.Quantity + delta
	if delta < 0 && next > it.Quantity { // integer overflow guard
		return Item{}, fmt.Errorf("%w: bad delta", ErrInvalid)
	}
	if delta > 0 && next < it.Quantity {
		return Item{}, fmt.Errorf("%w: bad delta", ErrInvalid)
	}
	if next < 0 {
		return Item{}, fmt.Errorf("%w: %s has %d, cannot remove %d", ErrInsufficient, it.SKU, it.Quantity, -delta)
	}
	it.Quantity = next
	s.items[it.SKU] = it
	return it, nil
}

// List returns all items sorted by SKU.
func (s *Store) List() []Item {
	out := make([]Item, 0, len(s.items))
	for _, it := range s.items {
		out = append(out, it)
	}
	sort.Slice(out, func(a, b int) bool { return out[a].SKU < out[b].SKU })
	return out
}

// LowStock returns the items at or below their reorder level, sorted by SKU.
func (s *Store) LowStock() []Item {
	var out []Item
	for _, it := range s.List() {
		if it.NeedsReorder() {
			out = append(out, it)
		}
	}
	return out
}

type fileFormat struct {
	Version int    `json:"version"`
	Items   []Item `json:"items"`
}

const fileVersion = 1

// Load reads a store from a JSON file. A missing file gives an empty store.
func Load(path string) (*Store, error) {
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return NewStore(), nil
	}
	if err != nil {
		return nil, err
	}
	var ff fileFormat
	if err := json.Unmarshal(data, &ff); err != nil {
		return nil, fmt.Errorf("read %s: %w", path, err)
	}
	if ff.Version != fileVersion {
		return nil, fmt.Errorf("read %s: unsupported file version %d", path, ff.Version)
	}
	s := NewStore()
	for _, it := range ff.Items {
		if err := s.Add(it); err != nil {
			return nil, fmt.Errorf("read %s: %w", path, err)
		}
	}
	return s, nil
}

// Save writes the store to path. It writes a temporary file in the same
// directory and renames it, so a crash cannot leave a half-written file.
func (s *Store) Save(path string) error {
	data, err := json.MarshalIndent(fileFormat{Version: fileVersion, Items: s.List()}, "", "  ")
	if err != nil {
		return err
	}
	data = append(data, '\n')
	tmp, err := os.CreateTemp(filepath.Dir(path), ".inventory-*.tmp")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		os.Remove(tmpName)
		return err
	}
	if err := tmp.Close(); err != nil {
		os.Remove(tmpName)
		return err
	}
	if err := os.Rename(tmpName, path); err != nil {
		os.Remove(tmpName)
		return err
	}
	return nil
}
