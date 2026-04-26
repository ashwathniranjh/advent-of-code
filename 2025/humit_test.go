package main

import (
	"sync"
	"testing"
	"time"
)

func baseStock() IngredientStock {
	return IngredientStock{
		"hot_water":     500,
		"hot_milk":      200,
		"tea_leaves":    100,
		"ginger_syrup":  50,
		"elaichi_syrup": 50,
		"sugar_syrup":   200,
		"coffee_syrup":  100,
	}
}

func baseBeverages() []BeverageDefinition {
	return []BeverageDefinition{
		{
			Name: "hot_tea",
			Recipe: Recipe{
				"hot_water":    200,
				"hot_milk":     100,
				"tea_leaves":   30,
				"ginger_syrup": 10,
				"sugar_syrup":  15,
			},
		},
		{
			Name: "hot_coffee",
			Recipe: Recipe{
				"hot_water":    100,
				"hot_milk":     50,
				"coffee_syrup": 30,
				"sugar_syrup":  15,
			},
		},
		{
			Name: "black_tea",
			Recipe: Recipe{
				"hot_water":  80,
				"tea_leaves": 30,
			},
		},
	}
}

func TestRunCoffeeMachineSmoke(t *testing.T) {
	stock := baseStock()
	beverages := baseBeverages()
	order := []string{"hot_tea", "hot_coffee", "green_tea", "black_tea"}
	results, _, err := RunCoffeeMachine(2, stock, beverages, order)
	t.Logf("results=%v", results)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	expected := []string{
		"hot_tea is prepared",
		"hot_coffee is prepared",
		"green_tea cannot be prepared because recipe is unavailable",
		"black_tea is prepared",
	}
	if len(results) != len(expected) {
		t.Fatalf("expected %d results, got %d", len(expected), len(results))
	}
	for i := range expected {
		if results[i] != expected[i] {
			t.Fatalf("expected result[%d]=%q, got %q", i, expected[i], results[i])
		}
	}
}

func TestRunCoffeeMachineSanityStockDecrement(t *testing.T) {
	stock := IngredientStock{
		"water": 200,
	}
	blend := []BeverageDefinition{
		{
			Name:   "hot_water",
			Recipe: Recipe{"water": 150},
		},
	}
	order := []string{"hot_water"}
	results, machine, err := RunCoffeeMachine(1, stock, blend, order)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	t.Logf("results=%v", results)
	remaining := machine.stock["water"]
	t.Logf("remaining_water=%d", remaining)
	if len(results) != 1 {
		t.Fatalf("expected one result, got %d", len(results))
	}
	if results[0] != "hot_water is prepared" {
		t.Fatalf("unexpected message: %q", results[0])
	}
	if remaining != 50 {
		t.Fatalf("expected remaining water 50, got %d", remaining)
	}
}

func TestRunCoffeeMachineEdgeInvalidOutlets(t *testing.T) {
	stock := IngredientStock{"water": 100}
	beverages := []BeverageDefinition{{
		Name:   "hot_water",
		Recipe: Recipe{"water": 50},
	}}
	_, _, err := RunCoffeeMachine(0, stock, beverages, []string{"hot_water"})
	if err != nil {
		t.Logf("error=%v", err)
	}
	if err == nil {
		t.Fatal("expected error for zero outlets")
	}
}

func TestMachineNeedsRefillFunctionality(t *testing.T) {
	stock := IngredientStock{
		"water": 20,
		"milk":  5,
	}
	beverages := []BeverageDefinition{{
		Name:   "hot_water",
		Recipe: Recipe{"water": 10},
	}}
	machine, err := NewMachine(1, stock, beverages)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	low := machine.NeedsRefill(Quantity(10))
	t.Logf("initial_low=%v", low)
	if len(low) != 1 {
		t.Fatalf("expected one low ingredient, got %d", len(low))
	}
	refill := IngredientStock{
		"water": 30,
		"milk":  20,
	}
	if err := machine.Refill(refill); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	low = machine.NeedsRefill(Quantity(10))
	t.Logf("post_refill_low=%v", low)
	if len(low) != 0 {
		t.Fatalf("expected no low ingredients after refill, got %d", len(low))
	}
}

func TestPrepareBeveragesPerformanceLargeOrder(t *testing.T) {
	stock := IngredientStock{"water": 10000}
	beverages := []BeverageDefinition{{
		Name:   "hot_water",
		Recipe: Recipe{"water": 5},
	}}
	order := make([]string, 1000)
	for i := range order {
		order[i] = "hot_water"
	}
	results, _, err := RunCoffeeMachine(4, stock, beverages, order)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	t.Logf("first_results=%v", results[:5])
	t.Logf("last_results=%v", results[len(results)-5:])
	if len(results) != len(order) {
		t.Fatalf("expected %d results, got %d", len(order), len(results))
	}
	for i := range results {
		if results[i] != "hot_water is prepared" {
			t.Fatalf("unexpected output at index %d: %q", i, results[i])
		}
	}
}

func TestPrepareBeveragesParallelismRespectsOutletCap(t *testing.T) {
	stock := IngredientStock{"water": 1000}
	beverages := []BeverageDefinition{{
		Name:   "hot_water",
		Recipe: Recipe{"water": 10},
	}}
	machine, err := NewMachine(3, stock, beverages)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	startCh := make(chan struct{}, 10)
	release := make(chan struct{})
	var mu sync.Mutex
	maxActive := 0
	machine.parallelObserver = func(count int) {
		mu.Lock()
		if count > maxActive {
			maxActive = count
		}
		mu.Unlock()
	}
	machine.workHook = func(string) {
		startCh <- struct{}{}
		<-release
	}
	order := []string{"hot_water", "hot_water", "hot_water", "hot_water", "hot_water"}
	done := make(chan []string, 1)
	go func() {
		done <- machine.PrepareBeverages(order)
	}()
	for i := 0; i < int(machine.outlets); i++ {
		select {
		case <-startCh:
		case <-time.After(250 * time.Millisecond):
			t.Fatal("timeout waiting for workers to start")
		}
	}
	close(release)
	results := <-done
	if len(results) != len(order) {
		t.Fatalf("expected %d results, got %d", len(order), len(results))
	}
	if maxActive != int(machine.outlets) {
		t.Fatalf("expected max active workers %d, got %d", machine.outlets, maxActive)
	}
}

func TestPrepareBeveragesMaintainsOrderUnderParallelism(t *testing.T) {
	stock := IngredientStock{"water": 400}
	beverages := []BeverageDefinition{
		{
			Name:   "slow",
			Recipe: Recipe{"water": 50},
		},
		{
			Name:   "fast",
			Recipe: Recipe{"water": 50},
		},
	}
	machine, err := NewMachine(2, stock, beverages)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	machine.workHook = func(name string) {
		if name == "slow" {
			time.Sleep(50 * time.Millisecond)
			return
		}
		time.Sleep(5 * time.Millisecond)
	}
	order := []string{"slow", "fast", "fast", "slow"}
	results := machine.PrepareBeverages(order)
	expected := []string{
		"slow is prepared",
		"fast is prepared",
		"fast is prepared",
		"slow is prepared",
	}
	for i := range expected {
		if results[i] != expected[i] {
			t.Fatalf("result[%d]=%q, expected %q", i, results[i], expected[i])
		}
	}
}

func TestPrepareBeveragesContentionConsistency(t *testing.T) {
	stock := IngredientStock{"water": 120}
	beverages := []BeverageDefinition{{
		Name:   "heavy",
		Recipe: Recipe{"water": 60},
	}}
	machine, err := NewMachine(3, stock, beverages)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	order := []string{"heavy", "heavy", "heavy"}
	results := machine.PrepareBeverages(order)
	var prepared, blocked int
	for _, res := range results {
		if res == "heavy is prepared" {
			prepared++
			continue
		}
		if res == "heavy cannot be prepared because item water is not sufficient" {
			blocked++
		}
	}
	if prepared != 2 || blocked != 1 {
		t.Fatalf("expected 2 prepared and 1 blocked, got %d prepared, %d blocked", prepared, blocked)
	}
	remaining := machine.stock["water"]
	if remaining != 0 {
		t.Fatalf("expected no water remaining, got %d", remaining)
	}
}
