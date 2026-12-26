package pool

import "testing"

func TestNextRoundRobin(t *testing.T) {
	p, err := New([]string{"http://a", "http://b", "http://c"})
	if err != nil {
		t.Fatal(err)
	}
	seen := map[string]int{}
	for i := 0; i < 6; i++ {
		b := p.Next()
		if b == nil {
			t.Fatal("got nil backend")
		}
		seen[b.URL.Host]++
	}
	if len(seen) != 3 {
		t.Fatalf("expected all 3 backends used, got %v", seen)
	}
}

func TestNextSkipsDead(t *testing.T) {
	p, _ := New([]string{"http://a", "http://b"})
	p.Backends()[0].SetAlive(false)
	for i := 0; i < 5; i++ {
		if b := p.Next(); b.URL.Host != "b" {
			t.Fatalf("expected only healthy 'b', got %q", b.URL.Host)
		}
	}
}

func TestNextNoneAlive(t *testing.T) {
	p, _ := New([]string{"http://a"})
	p.Backends()[0].SetAlive(false)
	if p.Next() != nil {
		t.Fatal("expected nil when no backends alive")
	}
	if p.HealthyCount() != 0 {
		t.Fatal("healthy count should be 0")
	}
}
