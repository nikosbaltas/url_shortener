package snowflake

import (
	"sync"
	"testing"
)

func TestNewGenerator(t *testing.T) {
	tests := []struct {
		name    string
		nodeID  int64
		wantErr bool
	}{
		{"valid minimum boundary", 0, false},
		{"valid maximum boundary", 1023, false},
		{"valid middle value", 500, false},

		{"invalid negative", -1, true},
		{"invalid just above max", 1024, true},
		{"invalid large negative", -100, true},
		{"invalid way too large", 9999, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gen, err := NewGenerator(tt.nodeID)

			if tt.wantErr {
				if err == nil {
					t.Error("expected error, got nil")
				}
				return
			}

			if err != nil {
				t.Errorf("unexpected error: %v", err)
			}

			if gen == nil {
				t.Error("expected generator, got nil")
			}

			if gen != nil && gen.nodeID != tt.nodeID {
				t.Errorf("nodeID = %d, want %d", gen.nodeID, tt.nodeID)
			}

		})
	}
}

func TestGenerate_UniqueIDs(t *testing.T) {
	gen, err := NewGenerator(1)
	if err != nil {
		t.Fatalf("setup failed: %v", err)
	}

	seen := make(map[int64]bool)
	count := 1000

	for i := 0; i < count; i++ {
		newID, err := gen.Generate()
		if err != nil {
			t.Errorf("failed to generate id %v", err)
		}

		if seen[newID] {
			t.Fatalf("duplicate ID generated: %d (at iteration %d)", newID, i)
		}
		seen[newID] = true

	}

}

func TestGenerate_IDsArePositive(t *testing.T) {
	gen, _ := NewGenerator(1)

	for i := 0; i < 100; i++ {
		id, err := gen.Generate()
		if err != nil {
			t.Fatalf("Generate() error: %v", err)
		}
		if id <= 0 {
			t.Errorf("expected positive ID, got %d", id)
		}
	}
}

func TestGenerate_Concurrent(t *testing.T) {
	gen, _ := NewGenerator(1)

	var wg sync.WaitGroup
	ids := make(chan int64, 1000)

	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < 100; j++ {
				id, err := gen.Generate()
				if err != nil {
					t.Errorf("Generate error: %v", err)
					return
				}
				ids <- id
			}
		}()
	}

	wg.Wait()
	close(ids)

	seen := make(map[int64]bool)
	for id := range ids {
		if seen[id] {
			t.Errorf("duplicate ID in concurrent test: %d", id)
		}
		seen[id] = true
	}

}
