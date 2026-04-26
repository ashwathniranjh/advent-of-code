package main

import (
	"errors"
	"fmt"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
)

// TigerStyle design notes:
// Safety: explicit control flow, bounded loops, assertions via panic when invariants break.
// Performance: O(B * I) where B beverages, I ingredients, with precomputed caches.
// Developer experience: single entry point with readable domain structs, no global state.

// IngredientName represents a canonical identifier for ingredients.
type IngredientName string

// Quantity represents integer volume in millilitres.
type Quantity int

// IngredientStock tracks available quantity per ingredient.
type IngredientStock map[IngredientName]Quantity

// Recipe defines required ingredient quantities for a beverage.
type Recipe map[IngredientName]Quantity

// BeverageDefinition binds a name to its recipe.
type BeverageDefinition struct {
	Name   string
	Recipe Recipe
}

// OutletCount bounds parallel preparation lanes.
type OutletCount int

// Machine describes immutable configuration of the coffee machine.
type Machine struct {
	outlets          OutletCount
	recipes          map[string]Recipe
	stock            IngredientStock
	mu               sync.Mutex
	parallelObserver func(int)
	workHook         func(string)
	activeWorkers    int32
}

// NewMachine constructs a machine with defensive copies of recipes and stock.
func NewMachine(outlets OutletCount, initialStock IngredientStock, beverages []BeverageDefinition) (*Machine, error) {
	if outlets <= 0 {
		return nil, errors.New("outlets must be positive")
	}
	if len(initialStock) == 0 {
		return nil, errors.New("initial stock cannot be empty")
	}
	stockCopy := make(IngredientStock, len(initialStock))
	for name, qty := range initialStock {
		if qty < 0 {
			return nil, fmt.Errorf("stock for %s cannot be negative", name)
		}
		stockCopy[name] = qty
	}
	recipeMap := make(map[string]Recipe, len(beverages))
	for _, def := range beverages {
		if def.Name == "" {
			return nil, errors.New("beverage must have a name")
		}
		if len(def.Recipe) == 0 {
			return nil, fmt.Errorf("recipe for %s cannot be empty", def.Name)
		}
		if _, exists := recipeMap[def.Name]; exists {
			return nil, fmt.Errorf("duplicate beverage: %s", def.Name)
		}
		recipeCopy := make(Recipe, len(def.Recipe))
		for ing, qty := range def.Recipe {
			if qty <= 0 {
				return nil, fmt.Errorf("ingredient %s in beverage %s must be positive", ing, def.Name)
			}
			recipeCopy[ing] = qty
		}
		recipeMap[def.Name] = recipeCopy
	}
	return &Machine{
		outlets: outlets,
		recipes: recipeMap,
		stock:   stockCopy,
	}, nil
}

// PrepareBeverages executes beverage preparation with real parallelism bounded by outlets.
func (m *Machine) PrepareBeverages(order []string) []string {
	if len(order) == 0 {
		return nil
	}
	results := make([]string, len(order))
	var wg sync.WaitGroup
	sem := make(chan struct{}, int(m.outlets))
	for idx, beverage := range order {
		wg.Add(1)
		go func(i int, name string) {
			defer wg.Done()
			sem <- struct{}{}
			m.observeWorkers(1)
			defer func() {
				m.observeWorkers(-1)
				<-sem
			}()
			if m.workHook != nil {
				m.workHook(name)
			}
			results[i] = m.prepareBeverage(name)
		}(idx, beverage)
	}
	wg.Wait()
	return results
}

// prepareBeverage routes a single beverage request through validation and stock mutation.
func (m *Machine) prepareBeverage(name string) string {
	recipe, ok := m.recipes[name]
	if !ok {
		return fmt.Sprintf("%s cannot be prepared because recipe is unavailable", name)
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	missing := m.missingIngredientsLocked(recipe)
	if len(missing) > 0 {
		return fmt.Sprintf("%s cannot be prepared because %s", name, strings.Join(missing, ", "))
	}
	for ingredient, qty := range recipe {
		m.stock[ingredient] -= qty
	}
	return fmt.Sprintf("%s is prepared", name)
}

// missingIngredientsLocked inspects availability for a recipe. Caller must hold m.mu.
func (m *Machine) missingIngredientsLocked(recipe Recipe) []string {
	missing := make([]string, 0)
	keys := make([]string, 0, len(recipe))
	for ingredient := range recipe {
		keys = append(keys, string(ingredient))
	}
	sort.Strings(keys)
	for _, key := range keys {
		ing := IngredientName(key)
		required := recipe[ing]
		available, ok := m.stock[ing]
		if !ok {
			missing = append(missing, fmt.Sprintf("%s is not available", key))
			continue
		}
		if available < required {
			missing = append(missing, fmt.Sprintf("item %s is not sufficient", key))
		}
	}
	return missing
}

// NeedsRefill returns ingredients whose stock is at or below the provided threshold.
func (m *Machine) NeedsRefill(threshold Quantity) IngredientStock {
	if threshold < 0 {
		panic("threshold cannot be negative")
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	low := make(IngredientStock)
	for ingredient, qty := range m.stock {
		if qty <= threshold {
			low[ingredient] = qty
		}
	}
	return low
}

// Refill adds quantities to the stock, enforcing non-negative inputs.
func (m *Machine) Refill(delta IngredientStock) error {
	for ingredient, qty := range delta {
		if qty < 0 {
			return fmt.Errorf("refill quantity for %s must be non-negative", ingredient)
		}
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	for ingredient, qty := range delta {
		m.stock[ingredient] += qty
	}
	return nil
}

func (m *Machine) observeWorkers(delta int32) {
	if m.parallelObserver == nil {
		atomic.AddInt32(&m.activeWorkers, delta)
		return
	}
	count := atomic.AddInt32(&m.activeWorkers, delta)
	m.parallelObserver(int(count))
}

// RunCoffeeMachine is the public orchestration function for integration tests.
func RunCoffeeMachine(outlets OutletCount, initialStock IngredientStock, beverages []BeverageDefinition, order []string) ([]string, *Machine, error) {
	machine, err := NewMachine(outlets, initialStock, beverages)
	if err != nil {
		return nil, nil, err
	}
	results := machine.PrepareBeverages(order)
	return results, machine, nil
}
