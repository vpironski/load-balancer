package backend

import (
	"sync"
	"testing"
)

func TestNew_ValidURL(t *testing.T) {
	b, err := New("http://localhost:9001", 1)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if b.URL.Host != "localhost:9001" {
		t.Errorf("expected host localhost:9001, got %s", b.URL.Host)
	}
	if b.Weight != 1 {
		t.Errorf("expected weight 1, got %d", b.Weight)
	}
}

func TestNew_InvalidURL(t *testing.T) {
	_, err := New("://invalid", 1)
	if err == nil {
		t.Fatal("expected error for invalid URL, got nil")
	}
}

func TestNew_HealthyByDefault(t *testing.T) {
	b, _ := New("http://localhost:9001", 1)
	if !b.IsHealthy() {
		t.Error("expected new backend to be healthy by default")
	}
}

func TestSetHealthy(t *testing.T) {
	b, _ := New("http://localhost:9001", 1)

	b.SetHealthy(false)
	if b.IsHealthy() {
		t.Error("expected backend to be unhealthy after SetHealthy(false)")
	}

	b.SetHealthy(true)
	if !b.IsHealthy() {
		t.Error("expected backend to be healthy after SetHealthy(true)")
	}
}

func TestActiveConns_InitialZero(t *testing.T) {
	b, _ := New("http://localhost:9001", 1)
	if b.ActiveConns() != 0 {
		t.Errorf("expected 0 active conns, got %d", b.ActiveConns())
	}
}

func TestIncrDecrConns(t *testing.T) {
	b, _ := New("http://localhost:9001", 1)

	b.IncrConns()
	b.IncrConns()
	if b.ActiveConns() != 2 {
		t.Errorf("expected 2 active conns, got %d", b.ActiveConns())
	}

	b.DecrConns()
	if b.ActiveConns() != 1 {
		t.Errorf("expected 1 active conn, got %d", b.ActiveConns())
	}
}

func TestIncrConns_Concurrent(t *testing.T) {
	b, _ := New("http://localhost:9001", 1)

	var wg sync.WaitGroup
	for i := 0; i < 100; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			b.IncrConns()
		}()
	}
	wg.Wait()

	if b.ActiveConns() != 100 {
		t.Errorf("expected 100 active conns, got %d", b.ActiveConns())
	}
}

func TestSetHealthy_Concurrent(t *testing.T) {
	b, _ := New("http://localhost:9001", 1)

	var wg sync.WaitGroup
	for i := 0; i < 100; i++ {
		wg.Add(2)
		go func() {
			defer wg.Done()
			b.SetHealthy(false)
		}()
		go func() {
			defer wg.Done()
			_ = b.IsHealthy()
		}()
	}
	wg.Wait()
}
